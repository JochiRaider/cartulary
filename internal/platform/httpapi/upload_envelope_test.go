package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

var testUploadEnvelopeFileTypes = []string{
	"text/csv",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"application/octet-stream",
}

func TestUploadEnvelopeAcceptsExactMetadataAndFileParts(t *testing.T) {
	t.Parallel()
	t.Run("streaming receiver and complete envelope admission", func(t *testing.T) {
		metadata := uploadEnvelopeTestPart{Name: "metadata", ContentType: "application/json", Body: []byte(`{"client_txn_id":"stream"}`)}
		file := uploadEnvelopeTestPart{Name: "file", ContentType: "application/octet-stream", Filename: "pack", Body: bytes.Repeat([]byte("payload"), 10000)}
		for _, duplicate := range []bool{false, true} {
			parts := []uploadEnvelopeTestPart{file, metadata}
			if duplicate {
				parts = append(parts, metadata)
			}
			request := uploadEnvelopeRequest(t, parts, "")
			var consumed int64
			envelope, shapeErr, receiveErr := ParseStreamingUploadEnvelope(request, UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes}, int64(len(metadata.Body)), func(source io.Reader) (string, error) {
				h := sha256.New()
				var err error
				consumed, err = io.Copy(h, source)
				return hex.EncodeToString(h.Sum(nil)), err
			})
			if receiveErr != nil || consumed != int64(len(file.Body)) {
				t.Fatalf("streaming receive: %d %v", consumed, receiveErr)
			}
			if duplicate {
				if shapeErr == nil || shapeErr.ReasonCode != UploadEnvelopeReasonDuplicatePart {
					t.Fatalf("late duplicate accepted: %v", shapeErr)
				}
				continue
			}
			if shapeErr != nil {
				t.Fatalf("streaming envelope rejected: %v", shapeErr)
			}
			h := sha256.Sum256(file.Body)
			if envelope.FileSHA256Hex != hex.EncodeToString(h[:]) {
				t.Fatal("streamed digest changed")
			}
		}
		request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, "")
		_, shapeErr, receiveErr := ParseStreamingUploadEnvelope(request, UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes}, int64(len(metadata.Body)-1), func(io.Reader) (string, error) { t.Fatal("receiver ran after overlong metadata"); return "", nil })
		if receiveErr != nil || shapeErr == nil || shapeErr.ReasonCode != UploadEnvelopeReasonMalformedMetadataJSON {
			t.Fatalf("metadata boundary: %v %v", shapeErr, receiveErr)
		}
		failure := errors.New("receiver unavailable")
		request = uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{file, metadata}, "")
		_, shapeErr, receiveErr = ParseStreamingUploadEnvelope(request, UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes}, 64, func(io.Reader) (string, error) { return "", failure })
		if shapeErr != nil || !errors.Is(receiveErr, failure) {
			t.Fatalf("operational error became content rejection: %v %v", shapeErr, receiveErr)
		}
	})
	t.Run("a failed read of the file part is the envelope's", func(t *testing.T) {
		// The parser marks the part's read failures, so a receiver that
		// reports one, however wrapped or joined with its own failure, gets
		// the envelope rejection back. So does any receiver failure after the
		// request's context ended. A receiver failure of its own stays one.
		metadata := uploadEnvelopeTestPart{Name: "metadata", ContentType: "application/json", Body: []byte(`{"client_txn_id":"cut"}`)}
		file := uploadEnvelopeTestPart{Name: "file", ContentType: "application/octet-stream", Filename: "pack", Body: bytes.Repeat([]byte("payload"), 10000)}
		staging := errors.New("staging failed")
		copyAll := func(source io.Reader) (string, error) {
			if _, err := io.Copy(io.Discard, source); err != nil {
				return "", errors.Join(staging, fmt.Errorf("stage upload: %w", err))
			}
			return "digest", nil
		}
		cut := func() *http.Request {
			request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, "")
			full, err := io.ReadAll(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			request.Body = io.NopCloser(bytes.NewReader(full[:len(full)/2]))
			return request
		}
		reset := func() *http.Request {
			request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, "")
			full, err := io.ReadAll(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(full[:len(full)/2]), iotest.ErrReader(errors.New("connection reset"))))
			return request
		}
		badFinalBoundary := func() *http.Request {
			// A final delimiter followed by neither "--" nor a line break is
			// part content, so the part ends without its boundary.
			request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, "")
			_, params, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
			if err != nil {
				t.Fatal(err)
			}
			full, err := io.ReadAll(request.Body)
			if err != nil {
				t.Fatal(err)
			}
			final := bytes.LastIndex(full, []byte("--"+params["boundary"]+"--"))
			if final < 0 {
				t.Fatal("final delimiter not found")
			}
			bad := append(append([]byte(nil), full[:final]...), "--"+params["boundary"]+"X"...)
			request.Body = io.NopCloser(bytes.NewReader(bad))
			return request
		}
		ended := func() *http.Request {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, "").WithContext(ctx)
		}
		for _, tc := range []struct {
			name    string
			request func() *http.Request
			receive func(io.Reader) (string, error)
		}{
			{"part cut off before its boundary", cut, copyAll},
			{"client stopped sending", reset, copyAll},
			{"bad final boundary", badFinalBoundary, copyAll},
			{"request ended", ended, func(io.Reader) (string, error) { return "", staging }},
		} {
			_, shapeErr, receiveErr := ParseStreamingUploadEnvelope(tc.request(), UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes}, 64, tc.receive)
			if receiveErr != nil || shapeErr == nil || shapeErr.ReasonCode != UploadEnvelopeReasonUnsupportedUploadEnvelope || shapeErr.PartName != "file" {
				t.Fatalf("%s: envelope %#v, receiver %v; want unsupported_upload_envelope on the file part", tc.name, shapeErr, receiveErr)
			}
		}
		_, shapeErr, receiveErr := ParseStreamingUploadEnvelope(uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{metadata, file}, ""), UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes}, 64, func(source io.Reader) (string, error) {
			_, _ = io.Copy(io.Discard, source)
			return "", staging
		})
		if shapeErr != nil || !errors.Is(receiveErr, staging) {
			t.Fatalf("receiver's own failure after a complete read: %v %v", shapeErr, receiveErr)
		}
	})

	fileBody := []byte("col\nvalue\n")
	request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
		{
			Name:        "file",
			ContentType: "Text/CSV; charset=utf-8",
			Filename:    "source.csv",
			Body:        fileBody,
		},
		{
			Name:        "metadata",
			ContentType: "application/json; charset=UTF-8",
			Filename:    "ignored.json",
			Body:        []byte(`{"client_txn_id":"txn-1","nested":{"ok":true}}`),
		},
	}, "")

	envelope, received, apiErr := parseReceivedUploadEnvelope(t, request, UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes})
	if apiErr != nil {
		t.Fatalf("ParseStreamingUploadEnvelope() error: %v details=%#v", apiErr, apiErr.Details())
	}
	if string(received) != string(fileBody) {
		t.Fatalf("unexpected file body: %q", string(received))
	}
	hash := sha256.Sum256(fileBody)
	if envelope.FileSHA256Hex != hex.EncodeToString(hash[:]) {
		t.Fatalf("unexpected file sha256: got %s want %s", envelope.FileSHA256Hex, hex.EncodeToString(hash[:]))
	}
	if envelope.FileContentType != "text/csv" {
		t.Fatalf("unexpected normalized file content type: %q", envelope.FileContentType)
	}
	if _, ok := envelope.Metadata["client_txn_id"]; !ok {
		t.Fatalf("metadata object missing client_txn_id: %#v", envelope.Metadata)
	}
	if string(envelope.MetadataRaw) != `{"client_txn_id":"txn-1","nested":{"ok":true}}` {
		t.Fatalf("metadata raw changed: %s", envelope.MetadataRaw)
	}
}

