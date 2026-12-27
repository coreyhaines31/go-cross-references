package xref

import "strings"

// BookCount is how many books there are: the 66 books of the Protestant canon, numbered
// 1 (Genesis) to 66 (Revelation).
const BookCount = 66

var bookNames = [BookCount]string{
	"Genesis", "Exodus", "Leviticus", "Numbers", "Deuteronomy", "Joshua", "Judges", "Ruth",
	"1 Samuel", "2 Samuel", "1 Kings", "2 Kings", "1 Chronicles", "2 Chronicles", "Ezra",
	"Nehemiah", "Esther", "Job", "Psalms", "Proverbs", "Ecclesiastes", "Song of Solomon",
	"Isaiah", "Jeremiah", "Lamentations", "Ezekiel", "Daniel", "Hosea", "Joel", "Amos",
	"Obadiah", "Jonah", "Micah", "Nahum", "Habakkuk", "Zephaniah", "Haggai", "Zechariah",
	"Malachi", "Matthew", "Mark", "Luke", "John", "Acts", "Romans", "1 Corinthians",
	"2 Corinthians", "Galatians", "Ephesians", "Philippians", "Colossians", "1 Thessalonians",
	"2 Thessalonians", "1 Timothy", "2 Timothy", "Titus", "Philemon", "Hebrews", "James",
	"1 Peter", "2 Peter", "1 John", "2 John", "3 John", "Jude", "Revelation",
}

var bookOSIS = [BookCount]string{
	"Gen", "Exod", "Lev", "Num", "Deut", "Josh", "Judg", "Ruth", "1Sam", "2Sam", "1Kgs", "2Kgs",
	"1Chr", "2Chr", "Ezra", "Neh", "Esth", "Job", "Ps", "Prov", "Eccl", "Song", "Isa", "Jer",
	"Lam", "Ezek", "Dan", "Hos", "Joel", "Amos", "Obad", "Jonah", "Mic", "Nah", "Hab", "Zeph",
	"Hag", "Zech", "Mal", "Matt", "Mark", "Luke", "John", "Acts", "Rom", "1Cor", "2Cor", "Gal",
	"Eph", "Phil", "Col", "1Thess", "2Thess", "1Tim", "2Tim", "Titus", "Phlm", "Heb", "Jas",
	"1Pet", "2Pet", "1John", "2John", "3John", "Jude", "Rev",
}

var bookChapters = [BookCount]int{
	50, 40, 27, 36, 34, 24, 21, 4, 31, 24, 22, 25, 29, 36, 10, 13, 10, 42, 150, 31, 12, 8, 66,
	52, 5, 48, 12, 14, 3, 9, 1, 4, 7, 3, 3, 3, 2, 14, 4, 28, 16, 24, 21, 28, 16, 16, 13, 6, 6, 4,
	4, 5, 3, 6, 4, 3, 1, 13, 5, 5, 3, 5, 1, 1, 1, 22,
}

// Extra spellings, normalized the way NormalizeBook does: lowercase, no spaces or dots, a
// leading ordinal as a digit. The full name and the OSIS abbreviation also match.
var bookAliases = [BookCount][]string{
	{"gen", "ge", "gn"}, {"exod", "exo", "ex"}, {"lev", "le", "lv"}, {"num", "nu", "nm", "nb"},
	{"deut", "deu", "de", "dt"}, {"josh", "jos", "jsh"}, {"judg", "jdg", "jg", "jdgs"},
	{"ru", "rth", "rut"}, {"1sam", "1sa", "1sm", "1s"}, {"2sam", "2sa", "2sm", "2s"},
	{"1kgs", "1ki", "1kin", "1kg", "1k"}, {"2kgs", "2ki", "2kin", "2kg", "2k"},
	{"1chr", "1ch", "1chron"}, {"2chr", "2ch", "2chron"}, {"ezr"}, {"neh", "ne"},
	{"esth", "est", "es"}, {"jb"}, {"ps", "psa", "psalm", "pss", "psm", "pslm"},
	{"prov", "pro", "prv", "pr"}, {"eccl", "eccles", "ecc", "ec", "qoh"},
	{"song", "songofsongs", "sos", "so", "sng", "canticles", "cant"}, {"isa", "is"},
	{"jer", "je", "jr"}, {"lam", "la"}, {"ezek", "eze", "ezk"}, {"dan", "da", "dn"},
	{"hos", "ho"}, {"jl", "joe"}, {"am"}, {"obad", "ob"}, {"jon", "jnh"}, {"mic", "mc"},
	{"nah", "na"}, {"hab", "hb"}, {"zeph", "zep", "zp"}, {"hag", "hg"}, {"zech", "zec", "zc"},
	{"mal", "ml"}, {"matt", "mat", "mt"}, {"mk", "mrk", "mr"}, {"lk", "luk", "lu"},
	{"jn", "jhn", "joh"}, {"ac", "act"}, {"rom", "ro", "rm"}, {"1cor", "1co"}, {"2cor", "2co"},
	{"gal", "ga"}, {"eph", "ephes"}, {"phil", "php", "pp"}, {"col"},
	{"1thess", "1thes", "1th"}, {"2thess", "2thes", "2th"}, {"1tim", "1ti", "1tm"},
	{"2tim", "2ti", "2tm"}, {"tit", "ti"}, {"phlm", "philem", "phm"}, {"heb"}, {"jas", "jm"},
	{"1pet", "1pe", "1pt", "1p"}, {"2pet", "2pe", "2pt", "2p"}, {"1jn", "1jhn", "1jo", "1j"},
	{"2jn", "2jhn", "2jo", "2j"}, {"3jn", "3jhn", "3jo", "3j"}, {"jd"},
	{"rev", "re", "rv", "revelations"},
}

