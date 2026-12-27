package main

import (
	"fmt"
	"math"
	"strings"
)

const version = "0.1.0"

const usageLine = "Usage: xref [OPTIONS] [REFERENCE]..."

const helpText = `Look up Treasury of Scripture Knowledge cross references for a Bible verse. Prints references only.

` + usageLine + `

Arguments:
  [REFERENCE]...  The verse, such as "John 3:16" or "1 Jn 4:8"

Options:
      --json         Print JSON instead of text
  -n, --limit <N>    Print at most N references, in TSK order
      --flat         Print one reference per line, without entry numbers
      --osis         Print OSIS references, such as Rom.5.8
      --data <PATH>  Read TSK data from PATH (.tsv or .tsv.gz)
  -h, --help         Print help
  -V, --version      Print version

Examples:
  xref "John 3:16"
  xref --json "Gen 1:1"
  xref --limit 10 "Ps 23:1"

Data file: --data PATH, else the XREF_DATA environment variable, else data/tsk.tsv.gz
in the current directory, beside the program, or one directory above it.

Exit status: 0 found, 1 none for that verse, 2 bad input, 3 data missing or damaged.
`

// options is a parsed command line.
type options struct {
	reference []string
	json      bool
	flat      bool
	osis      bool
	limit     *uint64
	limitText *string // --limit as given, read into limit once the whole line is scanned
	data      *string
	help      bool
	version   bool
}

// usageError is a command line that cannot be parsed.
type usageError struct {
	message string
	tip     string
}

// String formats the error the way it is printed on standard error.
func (e *usageError) String() string {
	var b strings.Builder
	b.WriteString("error: " + e.message + "\n\n")
	if e.tip != "" {
		b.WriteString("  tip: " + e.tip + "\n\n")
	}
	b.WriteString(usageLine + "\n\nFor more information, try '--help'.\n")
	return b.String()
}

// valueNames holds the options that take a value, with the value's name in help.
var valueNames = map[string]string{"limit": "N", "data": "PATH"}

// suggestible lists the long options an unknown option may be corrected to, in help order.
var suggestible = []string{"json", "limit", "flat", "osis", "data"}

// parseArgs reads the command line (without the program name) from left to right. It stops
// after the argument that asks for --help or --version, whichever comes first, and checks the
// --limit value only once every argument has been read.
func parseArgs(args []string) (options, *usageError) {
	var o options
	// next returns the argument after i, as the value of the option at i.
	next := func(i *int) (string, bool) {
		if *i+1 < len(args) {
			*i++
			return args[*i], true
		}
		return "", false
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			o.reference = append(o.reference, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(arg, "--"):
			name, attached, hasValue := strings.Cut(arg[2:], "=")
			if name == "" {
				name, attached, hasValue = arg[2:], "", false
			}
			switch name {
			case "json", "flat", "osis", "help", "version":
				if hasValue {
					return o, &usageError{message: fmt.Sprintf("unexpected value '%s' for '--%s' found; no more were expected", attached, name)}
				}
				o.json = o.json || name == "json"
				o.flat = o.flat || name == "flat"
				o.osis = o.osis || name == "osis"
				o.help = name == "help"
				o.version = name == "version"
			case "limit", "data":
				if !hasValue {
					attached, hasValue = next(&i)
				}
				if err := o.set(name, attached, hasValue); err != nil {
					return o, err
				}
			default:
				return o, unexpected("--"+name, suggest(name))
			}
		case strings.HasPrefix(arg, "-") && arg != "-":
			if err := o.cluster(arg[1:], func() (string, bool) { return next(&i) }); err != nil {
				return o, err
			}
		default:
			o.reference = append(o.reference, arg)
		}
		if o.help || o.version {
			return o, nil
		}
	}
	if o.limitText != nil {
		n, problem := parseCount(*o.limitText)
		if problem != "" {
			return o, &usageError{message: fmt.Sprintf("invalid value '%s' for '--limit <N>': %s", *o.limitText, problem)}
		}
		o.limit = &n
	}
	return o, nil
}

// cluster reads the short options after one dash, such as "n5" or "hV". The whole cluster is
// checked even after -h or -V, but once one of them is seen -n takes no value.
func (o *options) cluster(shorts string, next func() (string, bool)) *usageError {
	for j, c := range shorts {
		switch c {
		case 'h':
			o.help = o.help || !o.version
		case 'V':
			o.version = o.version || !o.help
		case 'n':
			if o.help || o.version {
				return nil
			}
			value, ok := shorts[j+1:], j+1 < len(shorts)
			if !ok {
				value, ok = next()
			}
			return o.set("limit", value, ok)
		default:
			return unexpected("-"+string(c), "")
		}
	}
	return nil
}

// set sets the --limit or --data option to value; ok is false when no value was given.
func (o *options) set(name, value string, ok bool) *usageError {
	shown := fmt.Sprintf("--%s <%s>", name, valueNames[name])
	if !ok {
		return &usageError{message: fmt.Sprintf("a value is required for '%s' but none was supplied", shown)}
	}
	target := &o.data
	if name == "limit" {
		target = &o.limitText
	}
	if *target != nil {
		return &usageError{message: fmt.Sprintf("the argument '%s' cannot be used multiple times", shown)}
	}
	*target = &value
	return nil
}

// parseCount reads an unsigned decimal number with an optional leading '+'. It returns the
// problem when there is one.
func parseCount(s string) (uint64, string) {
	digits := strings.TrimPrefix(s, "+")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, "expected a number"
	}
	var n uint64
	for _, c := range []byte(digits) {
		d := uint64(c - '0')
		if n > (math.MaxUint64-d)/10 {
			return 0, fmt.Sprintf("expected a number at most %d", uint64(math.MaxUint64))
		}
		n = n*10 + d
	}
	return n, ""
}

// unexpected is the error for an option xref does not have, with the closest option, if any.
func unexpected(arg, similar string) *usageError {
	tip := fmt.Sprintf("to pass '%s' as a value, use '-- %s'", arg, arg)
	if similar != "" {
		tip = fmt.Sprintf("a similar argument exists: '--%s'", similar)
	}
	return &usageError{message: fmt.Sprintf("unexpected argument '%s' found", arg), tip: tip}
}

// suggest returns the long option spelled most like name (an unknown option after "--"), or ""
// when none is close. Extra leading dashes are ignored, so "---json" suggests "json". The
// budget is 0 edits for names up to 2 bytes, 2 up to 6, and 3 beyond; ties keep help order.
func suggest(name string) string {
	bare := strings.TrimLeft(name, "-")
	exact := bare != name
	budget := 3
	switch {
	case len(bare) <= 2:
		budget = 0
	case len(bare) <= 6:
		budget = 2
	}
	if bare == "" || len(bare) > 64 || (budget == 0 && !exact) {
		return ""
	}
	best, bestDistance := "", budget+1
	for _, option := range suggestible {
		if option == bare && !exact {
			continue
		}
		if d := osaDistance(bare, option); d < bestDistance {
			best, bestDistance = option, d
		}
	}
	return best
}

// osaDistance is the optimal-string-alignment distance between a and b, in bytes: the fewest
// insertions, deletions, substitutions and swaps of neighbouring bytes that turn a into b.
func osaDistance(a, b string) int {
	d := make([][]int, len(a)+1)
	for i := range d {
		d[i] = make([]int, len(b)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(a)][len(b)]
}
