// Package deckpdf checks the PDF of a deck export (Report Composition
// REQ-RC-133): how many pages it has, and that it holds no JavaScript, no
// embedded file and no action that opens an address. It reads the file's
// objects as PDF syntax defines them and skips the data of each stream, so
// drawing data is never read as structure. A file it cannot read to the end
// is refused, and so is one that keeps objects where it cannot read them: in
// compressed object streams or under encryption.
package deckpdf

import (
	"bytes"
	"errors"
	"strconv"
)

var (
	// ErrUnreadable is a file that is not a PDF this package can read to its
	// end.
	ErrUnreadable = errors.New("deckpdf: the file is not a readable PDF")
	// ErrActiveContent is a file that names something REQ-RC-133 refuses.
	ErrActiveContent = errors.New("deckpdf: the file holds refused content")
)

// refusedNames are the PDF names whose presence refuses a deck export: active
// content, embedded files, actions that reach outside the document, forms and
// media, and the containers a reader cannot see inside (object streams and
// encryption).
var refusedNames = map[string]bool{
	"AA": true, "AcroForm": true, "EmbeddedFile": true, "EmbeddedFiles": true,
	"Encrypt": true, "Filespec": true, "GoToE": true, "GoToR": true,
	"ImportData": true, "JS": true, "JavaScript": true, "Launch": true,
	"Movie": true, "ObjStm": true, "OpenAction": true, "RichMedia": true,
	"Sound": true, "SubmitForm": true, "URI": true, "XFA": true,
}

// Summary is what Inspect learned of an admitted file.
type Summary struct {
	// Pages is the number of page objects.
	Pages int
}

// dictionary is the reading state of one open dictionary.
type dictionary struct {
	// arrays is the array depth at which the dictionary opened. Its keys and
	// values are read at that depth; deeper tokens belong to a value.
	arrays int
	// expectKey is true when the next token at the dictionary's depth is a
	// key, and false while a value is due.
	expectKey bool
	key       string
	page      bool
	// length is the dictionary's direct /Length, or -1.
	length int64
}

// Inspect reads every object of file and returns its page count, or an error
// wrapping ErrUnreadable or ErrActiveContent.
func Inspect(file []byte) (Summary, error) {
	if !bytes.HasPrefix(file, []byte("%PDF-1.")) {
		return Summary{}, ErrUnreadable
	}
	r := reader{scanner: scanner{data: file}}
	return r.read()
}

type reader struct {
	scanner scanner
	dicts   []dictionary
	summary Summary
	// closed is the dictionary that closed with the previous token, which a
	// stream keyword right after it describes.
	closed *dictionary
}

// current is the innermost dictionary when the scanner is at its depth, so
// that the token just read is one of its keys or values.
func (r *reader) current() *dictionary {
	if len(r.dicts) == 0 {
		return nil
	}
	d := &r.dicts[len(r.dicts)-1]
	if d.arrays != r.scanner.arrays {
		return nil
	}
	return d
}

// valueDone records that a value of the current dictionary ended.
func (r *reader) valueDone() {
	if d := r.current(); d != nil && !d.expectKey {
		d.expectKey = true
	}
}

func (r *reader) read() (Summary, error) {
	for {
		t, err := r.scanner.next()
		if err != nil {
			return Summary{}, err
		}
		closed := r.closed
		r.closed = nil
		switch t.kind {
		case tokenEnd:
			if len(r.dicts) != 0 || r.scanner.arrays != 0 {
				return Summary{}, ErrUnreadable
			}
			return r.summary, nil
		case tokenDictOpen:
			if d := r.current(); d != nil && d.expectKey {
				return Summary{}, ErrUnreadable
			}
			r.dicts = append(r.dicts, dictionary{arrays: r.scanner.arrays, expectKey: true, length: -1})
		case tokenDictClose:
			d := r.current()
			if d == nil || !d.expectKey {
				return Summary{}, ErrUnreadable
			}
			done := *d
			r.dicts = r.dicts[:len(r.dicts)-1]
			if done.page {
				r.summary.Pages++
			}
			r.closed = &done
			r.valueDone()
		case tokenArrayOpen:
			if len(r.dicts) > 0 && r.dicts[len(r.dicts)-1].arrays == r.scanner.arrays-1 && r.dicts[len(r.dicts)-1].expectKey {
				return Summary{}, ErrUnreadable
			}
		case tokenArrayClose:
			r.valueDone()
		case tokenName:
			if refusedNames[t.text] {
				return Summary{}, ErrActiveContent
			}
			d := r.current()
			switch {
			case d == nil:
			case d.expectKey:
				d.key, d.expectKey = t.text, false
			default:
				if d.key == "Type" && t.text == "Page" {
					d.page = true
				}
				d.expectKey = true
			}
		case tokenInteger:
			reference := r.scanner.followedByReference()
			if d := r.current(); d != nil && !d.expectKey {
				if d.key == "Length" && !reference {
					d.length = t.integer
				}
				d.expectKey = true
			} else if d != nil {
				return Summary{}, ErrUnreadable
			}
		case tokenStream:
			if closed == nil {
				return Summary{}, ErrUnreadable
			}
			if err := r.scanner.skipStream(closed.length); err != nil {
				return Summary{}, err
			}
		default:
			if d := r.current(); d != nil {
				if d.expectKey {
					return Summary{}, ErrUnreadable
				}
				d.expectKey = true
			}
		}
	}
}

type tokenKind int

