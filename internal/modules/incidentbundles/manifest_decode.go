package incidentbundles

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// errManifestRefused unwinds the manifest decoder at a form that fails
// admission whatever the bundle version.
var errManifestRefused = errors.New("incident bundle manifest refused")

// decodeManifest admits manifest.json as a closed object (Core 01
// REQ-01-433): one JSON object in valid UTF-8 with no repeated member at any
// depth; required_capabilities an array of strings and bundle_version an
// integer, both judged before any other member; then exactly the members
// version 8 defines, each in its own JSON type, with files[] holding at most
// maxFiles entries, the members the archive has. It reads the manifest once,
// keeps only what version 8 defines and never re-encodes it, so what it holds
// is bounded by the manifest's legal size, not by its bytes. The incident
// family binds incident_key to data/incident.json. It also reports whether the
// manifest asks for any capability.
func decodeManifest(manifestBytes []byte, maxFiles int) (bundleManifest, bool, error) {
	malformed := &verificationError{ReasonCode: "malformed_manifest"}
	if canonicaljson.ValidateUnicode(manifestBytes) != nil || !json.Valid(manifestBytes) {
		return bundleManifest{}, false, malformed
	}
	tokens := json.NewDecoder(bytes.NewReader(manifestBytes))
	tokens.UseNumber()
	decoder := &manifestDecoder{tokens: tokens, maxFiles: maxFiles, members: map[string]struct{}{}}
	if err := decoder.decode(); err != nil {
		return bundleManifest{}, false, malformed
	}
	if decoder.manifest.BundleVersion != bundleVersion {
		return bundleManifest{}, false, &verificationError{ReasonCode: "unsupported_bundle_version"}
	}
	manifest := decoder.manifest
	if decoder.misshapen || len(decoder.members) != len(manifestMembers) ||
		!canonicalUUIDText(manifest.BundleID) || !canonicalUUIDText(manifest.IncidentID) || !canonicalUTCTimestamp(manifest.ExportedAt) {
		return bundleManifest{}, false, malformed
	}
	return manifest, len(manifest.RequiredCapabilities) > 0, nil
}

// manifestDecoder reads manifest.json token by token into the typed manifest.
// A repeated member at any depth, and a required_capabilities or
// bundle_version of the wrong type, refuse the manifest at once. Any other
// form version 8 refuses only marks it misshapen, so a later version's
// manifest is still read to its end and reported by its version.
type manifestDecoder struct {
	tokens   *json.Decoder
	maxFiles int
	manifest bundleManifest
	// members holds the top-level member names read so far.
	members   map[string]struct{}
	misshapen bool
}

// decode reads the top-level object. A nil result means the manifest is one
// object without a repeated member, holding a well-typed
// required_capabilities and bundle_version.
func (d *manifestDecoder) decode() error {
	if !d.delimiter('{') {
		return errManifestRefused
	}
	var capabilities, version bool
	for d.tokens.More() {
		name, err := d.memberName(d.members)
		if err != nil {
			return err
		}
		switch name {
		case "required_capabilities":
			values, ok, err := d.strings()
			if err != nil || !ok {
				return errors.Join(err, errManifestRefused)
			}
			d.manifest.RequiredCapabilities, capabilities = values, true
		case "bundle_version":
			value, ok, err := d.integer()
			if err != nil || !ok {
				return errors.Join(err, errManifestRefused)
			}
			d.manifest.BundleVersion, version = int(value), true
		case "optional_sections":
			values, ok, err := d.strings()
			if err != nil {
				return err
			}
			d.manifest.OptionalSections = values
			d.misshapen = d.misshapen || !ok
		case "files":
			if err := d.files(); err != nil {
				return err
			}
		default:
			target := d.stringMember(name)
			if target == nil {
				d.misshapen = true
				if err := d.skipValue(); err != nil {
					return err
				}
				continue
			}
			value, ok, err := d.string()
			if err != nil {
				return err
			}
			*target = value
			d.misshapen = d.misshapen || !ok
		}
	}
	if !d.delimiter('}') || !capabilities || !version {
		return errManifestRefused
	}
	return nil
}

// stringMember is the field of a top-level member whose value is a string, or
// nil for a member version 8 does not define.
func (d *manifestDecoder) stringMember(name string) *string {
	switch name {
	case "bundle_format":
		return &d.manifest.BundleFormat
	case "bundle_id":
		return &d.manifest.BundleID
	case "incident_id":
		return &d.manifest.IncidentID
	case "incident_key":
		return &d.manifest.IncidentKey
	case "exported_at":
		return &d.manifest.ExportedAt
	case "source_change_set_high_watermark":
		return &d.manifest.SourceChangeSetHighWatermark
	case "history_mode":
		return &d.manifest.HistoryMode
	case "blob_mode":
		return &d.manifest.BlobMode
	case "reference_pack_mode":
		return &d.manifest.ReferencePackMode
	}
	return nil
}