func TestUploadEnvelopeRejectsClosedEnvelopeFailures(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		request    func(t testing.TB) *http.Request
		reasonCode string
		partName   string
	}{
		{
			name: "unsupported request media type",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				request := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(`{"metadata":{}}`))
				request.Header.Set("Content-Type", "application/json")
				return request
			},
			reasonCode: UploadEnvelopeReasonUnsupportedUploadEnvelope,
		},
		{
			name: "missing multipart boundary",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				request := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(""))
				request.Header.Set("Content-Type", "multipart/form-data")
				return request
			},
			reasonCode: UploadEnvelopeReasonUnsupportedUploadEnvelope,
		},
		{
			name: "missing metadata",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{validFilePart()}, "")
			},
			reasonCode: UploadEnvelopeReasonMissingRequiredPart,
			partName:   "metadata",
		},
		{
			name: "missing file",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{validMetadataPart(`{"client_txn_id":"txn-1"}`)}, "")
			},
			reasonCode: UploadEnvelopeReasonMissingRequiredPart,
			partName:   "file",
		},
		{
			name: "duplicate metadata",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					validMetadataPart(`{"client_txn_id":"txn-2"}`),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonDuplicatePart,
			partName:   "metadata",
		},
		{
			name: "duplicate file",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					validFilePart(),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonDuplicatePart,
			partName:   "file",
		},
		{
			name: "unexpected part",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					validFilePart(),
					{Name: "extra", ContentType: "text/plain", Body: []byte("extra")},
				}, "")
			},
			reasonCode: UploadEnvelopeReasonUnexpectedPart,
		},
		{
			name: "nested metadata multipart",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					{Name: "metadata", ContentType: "multipart/mixed; boundary=inner", Body: []byte("--inner--")},
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonUnsupportedUploadEnvelope,
			partName:   "metadata",
		},
		{
			name: "nested file multipart",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					{Name: "file", ContentType: "multipart/mixed; boundary=inner", Body: []byte("--inner--")},
				}, "")
			},
			reasonCode: UploadEnvelopeReasonUnsupportedUploadEnvelope,
			partName:   "file",
		},
		{
			name: "malformed metadata json",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":`),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonMalformedMetadataJSON,
			partName:   "metadata",
		},
		{
			name: "metadata json not object",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`[]`),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonRequestNotObject,
			partName:   "metadata",
		},
		{
			name: "non utf-8 metadata",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					{Name: "metadata", ContentType: "application/json", Body: []byte{0xff, '{', '}'}},
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonInvalidMetadataEncoding,
			partName:   "metadata",
		},
		{
			name: "bom metadata",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					{Name: "metadata", ContentType: "application/json", Body: append([]byte{0xef, 0xbb, 0xbf}, []byte(`{}`)...)},
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonInvalidMetadataEncoding,
			partName:   "metadata",
		},
		{
			name: "duplicate top level json key",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1","client_txn_id":"txn-2"}`),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonMalformedMetadataJSON,
			partName:   "metadata",
		},
		{
			name: "duplicate nested json key",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"outer":{"same":1,"same":2}}`),
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonMalformedMetadataJSON,
			partName:   "metadata",
		},
		{
			name: "disallowed metadata content type",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					{Name: "metadata", ContentType: "application/json; charset=utf-16", Body: []byte(`{}`)},
					validFilePart(),
				}, "")
			},
			reasonCode: UploadEnvelopeReasonInvalidPartContentType,
			partName:   "metadata",
		},
		{
			name: "disallowed file content type",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					{Name: "file", ContentType: "text/plain", Body: []byte("plain")},
				}, "")
			},
			reasonCode: UploadEnvelopeReasonInvalidPartContentType,
			partName:   "file",
		},
		{
			name: "missing file content type",
			request: func(t testing.TB) *http.Request {
				t.Helper()
				return uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
					validMetadataPart(`{"client_txn_id":"txn-1"}`),
					{Name: "file", Body: []byte("plain")},
				}, "")
			},
			reasonCode: UploadEnvelopeReasonInvalidPartContentType,
			partName:   "file",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, _, apiErr := parseReceivedUploadEnvelope(t, tc.request(t), UploadEnvelopePolicy{FileContentTypes: testUploadEnvelopeFileTypes})
			if apiErr == nil {
				t.Fatal("ParseStreamingUploadEnvelope() succeeded, want error")
			}
			if apiErr.ReasonCode != tc.reasonCode {
				t.Fatalf("unexpected reason: got %q want %q details=%#v", apiErr.ReasonCode, tc.reasonCode, apiErr.Details())
			}
			if apiErr.PartName != tc.partName {
				t.Fatalf("unexpected part name: got %q want %q details=%#v", apiErr.PartName, tc.partName, apiErr.Details())
			}
		})
	}
}

func TestUploadEnvelopeInvalidPartContentTypeDetails(t *testing.T) {
	t.Parallel()

	request := uploadEnvelopeRequest(t, []uploadEnvelopeTestPart{
		validMetadataPart(`{"client_txn_id":"txn-1"}`),
		{Name: "file", ContentType: "text/plain", Body: []byte("plain")},
	}, "")
	_, _, apiErr := parseReceivedUploadEnvelope(t, request, UploadEnvelopePolicy{FileContentTypes: []string{
		"application/octet-stream",
		"text/csv",
	}})
	if apiErr == nil {
		t.Fatal("ParseStreamingUploadEnvelope() succeeded, want error")
	}

	details := apiErr.Details()
	if details["reason_code"] != UploadEnvelopeReasonInvalidPartContentType || details["part_name"] != "file" {
		t.Fatalf("unexpected details: %#v", details)
	}
	if details["received_content_type"] != "text/plain" {
		t.Fatalf("unexpected received content type: %#v", details)
	}
	wantAllowed := []string{"application/octet-stream", "text/csv"}
	if !reflect.DeepEqual(details["allowed_content_types"], wantAllowed) {
		t.Fatalf("unexpected allowed content types: got %#v want %#v", details["allowed_content_types"], wantAllowed)
	}
}

func TestUploadEnvelopeClosedReasonRegistry(t *testing.T) {
	t.Parallel()

	wantReasons := []string{
		UploadEnvelopeReasonUnsupportedUploadEnvelope,
		UploadEnvelopeReasonMissingRequiredPart,
		UploadEnvelopeReasonDuplicatePart,
		UploadEnvelopeReasonUnexpectedPart,
		UploadEnvelopeReasonInvalidPartContentType,
		UploadEnvelopeReasonInvalidMetadataEncoding,
		UploadEnvelopeReasonMalformedMetadataJSON,
	}
	if got := SharedUploadEnvelopeReasonCodes(); !reflect.DeepEqual(got, wantReasons) {
		t.Fatalf("unexpected reason registry: got %#v want %#v", got, wantReasons)
	}
	wantMetadataTypes := []string{"application/json", "application/json; charset=utf-8"}
	if got := MetadataUploadEnvelopeContentTypes(); !reflect.DeepEqual(got, wantMetadataTypes) {
		t.Fatalf("unexpected metadata content types: got %#v want %#v", got, wantMetadataTypes)
	}
}

// parseReceivedUploadEnvelope parses with a receiver that keeps the file part,
// so shape tests can compare the bytes the receiver was given.
func parseReceivedUploadEnvelope(t testing.TB, request *http.Request, policy UploadEnvelopePolicy) (UploadEnvelope, []byte, *UploadEnvelopeError) {
	t.Helper()
	var received []byte
	envelope, shapeErr, receiveErr := ParseStreamingUploadEnvelope(request, policy, 1<<20, func(source io.Reader) (string, error) {
		var err error
		received, err = io.ReadAll(source)
		digest := sha256.Sum256(received)
		return hex.EncodeToString(digest[:]), err
	})
	if receiveErr != nil {
		t.Fatalf("test receiver failed: %v", receiveErr)
	}
	return envelope, received, shapeErr
}

type uploadEnvelopeTestPart struct {
	Name        string
	ContentType string
	Filename    string
	Body        []byte
}

func validMetadataPart(body string) uploadEnvelopeTestPart {
	return uploadEnvelopeTestPart{
		Name:        "metadata",
		ContentType: "application/json",
		Body:        []byte(body),
	}
}

func validFilePart() uploadEnvelopeTestPart {
	return uploadEnvelopeTestPart{
		Name:        "file",
		ContentType: "text/csv",
		Filename:    "source.csv",
		Body:        []byte("column\nvalue\n"),
	}
}

func uploadEnvelopeRequest(t testing.TB, parts []uploadEnvelopeTestPart, contentTypeOverride string) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, part := range parts {
		header := textproto.MIMEHeader{}
		dispositionParams := map[string]string{"name": part.Name}
		if part.Filename != "" {
			dispositionParams["filename"] = part.Filename
		}
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", dispositionParams))
		if part.ContentType != "" {
			header.Set("Content-Type", part.ContentType)
		}
		partWriter, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("create multipart part %q: %v", part.Name, err)
		}
		if _, err := io.Copy(partWriter, bytes.NewReader(part.Body)); err != nil {
			t.Fatalf("write multipart part %q: %v", part.Name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/upload", &body)
	contentType := writer.FormDataContentType()
	if contentTypeOverride != "" {
		contentType = fmt.Sprintf(contentTypeOverride, writer.Boundary())
	}
	request.Header.Set("Content-Type", contentType)
	return request
}
