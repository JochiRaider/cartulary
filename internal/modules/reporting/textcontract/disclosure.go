package textcontract

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The disclosure partitions Reporting's vocabulary names besides Parties.
const (
	PublicPartition       = "public"
	InternalOnlyPartition = "internal_only"
	partyPartitionPrefix  = "party:"
)

// ValidPartyPartitionRef is the grammar of a Party partition reference:
// "party:" and then 1 to 128 Unicode scalar values with no whitespace, no C0
// or C1 control, and no ':', '/', '\\' or '#'. It says nothing about whether
// the Party exists or is eligible.
func ValidPartyPartitionRef(ref string) bool {
	segment, ok := strings.CutPrefix(ref, partyPartitionPrefix)
	if !ok || segment == "" || !utf8.ValidString(segment) || utf8.RuneCountInString(segment) > IdentifierMaxScalars {
		return false
	}
	for _, r := range segment {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(":/\\#", r) {
			return false
		}
	}
	return true
}

// ValidAuthoredPartitionRef is the partition an author may assign authored
// text: public, internal_only or a Party partition reference. blocked is never
// assignable, and no other partition exists.
func ValidAuthoredPartitionRef(ref string) bool {
	return ref == PublicPartition || ref == InternalOnlyPartition || ValidPartyPartitionRef(ref)
}

const (
	subjectPlaceholderOpen  = "{{subject:"
	subjectPlaceholderClose = "}}"
)

// ErrSubjectPlaceholder is a subject placeholder that does not terminate with
// the next "}}" or whose interior is empty (Composition REQ-RC-057).
var ErrSubjectPlaceholder = errors.New("textcontract: malformed subject placeholder")

// ScanSubjectPlaceholders splits an authored body into literal text and
// subject placeholder interiors, in order. It passes each literal run to
// literal and each interior to subject; a nil visitor skips its part. A
// malformed placeholder stops the scan with ErrSubjectPlaceholder after the
// literal before it was visited, and a visitor's error stops it with that
// error. The interior is passed exactly as written.
func ScanSubjectPlaceholders(body string, literal func(string) error, subject func(string) error) error {
	visit := func(visitor func(string) error, part string) error {
		if visitor == nil {
			return nil
		}
		return visitor(part)
	}
	for {
		start := strings.Index(body, subjectPlaceholderOpen)
		if start < 0 {
			return visit(literal, body)
		}
		if err := visit(literal, body[:start]); err != nil {
			return err
		}
		rest := body[start+len(subjectPlaceholderOpen):]
		end := strings.Index(rest, subjectPlaceholderClose)
		if end <= 0 {
			return ErrSubjectPlaceholder
		}
		if err := visit(subject, rest[:end]); err != nil {
			return err
		}
		body = rest[end+len(subjectPlaceholderClose):]
	}
}