// files reads files[]: an array of objects with exactly path, sha256,
// size_bytes and required. It keeps at most maxFiles entries.
func (d *manifestDecoder) files() error {
	token, err := d.tokens.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('[') {
		d.misshapen = true
		return d.skipRest(token)
	}
	for d.tokens.More() {
		if len(d.manifest.Files) == d.maxFiles {
			d.misshapen = true
			if err := d.skipValue(); err != nil {
				return err
			}
			continue
		}
		file, ok, err := d.file()
		if err != nil {
			return err
		}
		d.manifest.Files = append(d.manifest.Files, file)
		d.misshapen = d.misshapen || !ok
	}
	if !d.delimiter(']') {
		return errManifestRefused
	}
	return nil
}

// file reads one files[] entry and reports whether it has exactly its
// members, each of its type: size_bytes a non-negative integer and required a
// boolean.
func (d *manifestDecoder) file() (manifestFile, bool, error) {
	token, err := d.tokens.Token()
	if err != nil {
		return manifestFile{}, false, err
	}
	if token != json.Delim('{') {
		return manifestFile{}, false, d.skipRest(token)
	}
	var file manifestFile
	members := map[string]struct{}{}
	shaped := true
	for d.tokens.More() {
		name, err := d.memberName(members)
		if err != nil {
			return manifestFile{}, false, err
		}
		ok := false
		switch name {
		case "path":
			file.Path, ok, err = d.string()
		case "sha256":
			file.SHA256, ok, err = d.string()
		case "size_bytes":
			file.SizeBytes, ok, err = d.integer()
			ok = ok && file.SizeBytes >= 0
		case "required":
			file.Required, ok, err = d.boolean()
		default:
			err = d.skipValue()
		}
		if err != nil {
			return manifestFile{}, false, err
		}
		shaped = shaped && ok
	}
	if !d.delimiter('}') {
		return manifestFile{}, false, errManifestRefused
	}
	return file, shaped && len(members) == len(manifestFileMembers), nil
}

// memberName reads one member name of an object and records it in names,
// refusing the manifest when the object already has it.
func (d *manifestDecoder) memberName(names map[string]struct{}) (string, error) {
	token, err := d.tokens.Token()
	name, ok := token.(string)
	if err != nil || !ok {
		return "", errors.Join(err, errManifestRefused)
	}
	if _, repeated := names[name]; repeated {
		return "", errManifestRefused
	}
	names[name] = struct{}{}
	return name, nil
}

// string reads one value and reports whether it is a string.
func (d *manifestDecoder) string() (string, bool, error) {
	token, err := d.tokens.Token()
	if err != nil {
		return "", false, err
	}
	value, ok := token.(string)
	if !ok {
		return "", false, d.skipRest(token)
	}
	return value, true, nil
}

// integer reads one value and reports whether it is an integer in int64.
func (d *manifestDecoder) integer() (int64, bool, error) {
	token, err := d.tokens.Token()
	if err != nil {
		return 0, false, err
	}
	number, ok := token.(json.Number)
	if !ok {
		return 0, false, d.skipRest(token)
	}
	value, err := strconv.ParseInt(string(number), 10, 64)
	return value, err == nil, nil
}

// boolean reads one value and reports whether it is true or false.
func (d *manifestDecoder) boolean() (bool, bool, error) {
	token, err := d.tokens.Token()
	if err != nil {
		return false, false, err
	}
	value, ok := token.(bool)
	if !ok {
		return false, false, d.skipRest(token)
	}
	return value, true, nil
}

// strings reads one value and reports whether it is an array of strings.
func (d *manifestDecoder) strings() ([]string, bool, error) {
	token, err := d.tokens.Token()
	if err != nil {
		return nil, false, err
	}
	if token != json.Delim('[') {
		return nil, false, d.skipRest(token)
	}
	values := []string{}
	shaped := true
	for d.tokens.More() {
		value, ok, err := d.string()
		if err != nil {
			return nil, false, err
		}
		values = append(values, value)
		shaped = shaped && ok
	}
	if !d.delimiter(']') {
		return nil, false, errManifestRefused
	}
	return values, shaped, nil
}

// skipValue reads one value without keeping it.
func (d *manifestDecoder) skipValue() error {
	token, err := d.tokens.Token()
	if err != nil {
		return err
	}
	return d.skipRest(token)
}

// skipRest reads the rest of the value token begins, nothing for a scalar,
// refusing the manifest at a repeated member at any depth. It holds one
// object's member names at a time per open object.
func (d *manifestDecoder) skipRest(token json.Token) error {
	delimiter, composite := token.(json.Delim)
	if !composite {
		return nil
	}
	names := map[string]struct{}{}
	for d.tokens.More() {
		if delimiter == '{' {
			if _, err := d.memberName(names); err != nil {
				return err
			}
		}
		if err := d.skipValue(); err != nil {
			return err
		}
	}
	_, err := d.tokens.Token()
	return err
}

// delimiter reads one token and reports whether it is want.
func (d *manifestDecoder) delimiter(want json.Delim) bool {
	token, err := d.tokens.Token()
	return err == nil && token == want
}
