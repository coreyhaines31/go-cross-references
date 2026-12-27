package xref_test

import (
	"errors"
	"reflect"
	"testing"

	xref "github.com/coreyhaines31/go-cross-references"
)

func TestFindBook(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		// Full names and common abbreviations.
		{"Genesis", 1}, {"gen", 1}, {"Gn", 1}, {"Ps.", 19}, {"Psalm", 19}, {"Song of Songs", 22},
		{"song of solomon", 22}, {"Phil", 50}, {"Phlm", 57}, {"Judg", 7}, {"Jude", 65},
		{"Rev", 66}, {"Revelation", 66},
		// Numbered books in each spelling.
		{"1 John", 62}, {"1John", 62}, {"I John", 62}, {"First John", 62}, {"1 Jn", 62},
		{"III John", 64}, {"2 Kgs", 12}, {"2nd Kings", 12}, {"1Thess", 52},
		// A unique start of a full name.
		{"Deuter", 5}, {"Lamen", 25},
	}
	for _, tt := range tests {
		got, err := xref.FindBook(tt.name)
		if err != nil || got != tt.want {
			t.Errorf("FindBook(%q) = %d, %v; want %d", tt.name, got, err, tt.want)
		}
	}
}

func TestFindBookNamesCandidatesWhenAmbiguous(t *testing.T) {
	_, err := xref.FindBook("Jud")
	var unknown *xref.UnknownBookError
	if !errors.As(err, &unknown) {
		t.Fatalf("FindBook(Jud) error = %v, want *UnknownBookError", err)
	}
	want := &xref.UnknownBookError{Name: "Jud", Candidates: []string{"Judges", "Jude"}}
	if !reflect.DeepEqual(unknown, want) {
		t.Errorf("FindBook(Jud) error = %#v, want %#v", unknown, want)
	}
}

func TestFindBookRefusesUnknownAndEmptyNames(t *testing.T) {
	_, err := xref.FindBook("Hezekiah")
	var unknown *xref.UnknownBookError
	if !errors.As(err, &unknown) || unknown.Name != "Hezekiah" || len(unknown.Candidates) != 0 {
		t.Errorf("FindBook(Hezekiah) error = %#v, want unknown with no candidates", err)
	}
	for _, name := range []string{"  ", "Jo", "", " John"} {
		if b, err := xref.FindBook(name); err == nil {
			t.Errorf("FindBook(%q) = %d, want an error", name, b)
		}
	}
}

func TestBookTablesAgree(t *testing.T) {
	if got := xref.BookName(62); got != "1 John" {
		t.Errorf("BookName(62) = %q", got)
	}
	if got := xref.BookOSIS(62); got != "1John" {
		t.Errorf("BookOSIS(62) = %q", got)
	}
	if got := xref.ChapterCount(19); got != 150 {
		t.Errorf("ChapterCount(19) = %d", got)
	}
	if got := xref.ChapterCount(31); got != 1 {
		t.Errorf("ChapterCount(31) = %d", got)
	}
	if !xref.IsBook(66) || xref.IsBook(0) || xref.IsBook(67) {
		t.Error("IsBook is wrong at the edges")
	}
	for b := 1; b <= xref.BookCount; b++ {
		for _, name := range []string{xref.BookName(b), xref.BookOSIS(b)} {
			if got, err := xref.FindBook(name); err != nil || got != b {
				t.Errorf("FindBook(%q) = %d, %v; want %d", name, got, err, b)
			}
		}
	}
}

func TestNormalizeBook(t *testing.T) {
	for in, want := range map[string]string{
		"I John": "1john", "1 john": "1john", "Second Peter": "2peter", "Ps.": "ps",
		"Song of Songs": "songofsongs", "III": "iii", " 3rd  JOHN ": "3john",
	} {
		if got := xref.NormalizeBook(in); got != want {
			t.Errorf("NormalizeBook(%q) = %q, want %q", in, got, want)
		}
	}
}
