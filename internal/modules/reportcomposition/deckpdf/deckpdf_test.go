package deckpdf_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckpdf"
)

// file builds a PDF with one object per entry of objects, numbered from 1,
// and a trailer naming object 1 as the catalog.
func file(objects ...string) []byte {
	var b strings.Builder
	b.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	for i, object := range objects {
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \ntrailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n0\n%%%%EOF\n", len(objects)+1, len(objects)+1)
	return []byte(b.String())
}

// stream is a stream object whose data is data, with a direct length.
func stream(data string) string {
	return fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>\nstream\n%s\nendstream", len(data), data)
}

func pages(n int, extra string) []string {
	kids := make([]string, n)
	for i := range kids {
		kids[i] = fmt.Sprintf("%d 0 R", i+3)
	}
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n)}
	for i := 0; i < n; i++ {
		objects = append(objects, fmt.Sprintf("<< /Type/Page /Parent 2 0 R /MediaBox [0 0 960 540] /Contents %d 0 R %s>>", n+3+i, extra))
	}
	for i := 0; i < n; i++ {
		objects = append(objects, stream("q 1 0 0 1 0 0 cm BT /F1 12 Tf (x) Tj ET Q"))
	}
	return objects
}

// TestDeckPDFCountsPagesAndSkipsData_Unit admits a file whose stream data,
// strings and comments spell refused names, which are not structure, and
// counts its page objects but not its page tree.
func TestDeckPDFCountsPagesAndSkipsData_Unit(t *testing.T) {
	objects := pages(3, "/Annots [<< /Type /Annot /Subtype /Link /Rect [0 0 1 1] /Dest [3 0 R /Fit] >>] ")
	objects = append(objects,
		stream("x\x9c/JS /URI /JavaScript (endobj) << >> ] ) stream"),
		"<< /Title (Deck /URI \\(text\\) /JS) /Producer <2F4A53> >>",
		"% /JavaScript in a comment\n<< /Length 9 0 R >>\nstream\n/Launch\nendstream",
		"[1 0 R [2 0 R] << /Nested [<< /Type /Page >>] >>]",
	)
	summary, err := deckpdf.Inspect(file(objects...))
	if err != nil {
		t.Fatal(err)
	}
	// Three pages plus the /Type /Page dictionary nested in an array.
	if summary.Pages != 4 {
		t.Fatalf("pages %d, want 4", summary.Pages)
	}
}

// TestDeckPDFRefusesActiveContent_Unit refuses every refused name in a page
// dictionary, also when spelled with #xx escapes.
func TestDeckPDFRefusesActiveContent_Unit(t *testing.T) {
	for _, entry := range []string{
		"/AA << /O << /S /JavaScript /JS (app.alert(1)) >> >>",
		"/Annots [<< /Subtype /Link /A << /S /URI /URI (https://example.com) >> >>]",
		"/Annots [<< /Subtype /Link /A << /S /Launch /F (calc) >> >>]",
		"/Annots [<< /Subtype /Link /A << /S /GoToR /F (other.pdf) /D [0 /Fit] >> >>]",
		"/Annots [<< /Subtype /Link /A << /S /GoToE /T << /R /C >> >> >>]",
		"/Annots [<< /Subtype /Link /A << /S /SubmitForm /F (x) >> >>]",
		"/Annots [<< /Subtype /Link /A << /S /ImportData /F (x) >> >>]",
		"/Annots [<< /Subtype /FileAttachment /FS << /Type /Filespec /EF << /F 9 0 R >> >> >>]",
		"/Annots [<< /Subtype /RichMedia >>]",
		"/Annots [<< /Subtype /Movie >>]",
		"/Annots [<< /Subtype /Sound >>]",
		"/Names << /EmbeddedFiles 9 0 R >>",
		"/Ref << /Type /EmbeddedFile >>",
		"/AcroForm << /XFA 9 0 R >>",
		"/OpenAction [3 0 R /Fit]",
		"/Container << /Type /ObjStm /N 1 /First 4 >>",
		"/Encrypt << /Filter /Standard >>",
		"/A << /S /J#61vaScript >>",
		"/A << /S /#55RI >>",
		"/#55#52#49 (escaped key)",
	} {
		_, err := deckpdf.Inspect(file(pages(1, entry+" ")...))
		if !errors.Is(err, deckpdf.ErrActiveContent) {
			t.Errorf("%s: %v, want active content", entry, err)
		}
	}
}

// TestDeckPDFRefusesUnreadableFiles_Unit refuses a file it cannot read to
// its end.
func TestDeckPDFRefusesUnreadableFiles_Unit(t *testing.T) {
	good := string(file(pages(1, "")...))
	for name, data := range map[string]string{
		"no header":             strings.TrimPrefix(good, "%PDF-1.7"),
		"unterminated string":   good + "(open",
		"unterminated hex":      good + "<4142",
		"open dictionary":       good + "<< /Type /Page",
		"unbalanced close":      good + ">>",
		"unbalanced array":      good + "]",
		"value where key due":   good + "<< 1 2 >>",
		"stream without dict":   good + "stream\nabc\nendstream",
		"stream not ended":      good + "<< /Length 3 >>\nstream\nabc",
		"length past the end":   good + "<< /Length 99 >>\nstream\nabc\nendstream",
		"length short of end":   good + "<< /Length 1 >>\nstream\nabc\nendstream",
		"no line after stream":  good + "<< /Length 3 >>\nstream abc\nendstream",
		"bad name escape":       good + "<< /A#zz 1 >>",
		"stray brace":           good + "{",
		"unterminated by close": good + "(a (b) c",
	} {
		if _, err := deckpdf.Inspect([]byte(data)); !errors.Is(err, deckpdf.ErrUnreadable) {
			t.Errorf("%s: %v, want unreadable", name, err)
		}
	}
}
