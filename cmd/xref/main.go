// Command xref prints the Treasury of Scripture Knowledge cross references for one Bible verse.
// It prints references only, never Bible text, and makes no network calls.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	xref "github.com/coreyhaines31/go-cross-references"
)

// Exit statuses.
const (
	exitOK    = 0 // found cross references
	exitNone  = 1 // the reference is valid, but TSK lists nothing for it
	exitUsage = 2 // bad input: an unknown book, a malformed reference, or a bad option
	exitData  = 3 // the data file is missing or damaged
)

// dataFile is the file name of the bundled data, looked for under data/.
const dataFile = "tsk.tsv.gz"

const source = "Treasury of Scripture Knowledge"

func main() {
	args := make([]string, len(os.Args)-1)
	for i, a := range os.Args[1:] {
		args[i] = lossyUTF8(a)
	}
	os.Exit(run(args, os.Stdout, os.Stderr, os.Getenv))
}

// lossyUTF8 replaces each maximal invalid UTF-8 subpart of s with U+FFFD, as the Unicode
// standard recommends, so "\xe2\x82" becomes one U+FFFD and "\xff\xff" becomes two.
func lossyUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if r, size := utf8.DecodeRuneInString(s[i:]); r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		// The continuation bytes a valid sequence starting with this lead byte allows.
		lo, hi, need := byte(0x80), byte(0xBF), 0
		switch c := s[i]; {
		case 0xC2 <= c && c <= 0xDF:
			need = 1
		case c == 0xE0:
			lo, need = 0xA0, 2
		case c == 0xED:
			hi, need = 0x9F, 2
		case 0xE1 <= c && c <= 0xEF:
			need = 2
		case c == 0xF0:
			lo, need = 0x90, 3
		case c == 0xF4:
			hi, need = 0x8F, 3
		case 0xF1 <= c && c <= 0xF3:
			need = 3
		}
		i++
		for ; need > 0 && i < len(s) && lo <= s[i] && s[i] <= hi; need-- {
			i++
			lo, hi = 0x80, 0xBF
		}
		b.WriteRune(utf8.RuneError)
	}
	return b.String()
}

// run runs xref with the command-line arguments args and returns the exit status. getenv
// reads the environment.
func run(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	o, usage := parseArgs(args)
	switch {
	case usage != nil:
		fmt.Fprint(stderr, usage)
		return exitUsage
	case o.help:
		fmt.Fprint(stdout, helpText)
		return exitOK
	case o.version:
		fmt.Fprintln(stdout, version)
		return exitOK
	}
	refuse := func(code, message string, status int) int {
		fmt.Fprintf(stderr, "xref: %s\n", message)
		if o.json {
			writeJSON(stdout, jsonError{Error: jsonFailure{Code: code, Message: message}})
		}
		return status
	}

	// Trimmed like xref.ParseVerse trims: ASCII whitespace other than vertical tab.
	query := strings.Trim(strings.Join(o.reference, " "), " \t\n\f\r")
	if query == "" {
		return refuse("bad_reference", `give a verse reference, such as "John 3:16"`, exitUsage)
	}
	limit := xref.NoLimit
	if o.limit != nil {
		if *o.limit == 0 {
			return refuse("bad_limit", "--limit must be at least 1", exitUsage)
		}
		limit = int(min(*o.limit, math.MaxInt))
	}
	v, err := xref.ParseVerse(query)
	if err != nil {
		return refuse("bad_reference", err.Error(), exitUsage)
	}
	path, ok := dataPath(o.data, getenv)
	if !ok {
		return refuse("no_data", "cannot find data/"+dataFile+"; pass --data PATH or set XREF_DATA", exitData)
	}
	idx, err := xref.Load(path)
	var entries []xref.Entry
	if err == nil {
		entries, err = idx.Lookup(v, limit)
	}
	var bad *xref.BadDataError
	switch {
	case errors.As(err, &bad):
		return refuse("bad_data", fmt.Sprintf("%s:%d: %s", path, bad.Line, bad.Reason), exitData)
	case err != nil:
		return refuse("no_data", "cannot read "+path, exitData)
	}

	status := exitOK
	if len(entries) == 0 {
		status = exitNone
		fmt.Fprintf(stderr, "xref: TSK lists no cross references for %s\n", v)
	}
	// A closed output pipe is not worth a different status, so write errors are ignored.
	switch {
	case o.json:
		writeJSON(stdout, jsonResult(query, v, entries))
	case len(entries) == 0:
	case o.flat:
		io.WriteString(stdout, flatText(entries, o.osis))
	default:
		io.WriteString(stdout, groupedText(v, entries, o.osis))
	}
	return status
}

