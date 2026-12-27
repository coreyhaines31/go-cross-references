package xref

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// MaxDataBytes is the most bytes a gzip-compressed data file may hold once decompressed.
const MaxDataBytes = 64 << 20

// NoLimit, passed as the limit to [Index.Lookup] or [Dedupe], keeps every reference. Any
// negative limit does the same.
const NoLimit = -1

// Entry is one TSK entry for a verse: the references TSK lists under one catchword, in TSK
// order. The catchword itself is not kept.
type Entry struct {
	// Number is TSK's sort order of the entry within the verse.
	Number     int
	References []Reference
}

// BadDataError reports a data file that is not in the format tools/prepare_tsk.py writes.
type BadDataError struct {
	// Line is the line it failed on, from 1; 0 when the file as a whole is bad.
	Line   int
	Reason string
}

func (e *BadDataError) Error() string {
	if e.Line == 0 {
		return "bad TSK data: " + e.Reason
	}
	return fmt.Sprintf("bad TSK data on line %d: %s", e.Line, e.Reason)
}

// span is where one verse's lines sit in the text.
type span struct {
	from, to, line int
}

// Index is TSK data, indexed by verse. Build one with [Load], [FromBytes] or [FromText]. An
// Index is safe for concurrent use.
type Index struct {
	text    string
	spans   map[int]span
	entries int
}

// Load reads the data file at path: data/tsk.tsv.gz or an uncompressed copy of it. It returns
// the error from reading the file, or a *BadDataError when the content is not TSK data.
func Load(path string) (*Index, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return FromBytes(b)
}

// FromBytes indexes TSK data given as bytes, gzip-compressed or plain.
func FromBytes(b []byte) (*Index, error) {
	if len(b) >= 2 && b[0] == 0x1f && b[1] == 0x8b {
		plain, err := gunzip(b)
		if err != nil {
			return nil, &BadDataError{Reason: "gzip data is damaged (" + err.Error() + ")"}
		}
		b = plain
	}
	if !utf8.Valid(b) {
		return nil, &BadDataError{Reason: "not UTF-8 text"}
	}
	return FromText(string(b))
}

func gunzip(b []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	plain, err := io.ReadAll(io.LimitReader(zr, MaxDataBytes+1))
	if err != nil {
		return nil, err
	}
	if len(plain) > MaxDataBytes {
		return nil, fmt.Errorf("more than %d bytes once decompressed", MaxDataBytes)
	}
	return plain, nil
}

// FromText indexes TSK data given as text: tab-separated lines of book, chapter, verse, entry
// and references, with '#' comment lines. Each verse's lines must be next to each other.
func FromText(text string) (*Index, error) {
	idx := &Index{text: text, spans: map[int]span{}}
	lastKey := 0
	line := 0
	for at := 0; at < len(text); {
		end := lineEnd(text, at)
		line++
		if end > at && text[at] != '#' {
			f, err := fieldBounds(text, at, end, line)
			if err != nil {
				return nil, err
			}
			var n [4]int
			from := at
			for i := range n {
				if n[i], err = readNumber(text, from, f[i], line); err != nil {
					return nil, err
				}
				from = f[i] + 1
			}
			key := verseKey(n[0], n[1], n[2])
			if s, ok := idx.spans[key]; ok && key == lastKey {
				s.to = end
				idx.spans[key] = s
			} else if ok {
				return nil, &BadDataError{Line: line, Reason: "this verse's lines are not next to each other"}
			} else {
				idx.spans[key] = span{from: at, to: end, line: line}
			}
			lastKey = key
			idx.entries++
		}
		at = end + 1
	}
	if idx.entries == 0 {
		return nil, &BadDataError{Reason: "no entries"}
	}
	return idx, nil
}

// VerseCount returns how many verses have at least one entry.
func (idx *Index) VerseCount() int {
	return len(idx.spans)
}

// EntryCount returns how many entries the data holds, over all verses.
func (idx *Index) EntryCount() int {
	return idx.entries
}

// Contains reports whether TSK lists cross references for v.
func (idx *Index) Contains(v Verse) bool {
	_, ok := idx.spans[verseKey(v.Book, v.Chapter, v.Verse)]
	return ok
}