// UnknownBookError reports a book name that matches no book, or the start of more than one.
type UnknownBookError struct {
	// Name is the name as given.
	Name string
	// Candidates holds the books whose names start with Name when there are several; it is
	// empty when there are none.
	Candidates []string
}

func (e *UnknownBookError) Error() string {
	if len(e.Candidates) == 0 {
		return "unknown book \"" + e.Name + "\""
	}
	return "\"" + e.Name + "\" could be " + strings.Join(e.Candidates, ", ")
}

// IsBook reports whether book is a book number, 1 to 66.
func IsBook(book int) bool {
	return book >= 1 && book <= BookCount
}

// BookName returns the English name of book, such as "1 John". It panics unless IsBook(book).
func BookName(book int) string {
	return bookNames[book-1]
}

// BookOSIS returns the OSIS abbreviation of book, such as "1John". It panics unless
// IsBook(book).
func BookOSIS(book int) string {
	return bookOSIS[book-1]
}

// ChapterCount returns how many chapters book has in the KJV. It panics unless IsBook(book).
func ChapterCount(book int) int {
	return bookChapters[book-1]
}

// FindBook returns the number of the book a name or abbreviation names: "Genesis", "Gen", "gn",
// "1 John", "I John", "First John", "1Jn", "Song of Songs", "Ps.", or the OSIS abbreviation.
// A unique start of a full name, three letters or longer, also matches ("Deuter"). Otherwise
// it returns an *UnknownBookError.
func FindBook(name string) (int, error) {
	key := NormalizeBook(name)
	if key == "" {
		return 0, &UnknownBookError{Name: name, Candidates: []string{}}
	}
	for i := range bookNames {
		if key == NormalizeBook(bookNames[i]) || key == asciiLower(bookOSIS[i]) {
			return i + 1, nil
		}
		for _, alias := range bookAliases[i] {
			if key == alias {
				return i + 1, nil
			}
		}
	}
	candidates := []string{}
	found := 0
	if len(key) >= 3 {
		for i, n := range bookNames {
			if strings.HasPrefix(NormalizeBook(n), key) {
				candidates = append(candidates, n)
				found = i + 1
			}
		}
	}
	if len(candidates) == 1 {
		return found, nil
	}
	return 0, &UnknownBookError{Name: name, Candidates: candidates}
}

// NormalizeBook lowercases name (ASCII letters only), drops spaces and dots, and writes a
// leading ordinal ("I", "II", "III", "First", "2nd") as a digit: "I John" and "1 john" both
// become "1john".
func NormalizeBook(name string) string {
	var words []string
	for _, part := range strings.Split(strings.ReplaceAll(asciiLower(name), ".", " "), " ") {
		if w := trim(part); w != "" {
			words = append(words, w)
		}
	}
	if len(words) > 1 {
		words[0] = ordinalDigit(words[0])
	}
	return strings.Join(words, "")
}

func ordinalDigit(word string) string {
	switch word {
	case "i", "1st", "first":
		return "1"
	case "ii", "2nd", "second":
		return "2"
	case "iii", "3rd", "third":
		return "3"
	}
	return word
}

// trim drops leading and trailing ASCII spaces, tabs, line feeds, form feeds and carriage
// returns. Other whitespace, such as a no-break space, is kept, so it is not part of a valid
// reference.
func trim(s string) string {
	return strings.Trim(s, " \t\n\f\r")
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}
