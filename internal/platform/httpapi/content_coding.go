package httpapi

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"sync"
)

// prefersGzip reports whether a request prefers the gzip form of an answer
// that has one, as Core 01 REQ-01-726 reads Accept-Encoding: gzip has a weight
// above zero that is not below the weight the request gives identity by name.
// A request for a range does not, because a range counts the file's own bytes.
func prefersGzip(r *http.Request) bool {
	if len(r.Header.Values("Range")) != 0 {
		return false
	}
	weights, ok := acceptedCodings(r.Header.Values("Accept-Encoding"))
	if !ok {
		return false
	}
	gzip, named := weights["gzip"]
	if !named {
		gzip = weights["*"]
	}
	return gzip > 0 && gzip >= weights["identity"]
}

// acceptedCodings reads the field lines of an Accept-Encoding header as one
// list (RFC 9110 §12.5.3) and returns each coding's weight in thousandths. It
// reports false for a list that does not parse, and for one that names a
// coding twice, which gives that coding no single weight.
func acceptedCodings(lines []string) (map[string]int, bool) {
	weights := make(map[string]int)
	for member := range strings.SplitSeq(strings.Join(lines, ","), ",") {
		member = strings.Trim(member, " \t")
		if member == "" {
			continue
		}
		coding, parameter, weighted := strings.Cut(member, ";")
		coding = strings.ToLower(strings.TrimRight(coding, " \t"))
		if coding == "x-gzip" {
			coding = "gzip"
		}
		weight := 1000
		if weighted {
			var ok bool
			if weight, ok = codingWeight(strings.TrimLeft(parameter, " \t")); !ok {
				return nil, false
			}
		}
		if _, repeated := weights[coding]; repeated || !isToken(coding) {
			return nil, false
		}
		weights[coding] = weight
	}
	return weights, true
}

// codingWeight reads "q=" and a qvalue (RFC 9110 §12.4.2): 0 to 1 with at most
// three decimals.
func codingWeight(parameter string) (int, bool) {
	if len(parameter) < 3 || (parameter[0] != 'q' && parameter[0] != 'Q') || parameter[1] != '=' {
		return 0, false
	}
	whole, decimals, pointed := strings.Cut(parameter[2:], ".")
	if (whole != "0" && whole != "1") || len(decimals) > 3 {
		return 0, false
	}
	weight := int(whole[0] - '0')
	if !pointed {
		return weight * 1000, true
	}
	for place := range 3 {
		digit := byte('0')
		if place < len(decimals) {
			digit = decimals[place]
		}
		if digit < '0' || digit > '9' {
			return 0, false
		}
		weight = weight*10 + int(digit-'0')
	}
	return weight, weight <= 1000
}

func isToken(value string) bool {
	for index := range len(value) {
		c := value[index]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && !strings.ContainsRune("!#$%&'*+-.^_`|~", rune(c)) {
			return false
		}
	}
	return value != ""
}

// gzipWriters keeps the writers of coded answers, each of which holds about
// 800 KiB. Their level is the fastest one: on a graph answer of 28 MB a higher
// level takes up to four times the processor time for a form that is at most a
// twentieth shorter.
var gzipWriters = sync.Pool{New: func() any {
	form, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed) // fails only for a level that does not exist
	return form
}}

// writeGzipJSON answers 200 with a payload's JSON in gzip form, for a request
// that prefers it and an operation that declares it (Core 01 REQ-01-727). A
// payload that fails to encode leaves the form unfinished, so a client does
// not take a part of it for the whole.
func writeGzipJSON(w http.ResponseWriter, payload any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(http.StatusOK)
	form := gzipWriters.Get().(*gzip.Writer)
	defer func() {
		form.Reset(io.Discard) // the pool keeps no request's connection
		gzipWriters.Put(form)
	}()
	form.Reset(w)
	if err := encodeJSON(form, payload); err != nil {
		return err
	}
	return form.Close()
}

// gzipAnswer names the coding of an answer whose body is already in gzip form.
// It adds Content-Encoding to the 200 answer alone: a 304 or a 412 carries no
// body, so it carries no coding.
type gzipAnswer struct{ http.ResponseWriter }

func (w gzipAnswer) WriteHeader(status int) {
	if status == http.StatusOK {
		w.Header().Set("Content-Encoding", "gzip")
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w gzipAnswer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