// Entries returns the entries TSK lists for v, in TSK order, exactly as the data holds them.
// It returns no entries when TSK has nothing for v, and a *BadDataError when one of v's lines
// holds a reference that cannot be read.
func (idx *Index) Entries(v Verse) ([]Entry, error) {
	s, ok := idx.spans[verseKey(v.Book, v.Chapter, v.Verse)]
	if !ok {
		return nil, nil
	}
	var out []Entry
	line := s.line
	for at := s.from; at < s.to; line++ {
		end := lineEnd(idx.text, at)
		if end > at && idx.text[at] != '#' {
			f, err := fieldBounds(idx.text, at, end, line)
			if err != nil {
				return nil, err
			}
			number, err := readNumber(idx.text, f[2]+1, f[3], line)
			if err != nil {
				return nil, err
			}
			var refs []Reference
			for _, item := range strings.Split(idx.text[f[3]+1:end], ";") {
				r, err := ParseCompact(item)
				if err != nil {
					return nil, &BadDataError{Line: line, Reason: err.Error()}
				}
				refs = append(refs, r)
			}
			out = append(out, Entry{Number: number, References: refs})
		}
		at = end + 1
	}
	return out, nil
}

// Lookup returns the cross references for v: TSK's entries in TSK order, each reference listed
// once (where it first appears), entries left empty by that dropped, and at most limit
// references in all. A negative limit, such as [NoLimit], keeps every reference.
func (idx *Index) Lookup(v Verse, limit int) ([]Entry, error) {
	entries, err := idx.Entries(v)
	if err != nil {
		return nil, err
	}
	return Dedupe(entries, limit), nil
}

// Dedupe keeps the first appearance of each reference across entries, in order, drops entries
// left empty, and stops after limit references. A negative limit keeps every reference.
func Dedupe(entries []Entry, limit int) []Entry {
	seen := map[Reference]bool{}
	full := func() bool { return limit >= 0 && len(seen) >= limit }
	var out []Entry
	for _, e := range entries {
		if full() {
			break
		}
		var kept []Reference
		for _, r := range e.References {
			if !full() && !seen[r] {
				seen[r] = true
				kept = append(kept, r)
			}
		}
		if len(kept) > 0 {
			out = append(out, Entry{Number: e.Number, References: kept})
		}
	}
	return out
}

// Flatten returns every reference in entries, in order.
func Flatten(entries []Entry) []Reference {
	var out []Reference
	for _, e := range entries {
		out = append(out, e.References...)
	}
	return out
}

// ReferenceCount returns how many references entries hold in all.
func ReferenceCount(entries []Entry) int {
	n := 0
	for _, e := range entries {
		n += len(e.References)
	}
	return n
}

func verseKey(book, chapter, verse int) int {
	return book*1_000_000 + chapter*1_000 + verse
}

// lineEnd returns the index of the newline that ends the line starting at at, or len(text).
func lineEnd(text string, at int) int {
	if i := strings.IndexByte(text[at:], '\n'); i >= 0 {
		return at + i
	}
	return len(text)
}

// fieldBounds returns the positions of the four tabs on the line text[at:end].
func fieldBounds(text string, at, end, line int) ([4]int, error) {
	var tabs [4]int
	n := 0
	for i := at; i < end; i++ {
		if text[i] == '\t' {
			if n < len(tabs) {
				tabs[n] = i
			}
			n++
		}
	}
	if n != len(tabs) {
		return tabs, &BadDataError{Line: line, Reason: fmt.Sprintf("expected 5 tab-separated fields, found %d", n+1)}
	}
	return tabs, nil
}

// readNumber reads the decimal number in text[from:to], 1 to 6 digits.
func readNumber(text string, from, to, line int) (int, error) {
	if to <= from || to-from > 6 {
		return 0, &BadDataError{Line: line, Reason: "expected a number"}
	}
	n := 0
	for i := from; i < to; i++ {
		c := text[i]
		if c < '0' || c > '9' {
			return 0, &BadDataError{Line: line, Reason: "expected a number"}
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}