// dataPath returns where to read the data: explicit when given, else $XREF_DATA, else the
// first data/tsk.tsv.gz that exists in the current directory, beside the program, or one
// directory above it. It reports false when there is none.
func dataPath(explicit *string, getenv func(string) string) (string, bool) {
	if explicit != nil {
		return *explicit, true
	}
	if p := getenv("XREF_DATA"); p != "" {
		return p, true
	}
	candidates := []string{filepath.Join("data", dataFile)}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "data", dataFile),
			filepath.Join(filepath.Dir(dir), "data", dataFile))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, true
		}
	}
	return "", false
}

// groupedText is the default text output: a heading, then one line per TSK entry.
func groupedText(v xref.Verse, entries []xref.Entry, osis bool) string {
	var b strings.Builder
	n := xref.ReferenceCount(entries)
	noun := "cross references"
	if n == 1 {
		noun = "cross reference"
	}
	fmt.Fprintf(&b, "%s: %d %s (%s)\n", v, n, noun, source)
	for _, e := range entries {
		names := make([]string, len(e.References))
		for i, r := range e.References {
			names[i] = show(r, osis)
		}
		fmt.Fprintf(&b, "  %d: %s\n", e.Number, strings.Join(names, "; "))
	}
	return b.String()
}

// flatText prints one reference per line.
func flatText(entries []xref.Entry, osis bool) string {
	var b strings.Builder
	for _, r := range xref.Flatten(entries) {
		b.WriteString(show(r, osis) + "\n")
	}
	return b.String()
}

func show(r xref.Reference, osis bool) string {
	if osis {
		return r.OSIS()
	}
	return r.String()
}

type jsonReference struct {
	Display    string `json:"display"`
	OSIS       string `json:"osis"`
	Book       int    `json:"book"`
	Chapter    int    `json:"chapter"`
	Verse      int    `json:"verse"`
	EndChapter int    `json:"end_chapter"`
	EndVerse   int    `json:"end_verse"`
}

type jsonEntry struct {
	Entry      int             `json:"entry"`
	References []jsonReference `json:"references"`
}

type jsonVerse struct {
	Display string `json:"display"`
	OSIS    string `json:"osis"`
	Book    int    `json:"book"`
	Chapter int    `json:"chapter"`
	Verse   int    `json:"verse"`
}

type jsonOutput struct {
	Query   string      `json:"query"`
	Verse   jsonVerse   `json:"verse"`
	Source  string      `json:"source"`
	Count   int         `json:"count"`
	Entries []jsonEntry `json:"entries"`
}

type jsonFailure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type jsonError struct {
	Error jsonFailure `json:"error"`
}

func jsonResult(query string, v xref.Verse, entries []xref.Entry) jsonOutput {
	out := jsonOutput{
		Query:   query,
		Verse:   jsonVerse{Display: v.String(), OSIS: v.OSIS(), Book: v.Book, Chapter: v.Chapter, Verse: v.Verse},
		Source:  source,
		Count:   xref.ReferenceCount(entries),
		Entries: []jsonEntry{},
	}
	for _, e := range entries {
		refs := make([]jsonReference, len(e.References))
		for i, r := range e.References {
			refs[i] = jsonReference{
				Display: r.String(), OSIS: r.OSIS(), Book: r.Book, Chapter: r.Chapter,
				Verse: r.Verse, EndChapter: r.EndChapter, EndVerse: r.EndVerse,
			}
		}
		out.Entries = append(out.Entries, jsonEntry{Entry: e.Number, References: refs})
	}
	return out
}

// writeJSON prints v as one line of JSON, without HTML escaping.
func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}
