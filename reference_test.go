package xref_test

import (
	"errors"
	"strings"
	"testing"

	xref "github.com/coreyhaines31/go-cross-references"
)

func TestParseVerse(t *testing.T) {
	tests := []struct {
		text string
		want xref.Verse
	}{
		// Common forms.
		{"John 3:16", xref.Verse{Book: 43, Chapter: 3, Verse: 16}},
		{"Gen 1:1", xref.Verse{Book: 1, Chapter: 1, Verse: 1}},
		{"  ps 23:1 ", xref.Verse{Book: 19, Chapter: 23, Verse: 1}},
		{"Ps. 119:105", xref.Verse{Book: 19, Chapter: 119, Verse: 105}},
		{"John.3.16", xref.Verse{Book: 43, Chapter: 3, Verse: 16}},
		{"Song of Solomon 2:1", xref.Verse{Book: 22, Chapter: 2, Verse: 1}},
		{"\tJohn 3:16\n", xref.Verse{Book: 43, Chapter: 3, Verse: 16}},
		// Numbered books.
		{"1 John 4:8", xref.Verse{Book: 62, Chapter: 4, Verse: 8}},
		{"1 Jn 4.8", xref.Verse{Book: 62, Chapter: 4, Verse: 8}},
		{"1John4:8", xref.Verse{Book: 62, Chapter: 4, Verse: 8}},
		{"I Kings 8:27", xref.Verse{Book: 11, Chapter: 8, Verse: 27}},
		{"2 Cor 5:17", xref.Verse{Book: 47, Chapter: 5, Verse: 17}},
		// A bare verse in a one-chapter book.
		{"Jude 3", xref.Verse{Book: 65, Chapter: 1, Verse: 3}},
		{"3 John 4", xref.Verse{Book: 64, Chapter: 1, Verse: 4}},
	}
	for _, tt := range tests {
		got, err := xref.ParseVerse(tt.text)
		if err != nil || got != tt.want {
			t.Errorf("ParseVerse(%q) = %+v, %v; want %+v", tt.text, got, err, tt.want)
		}
	}
}

func TestParseVerseRefusesWhatIsNotOneVerse(t *testing.T) {
	tests := []struct{ text, reason string }{
		{"", "no book name"},
		{"3:16", "no book name"},
		{"John", "no chapter and verse"},
		{"John 3", "no verse number"},
		{"John 3:16-17", "not a range"},
		{"John 3:16,18", "not a range"},
		{"Hezekiah 1:1", "unknown book"},
		{"Jud 1:1", "could be Judges, Jude"},
		{"John 22:1", "John has 21 chapters, not 22"},
		{"Obad 2:1", "Obadiah has 1 chapter, not 2"},
		{"John 3:0", "verse numbers start at 1"},
		{"John 3:16:2", "bad number"},
		{"John 3:x", "no chapter and verse"},
		{"John 99999:1", "bad number"},
		// Only ASCII whitespace other than a vertical tab is trimmed.
		{" John 3:16", "unknown book"},
		{"Jude 3\v", "no chapter and verse"},
	}
	for _, tt := range tests {
		v, err := xref.ParseVerse(tt.text)
		var bad *xref.BadReferenceError
		if !errors.As(err, &bad) {
			t.Errorf("ParseVerse(%q) = %+v, %v; want a *BadReferenceError", tt.text, v, err)
			continue
		}
		if !strings.Contains(bad.Reason, tt.reason) {
			t.Errorf("ParseVerse(%q) reason = %q, want it to contain %q", tt.text, bad.Reason, tt.reason)
		}
	}
}

func TestBadReferenceErrorMessage(t *testing.T) {
	_, err := xref.ParseVerse(" Hezekiah 1:1")
	if got, want := err.Error(), `"Hezekiah 1:1": unknown book "Hezekiah"`; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestVersePrintsAsNameAndOSIS(t *testing.T) {
	v := xref.Verse{Book: 62, Chapter: 4, Verse: 8}
	if v.String() != "1 John 4:8" || v.OSIS() != "1John.4.8" {
		t.Errorf("got %q and %q", v.String(), v.OSIS())
	}
}

func TestParseCompact(t *testing.T) {
	tests := []struct {
		text, display, osis string
		want                xref.Reference
	}{
		{"45.5.8", "Romans 5:8", "Rom.5.8", xref.Reference{Book: 45, Chapter: 5, Verse: 8, EndChapter: 5, EndVerse: 8}},
		{"20.8.22-24", "Proverbs 8:22-24", "Prov.8.22-Prov.8.24", xref.Reference{Book: 20, Chapter: 8, Verse: 22, EndChapter: 8, EndVerse: 24}},
		{"3.12.1-13.59", "Leviticus 12:1-13:59", "Lev.12.1-Lev.13.59", xref.Reference{Book: 3, Chapter: 12, Verse: 1, EndChapter: 13, EndVerse: 59}},
	}
	for _, tt := range tests {
		r, err := xref.ParseCompact(tt.text)
		if err != nil || r != tt.want {
			t.Errorf("ParseCompact(%q) = %+v, %v; want %+v", tt.text, r, err, tt.want)
			continue
		}
		if r.String() != tt.display || r.OSIS() != tt.osis {
			t.Errorf("ParseCompact(%q) prints %q and %q, want %q and %q", tt.text, r.String(), r.OSIS(), tt.display, tt.osis)
		}
		if r.IsRange() != (tt.want.EndVerse != tt.want.Verse || tt.want.EndChapter != tt.want.Chapter) {
			t.Errorf("ParseCompact(%q).IsRange() = %v", tt.text, r.IsRange())
		}
	}
}

func TestParseCompactRefusesImpossibleReferences(t *testing.T) {
	tests := []struct{ text, reason string }{
		{"67.1.1", "no book 67"},
		{"0.1.1", "no book 0"},
		{"70.x.1", "no book 70"},
		{"1.51.1", "no such chapter or verse"},
		{"1.1.0", "no such chapter or verse"},
		{"1.1.5-3", "range ends before it starts"},
		{"1.2.5-1.9", "range ends before it starts"},
		{"1.1.1-2.3.4", "bad range end"},
		{"1.1", "expected book.chapter.verse"},
		{"x.1.1", `bad number "x"`},
		{"", "expected book.chapter.verse"},
	}
	for _, tt := range tests {
		r, err := xref.ParseCompact(tt.text)
		var bad *xref.BadReferenceError
		if !errors.As(err, &bad) || bad.Reason != tt.reason {
			t.Errorf("ParseCompact(%q) = %+v, %v; want reason %q", tt.text, r, err, tt.reason)
		}
	}
}
