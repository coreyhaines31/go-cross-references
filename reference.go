package xref

import (
	"fmt"
	"strconv"
	"strings"
)

// Verse is one verse: book 1 to 66, chapter and verse from 1.
type Verse struct {
	Book    int
	Chapter int
	Verse   int
}

// Reference is a reference to one verse or a range of verses in one book. A single verse has
// EndChapter == Chapter and EndVerse == Verse.
type Reference struct {
	Book       int
	Chapter    int
	Verse      int
	EndChapter int
	EndVerse   int
}

// BadReferenceError reports text that is not a verse reference, with the reason.
type BadReferenceError struct {
	// Input is the text as given.
	Input string
	// Reason says why it was refused, as a sentence fragment such as "no verse number".
	Reason string
}

func (e *BadReferenceError) Error() string {
	return "\"" + e.Input + "\": " + e.Reason
}

// ParseVerse parses one verse as a person writes it: "John 3:16", "Gen 1:1", "1 Jn 4.8",
// "Ps. 23:1", "I Kings 8:27", or OSIS "John.3.16". In a book with one chapter, a bare number is
// the verse: "Jude 3" is Jude 1:3. Ranges ("John 3:16-17") and whole chapters ("John 3") are
// refused with a *BadReferenceError.
func ParseVerse(text string) (Verse, error) {
	input := trim(text)
	bad := func(reason string) (Verse, error) {
		return Verse{}, &BadReferenceError{Input: input, Reason: reason}
	}
	// The book is everything before the trailing run of digits, ':', '.' and spaces.
	cut := len(input)
	for cut > 0 && isNumberChar(input[cut-1]) {
		cut--
	}
	start := cut
	for start < len(input) && (input[start] == ' ' || input[start] == '.') {
		start++
	}
	bookPart := trim(input[:cut])
	numbers := trim(input[start:])
	if bookPart == "" {
		return bad("no book name")
	}
	if numbers == "" {
		return bad("no chapter and verse")
	}
	if strings.ContainsAny(input, "-,;") {
		return bad("give one verse, not a range or list")
	}
	book, err := FindBook(bookPart)
	if err != nil {
		return bad(err.Error())
	}
	sep := strings.IndexByte(numbers, ':')
	if sep < 0 {
		sep = strings.IndexByte(numbers, '.')
	}
	hasVerse := sep >= 0
	if !hasVerse {
		sep = len(numbers)
	}
	first, err := parseNumber(trim(numbers[:sep]), input)
	if err != nil {
		return Verse{}, err
	}
	chapter, verse := 1, first
	if hasVerse {
		chapter = first
		if verse, err = parseNumber(trim(numbers[sep+1:]), input); err != nil {
			return Verse{}, err
		}
	} else if ChapterCount(book) > 1 {
		return bad("no verse number (write chapter:verse)")
	}
	if last := ChapterCount(book); chapter < 1 || chapter > last {
		noun := "chapters"
		if last == 1 {
			noun = "chapter"
		}
		return bad(fmt.Sprintf("%s has %d %s, not %d", BookName(book), last, noun, chapter))
	}
	if verse < 1 {
		return bad("verse numbers start at 1")
	}
	return Verse{Book: book, Chapter: chapter, Verse: verse}, nil
}

// String returns the verse as "John 3:16".
func (v Verse) String() string {
	return fmt.Sprintf("%s %d:%d", BookName(v.Book), v.Chapter, v.Verse)
}

// OSIS returns the verse as an OSIS reference, "John.3.16".
func (v Verse) OSIS() string {
	return fmt.Sprintf("%s.%d.%d", BookOSIS(v.Book), v.Chapter, v.Verse)
}

// IsRange reports whether the reference covers more than one verse.
func (r Reference) IsRange() bool {
	return r.EndChapter != r.Chapter || r.EndVerse != r.Verse
}

// String returns the reference as "Romans 5:8", "Proverbs 8:22-24" or "Leviticus 12:1-13:59".
func (r Reference) String() string {
	s := fmt.Sprintf("%s %d:%d", BookName(r.Book), r.Chapter, r.Verse)
	switch {
	case r.EndChapter != r.Chapter:
		s += fmt.Sprintf("-%d:%d", r.EndChapter, r.EndVerse)
	case r.EndVerse != r.Verse:
		s += fmt.Sprintf("-%d", r.EndVerse)
	}
	return s
}

// OSIS returns the reference in OSIS form: "Rom.5.8" or "Prov.8.22-Prov.8.24".
func (r Reference) OSIS() string {
	osis := BookOSIS(r.Book)
	s := fmt.Sprintf("%s.%d.%d", osis, r.Chapter, r.Verse)
	if r.IsRange() {
		s += fmt.Sprintf("-%s.%d.%d", osis, r.EndChapter, r.EndVerse)
	}
	return s
}

// ParseCompact parses the compact form the data file uses: "43.3.16", "20.8.22-24" or
// "3.12.1-13.59". It returns a *BadReferenceError for anything else, including references to
// chapters a book does not have and ranges that end before they start.
func ParseCompact(text string) (Reference, error) {
	bad := func(reason string) (Reference, error) {
		return Reference{}, &BadReferenceError{Input: text, Reason: reason}
	}
	headText, tailText, isRange := strings.Cut(text, "-")
	head := strings.Split(headText, ".")
	if len(head) != 3 {
		return bad("expected book.chapter.verse")
	}
	book, err := parseNumber(head[0], text)
	if err != nil {
		return Reference{}, err
	}
	if !IsBook(book) {
		return bad(fmt.Sprintf("no book %d", book))
	}
	chapter, err := parseNumber(head[1], text)
	if err != nil {
		return Reference{}, err
	}
	verse, err := parseNumber(head[2], text)
	if err != nil {
		return Reference{}, err
	}
	endChapter, endVerse := chapter, verse
	if isRange {
		tail := strings.Split(tailText, ".")
		switch len(tail) {
		case 1:
			endVerse, err = parseNumber(tail[0], text)
		case 2:
			if endChapter, err = parseNumber(tail[0], text); err == nil {
				endVerse, err = parseNumber(tail[1], text)
			}
		default:
			return bad("bad range end")
		}
		if err != nil {
			return Reference{}, err
		}
	}
	last := ChapterCount(book)
	if chapter < 1 || verse < 1 || endVerse < 1 || chapter > last || endChapter > last {
		return bad("no such chapter or verse")
	}
	if endChapter < chapter || (endChapter == chapter && endVerse < verse) {
		return bad("range ends before it starts")
	}
	return Reference{Book: book, Chapter: chapter, Verse: verse, EndChapter: endChapter, EndVerse: endVerse}, nil
}

func isNumberChar(c byte) bool {
	return ('0' <= c && c <= '9') || c == ':' || c == '.' || c == ' '
}

// parseNumber reads 1 to 4 decimal digits; input is the whole text, for the error.
func parseNumber(digits, input string) (int, error) {
	if digits == "" || len(digits) > 4 || strings.Trim(digits, "0123456789") != "" {
		return 0, &BadReferenceError{Input: input, Reason: "bad number \"" + digits + "\""}
	}
	n, _ := strconv.Atoi(digits)
	return n, nil
}
