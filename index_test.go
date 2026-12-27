package xref_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"reflect"
	"testing"

	xref "github.com/coreyhaines31/go-cross-references"
)

// sample is data in the bundled file's format. It is made up for these tests and is not TSK.
const sample = `# sample data for tests, not TSK
1	1	1	1	43.1.1-3;58.11.3
1	1	1	2	19.33.6;43.1.1-3;19.33.9
1	1	1	3	58.11.3
1	1	2	1	18.26.7
43	3	16	1	45.5.8;62.4.9
`

func verse(book, chapter, v int) xref.Verse {
	return xref.Verse{Book: book, Chapter: chapter, Verse: v}
}

func displays(entries []xref.Entry) []string {
	var out []string
	for _, r := range xref.Flatten(entries) {
		out = append(out, r.String())
	}
	return out
}

func mustIndex(t *testing.T, text string) *xref.Index {
	t.Helper()
	idx, err := xref.FromText(text)
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestFromTextCountsVersesAndEntries(t *testing.T) {
	idx := mustIndex(t, sample)
	if idx.VerseCount() != 3 || idx.EntryCount() != 5 {
		t.Errorf("VerseCount, EntryCount = %d, %d; want 3, 5", idx.VerseCount(), idx.EntryCount())
	}
	if !idx.Contains(verse(1, 1, 1)) || idx.Contains(verse(1, 1, 3)) {
		t.Error("Contains is wrong")
	}
}

func TestEntriesAsTheDataListsThem(t *testing.T) {
	raw, err := mustIndex(t, sample).Entries(verse(1, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 3 || raw[0].Number != 1 || raw[1].Number != 2 || xref.ReferenceCount(raw) != 6 {
		t.Fatalf("Entries = %+v", raw)
	}
	want := xref.Reference{Book: 43, Chapter: 1, Verse: 1, EndChapter: 1, EndVerse: 3}
	if raw[1].References[1] != want {
		t.Errorf("raw[1].References[1] = %+v, want %+v", raw[1].References[1], want)
	}
}

func TestLookupKeepsEachReferenceOnceWhereItFirstAppears(t *testing.T) {
	found, err := mustIndex(t, sample).Lookup(verse(1, 1, 1), xref.NoLimit)
	if err != nil {
		t.Fatal(err)
	}
	// Entry 3 held only a repeat, so it is gone.
	if len(found) != 2 || found[1].Number != 2 {
		t.Fatalf("Lookup = %+v", found)
	}
	want := []string{"John 1:1-3", "Hebrews 11:3", "Psalms 33:6", "Psalms 33:9"}
	if got := displays(found); !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup = %q, want %q", got, want)
	}
}

func TestLookupStopsAtTheLimitAcrossEntries(t *testing.T) {
	idx := mustIndex(t, sample)
	tests := []struct {
		limit   int
		want    []string
		entries int
	}{
		{3, []string{"John 1:1-3", "Hebrews 11:3", "Psalms 33:6"}, 2},
		{1, []string{"John 1:1-3"}, 1},
		{0, nil, 0},
		{-5, []string{"John 1:1-3", "Hebrews 11:3", "Psalms 33:6", "Psalms 33:9"}, 2},
	}
	for _, tt := range tests {
		got, err := idx.Lookup(verse(1, 1, 1), tt.limit)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(displays(got), tt.want) || len(got) != tt.entries {
			t.Errorf("Lookup(limit %d) = %q in %d entries, want %q in %d", tt.limit, displays(got), len(got), tt.want, tt.entries)
		}
	}
}

func TestLookupReturnsNothingForAVerseWithoutEntries(t *testing.T) {
	idx := mustIndex(t, sample)
	for _, v := range []xref.Verse{verse(1, 1, 3), verse(66, 22, 21)} {
		if got, err := idx.Lookup(v, 5); err != nil || len(got) != 0 {
			t.Errorf("Lookup(%v) = %+v, %v; want nothing", v, got, err)
		}
	}
}

func TestFromBytesReadsGzipAndPlainTextAlike(t *testing.T) {
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	zw.Write([]byte(sample))
	zw.Close()
	for _, b := range [][]byte{[]byte(sample), packed.Bytes()} {
		idx, err := xref.FromBytes(b)
		if err != nil {
			t.Fatal(err)
		}
		got, err := idx.Lookup(verse(43, 3, 16), xref.NoLimit)
		if err != nil || idx.EntryCount() != 5 || !reflect.DeepEqual(displays(got), []string{"Romans 5:8", "1 John 4:9"}) {
			t.Errorf("FromBytes: %d entries, lookup %q, %v", idx.EntryCount(), displays(got), err)
		}
	}
}

func badData(t *testing.T, err error) *xref.BadDataError {
	t.Helper()
	var bad *xref.BadDataError
	if !errors.As(err, &bad) {
		t.Fatalf("error = %v, want a *BadDataError", err)
	}
	return bad
}

func TestFromTextReportsTheLineOfAMalformedEntry(t *testing.T) {
	tests := []struct {
		text string
		want xref.BadDataError
	}{
		{"# c\n1\t1\t1\t1\t2.1.1\n1\t1\t2\t1\n", xref.BadDataError{Line: 3, Reason: "expected 5 tab-separated fields, found 4"}},
		{"1\tx\t1\t1\t2.1.1\n", xref.BadDataError{Line: 1, Reason: "expected a number"}},
		{"1\t1\t1\t1234567\t2.1.1\n", xref.BadDataError{Line: 1, Reason: "expected a number"}},
		{"1\t1\t1\t1\t2.1.1\n1\t1\t2\t1\t2.1.1\n1\t1\t1\t2\t2.1.2\n", xref.BadDataError{Line: 3, Reason: "this verse's lines are not next to each other"}},
		{"# only a comment\n", xref.BadDataError{Line: 0, Reason: "no entries"}},
		{"", xref.BadDataError{Line: 0, Reason: "no entries"}},
	}
	for _, tt := range tests {
		_, err := xref.FromText(tt.text)
		if got := badData(t, err); *got != tt.want {
			t.Errorf("FromText(%q) error = %+v, want %+v", tt.text, *got, tt.want)
		}
	}
}

func TestFromBytesRefusesDamagedAndNonTextData(t *testing.T) {
	if _, err := xref.FromBytes([]byte{0x1f, 0x8b, 8, 0, 0, 0}); badData(t, err).Line != 0 {
		t.Errorf("damaged gzip: %v", err)
	}
	_, err := xref.FromBytes([]byte{0xff, 0xfe, '\t'})
	if got := badData(t, err); *got != (xref.BadDataError{Line: 0, Reason: "not UTF-8 text"}) {
		t.Errorf("non-text: %+v", *got)
	}
}

func TestFromBytesCapsDecompressedSize(t *testing.T) {
	zip := func(n int) []byte {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		zw.Write([]byte("1\t1\t1\t1\t2.1.1\n"))
		zw.Write(bytes.Repeat([]byte("#"), n-len("1\t1\t1\t1\t2.1.1\n")))
		zw.Close()
		return b.Bytes()
	}
	if _, err := xref.FromBytes(zip(xref.MaxDataBytes)); err != nil {
		t.Errorf("exactly MaxDataBytes: %v", err)
	}
	if _, err := xref.FromBytes(zip(xref.MaxDataBytes + 1)); badData(t, err).Line != 0 {
		t.Errorf("over MaxDataBytes: %v", err)
	}
}

func TestLookupReportsABadReferenceWithItsLine(t *testing.T) {
	idx := mustIndex(t, "# c\n1\t1\t1\t1\t2.1.1;70.1.1\n")
	_, err := idx.Lookup(verse(1, 1, 1), xref.NoLimit)
	if got := badData(t, err); *got != (xref.BadDataError{Line: 2, Reason: `"70.1.1": no book 70`}) {
		t.Errorf("Lookup error = %+v", *got)
	}
}

func TestDedupe(t *testing.T) {
	r := func(b, c, v int) xref.Reference {
		return xref.Reference{Book: b, Chapter: c, Verse: v, EndChapter: c, EndVerse: v}
	}
	in := []xref.Entry{
		{Number: 1, References: []xref.Reference{r(1, 1, 1), r(1, 1, 1), r(2, 1, 1)}},
		{Number: 4, References: []xref.Reference{r(2, 1, 1)}},
		{Number: 7, References: []xref.Reference{r(3, 1, 1), r(1, 1, 1)}},
	}
	want := []xref.Entry{
		{Number: 1, References: []xref.Reference{r(1, 1, 1), r(2, 1, 1)}},
		{Number: 7, References: []xref.Reference{r(3, 1, 1)}},
	}
	if got := xref.Dedupe(in, xref.NoLimit); !reflect.DeepEqual(got, want) {
		t.Errorf("Dedupe = %+v, want %+v", got, want)
	}
	if got := xref.Dedupe(in, 2); !reflect.DeepEqual(got, want[:1]) {
		t.Errorf("Dedupe(limit 2) = %+v, want %+v", got, want[:1])
	}
}