const (
	tokenEnd tokenKind = iota
	tokenDictOpen
	tokenDictClose
	tokenArrayOpen
	tokenArrayClose
	tokenName
	tokenInteger
	tokenStream
	// tokenOther is a string, a real number or a keyword other than stream.
	tokenOther
)

type token struct {
	kind    tokenKind
	text    string
	integer int64
}

type scanner struct {
	data   []byte
	pos    int
	arrays int
}

func isWhitespace(c byte) bool {
	return c == 0 || c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == ' '
}

func isDelimiter(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

func isRegular(c byte) bool { return !isWhitespace(c) && !isDelimiter(c) }

func (s *scanner) skipSpaceAndComments() {
	for s.pos < len(s.data) {
		c := s.data[s.pos]
		switch {
		case isWhitespace(c):
			s.pos++
		case c == '%':
			for s.pos < len(s.data) && s.data[s.pos] != '\n' && s.data[s.pos] != '\r' {
				s.pos++
			}
		default:
			return
		}
	}
}

// next reads one token. Strings are read and dropped: their contents are
// text, never structure.
func (s *scanner) next() (token, error) {
	s.skipSpaceAndComments()
	if s.pos >= len(s.data) {
		return token{kind: tokenEnd}, nil
	}
	switch c := s.data[s.pos]; c {
	case '<':
		if s.pos+1 < len(s.data) && s.data[s.pos+1] == '<' {
			s.pos += 2
			return token{kind: tokenDictOpen}, nil
		}
		end := bytes.IndexByte(s.data[s.pos:], '>')
		if end < 0 {
			return token{}, ErrUnreadable
		}
		s.pos += end + 1
		return token{kind: tokenOther}, nil
	case '>':
		if s.pos+1 < len(s.data) && s.data[s.pos+1] == '>' {
			s.pos += 2
			return token{kind: tokenDictClose}, nil
		}
		return token{}, ErrUnreadable
	case '[':
		s.pos++
		s.arrays++
		return token{kind: tokenArrayOpen}, nil
	case ']':
		if s.arrays == 0 {
			return token{}, ErrUnreadable
		}
		s.pos++
		s.arrays--
		return token{kind: tokenArrayClose}, nil
	case '(':
		return token{kind: tokenOther}, s.skipLiteralString()
	case ')', '{', '}':
		return token{}, ErrUnreadable
	case '/':
		name, err := s.readName()
		return token{kind: tokenName, text: name}, err
	}
	start := s.pos
	for s.pos < len(s.data) && isRegular(s.data[s.pos]) {
		s.pos++
	}
	word := string(s.data[start:s.pos])
	if word == "stream" {
		return token{kind: tokenStream}, nil
	}
	if integer, err := strconv.ParseInt(word, 10, 64); err == nil {
		return token{kind: tokenInteger, integer: integer}, nil
	}
	return token{kind: tokenOther, text: word}, nil
}

// readName reads a name after its solidus, decoding #xx escapes, so an
// escaped spelling of a refused name is refused too.
func (s *scanner) readName() (string, error) {
	s.pos++
	var name []byte
	for s.pos < len(s.data) && isRegular(s.data[s.pos]) {
		c := s.data[s.pos]
		if c != '#' {
			name = append(name, c)
			s.pos++
			continue
		}
		if s.pos+2 >= len(s.data) {
			return "", ErrUnreadable
		}
		value, err := strconv.ParseUint(string(s.data[s.pos+1:s.pos+3]), 16, 8)
		if err != nil {
			return "", ErrUnreadable
		}
		name = append(name, byte(value))
		s.pos += 3
	}
	return string(name), nil
}

// skipLiteralString skips a parenthesized string with its nested
// parentheses and backslash escapes.
func (s *scanner) skipLiteralString() error {
	depth := 0
	for s.pos < len(s.data) {
		c := s.data[s.pos]
		s.pos++
		switch c {
		case '\\':
			s.pos++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return nil
			}
		}
	}
	return ErrUnreadable
}

// followedByReference reports whether a generation number and R follow the
// integer just read, making it an indirect reference, and consumes them if
// so; otherwise it reads nothing.
func (s *scanner) followedByReference() bool {
	saved, savedArrays := s.pos, s.arrays
	generation, err := s.next()
	if err == nil && generation.kind == tokenInteger {
		marker, err := s.next()
		if err == nil && marker.kind == tokenOther && marker.text == "R" {
			return true
		}
	}
	s.pos, s.arrays = saved, savedArrays
	return false
}

// skipStream skips a stream's data after its keyword: one end of line, then
// length bytes when the dictionary gave a direct length, or else up to the
// endstream keyword, which must follow.
func (s *scanner) skipStream(length int64) error {
	switch {
	case bytes.HasPrefix(s.data[s.pos:], []byte("\r\n")):
		s.pos += 2
	case bytes.HasPrefix(s.data[s.pos:], []byte("\n")):
		s.pos++
	default:
		return ErrUnreadable
	}
	if length >= 0 {
		if length > int64(len(s.data)-s.pos) {
			return ErrUnreadable
		}
		s.pos += int(length)
	} else {
		end := bytes.Index(s.data[s.pos:], []byte("endstream"))
		if end < 0 {
			return ErrUnreadable
		}
		s.pos += end
	}
	s.skipSpaceAndComments()
	const keyword = "endstream"
	if !bytes.HasPrefix(s.data[s.pos:], []byte(keyword)) || (s.pos+len(keyword) < len(s.data) && isRegular(s.data[s.pos+len(keyword)])) {
		return ErrUnreadable
	}
	s.pos += len(keyword)
	return nil
}
