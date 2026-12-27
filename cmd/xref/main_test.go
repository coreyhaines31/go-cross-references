package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const testData = "../../data/tsk.tsv.gz"

// runXref runs the command with the bundled data in XREF_DATA and returns its exit status and
// output.
func runXref(t *testing.T, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	env := func(key string) string {
		if key == "XREF_DATA" {
			return testData
		}
		return ""
	}
	status = run(args, &out, &errOut, env)
	return status, out.String(), errOut.String()
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"--json", "-n", "5", "1", "John", "4:8"})
	if err != nil || !o.json || *o.limit != 5 || strings.Join(o.reference, " ") != "1 John 4:8" || o.data != nil {
		t.Errorf("parseArgs = %+v, %v", o, err)
	}
	o, err = parseArgs([]string{"--data", "x.tsv", "--flat", "--osis", "Gen 1:1"})
	if err != nil || *o.data != "x.tsv" || !o.flat || !o.osis {
		t.Errorf("parseArgs = %+v, %v", o, err)
	}
	// Options may follow the reference, and values may be attached.
	o, err = parseArgs([]string{"John", "3:16", "--limit=2", "-n", "x", "--"})
	if err == nil {
		t.Errorf("a second --limit was accepted: %+v", o)
	}
	o, err = parseArgs([]string{"John 3:16", "-n2", "--json", "--", "--flat"})
	if err != nil || *o.limit != 2 || !o.json || o.flat || !reflect.DeepEqual(o.reference, []string{"John 3:16", "--flat"}) {
		t.Errorf("parseArgs = %+v, %v", o, err)
	}
}

func TestBadOptionsAreUsageErrors(t *testing.T) {
	tests := []struct {
		args    []string
		message string
		tip     string
	}{
		{[]string{"--limit", "ten", "John 3:16"}, "invalid value 'ten' for '--limit <N>': expected a number", ""},
		{[]string{"--limit", "18446744073709551616"}, "invalid value '18446744073709551616' for '--limit <N>': expected a number at most 18446744073709551615", ""},
		{[]string{"--nope"}, "unexpected argument '--nope' found", "to pass '--nope' as a value, use '-- --nope'"},
		{[]string{"--nope=1"}, "unexpected argument '--nope' found", "to pass '--nope' as a value, use '-- --nope'"},
		{[]string{"-x"}, "unexpected argument '-x' found", "to pass '-x' as a value, use '-- -x'"},
		{[]string{"--limit"}, "a value is required for '--limit <N>' but none was supplied", ""},
		{[]string{"-n", "1", "-n"}, "a value is required for '--limit <N>' but none was supplied", ""},
		{[]string{"-n", "1", "-n", "x"}, "the argument '--limit <N>' cannot be used multiple times", ""},
		{[]string{"--data", "a", "--data=b"}, "the argument '--data <PATH>' cannot be used multiple times", ""},
		{[]string{"--json=true"}, "unexpected value 'true' for '--json' found; no more were expected", ""},
		{[]string{"-n=5"}, "invalid value '=5' for '--limit <N>': expected a number", ""},
		// A bad --limit is reported only after the whole line is read.
		{[]string{"-n", "x", "-q"}, "unexpected argument '-q' found", "to pass '-q' as a value, use '-- -q'"},
		// Typos get the closest option; --help and --version are never suggested.
		{[]string{"--jsno"}, "unexpected argument '--jsno' found", "a similar argument exists: '--json'"},
		{[]string{"--lim"}, "unexpected argument '--lim' found", "a similar argument exists: '--limit'"},
		{[]string{"--osisxyz"}, "unexpected argument '--osisxyz' found", "a similar argument exists: '--osis'"},
		{[]string{"---flat"}, "unexpected argument '---flat' found", "a similar argument exists: '--flat'"},
		{[]string{"--da"}, "unexpected argument '--da' found", "to pass '--da' as a value, use '-- --da'"},
		{[]string{"--jzzz"}, "unexpected argument '--jzzz' found", "to pass '--jzzz' as a value, use '-- --jzzz'"},
		{[]string{"--helpme"}, "unexpected argument '--helpme' found", "to pass '--helpme' as a value, use '-- --helpme'"},
	}
	for _, tt := range tests {
		_, err := parseArgs(tt.args)
		if err == nil || err.message != tt.message || err.tip != tt.tip {
			t.Errorf("parseArgs(%q) error = %+v, want %q with tip %q", tt.args, err, tt.message, tt.tip)
		}
		status, stdout, stderr := runXref(t, tt.args...)
		if status != exitUsage || stdout != "" || !strings.HasPrefix(stderr, "error: "+tt.message+"\n") {
			t.Errorf("xref %q = %d, %q, %q", tt.args, status, stdout, stderr)
		}
	}
}

func TestHelpAndVersionWinOverLaterArguments(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"John 3:16", "--help", "--nope"}, {"-hV"}, {"-n", "x", "-h"}} {
		status, stdout, _ := runXref(t, args...)
		if status != exitOK || stdout != helpText {
			t.Errorf("xref %q = %d, %q; want help", args, status, stdout)
		}
	}
	for _, args := range [][]string{{"--version"}, {"-V"}, {"-V", "--nope"}, {"-Vh"}, {"-Vn"}} {
		status, stdout, _ := runXref(t, args...)
		if status != exitOK || stdout != "0.1.0\n" {
			t.Errorf("xref %q = %d, %q; want the version", args, status, stdout)
		}
	}
	if status, _, _ := runXref(t, "-Vx"); status != exitUsage {
		t.Errorf("xref -Vx = %d; a short cluster is checked in full", status)
	}
	if !strings.Contains(helpText, "Usage: xref [OPTIONS] [REFERENCE]...") {
		t.Error("help lacks the usage line")
	}
}

func TestRunPrintsGroupedReferences(t *testing.T) {
	status, stdout, stderr := runXref(t, "John 3:16")
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if status != exitOK || stderr != "" || len(lines) != 4 {
		t.Fatalf("xref John 3:16 = %d, %q, %q", status, stdout, stderr)
	}
	if lines[0] != "John 3:16: 17 cross references (Treasury of Scripture Knowledge)" ||
		lines[3] != "  3: John 3:15; Matthew 9:13; 1 Timothy 1:15; 1 Timothy 1:16" {
		t.Errorf("xref John 3:16 = %q", stdout)
	}
	if _, stdout, _ := runXref(t, "-n", "1", "Gen 1:1"); stdout != "Genesis 1:1: 1 cross reference (Treasury of Scripture Knowledge)\n  2: Proverbs 8:22-24\n" {
		t.Errorf("one reference = %q", stdout)
	}
}

func TestRunPrintsAFlatLimitedList(t *testing.T) {
	if status, stdout, _ := runXref(t, "--limit", "3", "--flat", "Ps 23:1"); status != exitOK || stdout != "Psalms 79:13\nPsalms 80:1\nIsaiah 40:11\n" {
		t.Errorf("flat = %d, %q", status, stdout)
	}
	if status, stdout, _ := runXref(t, "-n", "2", "--flat", "--osis", "Gen 1:1"); status != exitOK || stdout != "Prov.8.22-Prov.8.24\nProv.16.4\n" {
		t.Errorf("flat OSIS = %d, %q", status, stdout)
	}
	if _, stdout, _ := runXref(t, "--osis", "-n", "2", "Gen 1:1"); stdout != "Genesis 1:1: 2 cross references (Treasury of Scripture Knowledge)\n  2: Prov.8.22-Prov.8.24; Prov.16.4\n" {
		t.Errorf("grouped OSIS = %q", stdout)
	}
}

func TestRunPrintsJSON(t *testing.T) {
	status, stdout, _ := runXref(t, "--json", "--limit", "2", "Gen 1:1")
	want := `{"query":"Gen 1:1","verse":{"display":"Genesis 1:1","osis":"Gen.1.1","book":1,"chapter":1,"verse":1},"source":"Treasury of Scripture Knowledge","count":2,"entries":[{"entry":2,"references":[{"display":"Proverbs 8:22-24","osis":"Prov.8.22-Prov.8.24","book":20,"chapter":8,"verse":22,"end_chapter":8,"end_verse":24},{"display":"Proverbs 16:4","osis":"Prov.16.4","book":20,"chapter":16,"verse":4,"end_chapter":16,"end_verse":4}]}]}` + "\n"
	if status != exitOK || stdout != want {
		t.Errorf("xref --json = %d, %s", status, stdout)
	}
	var full struct{ Count int }
	if _, stdout, _ := runXref(t, "--json", "Gen 1:1"); json.Unmarshal([]byte(stdout), &full) != nil || full.Count != 66 {
		t.Errorf("Gen 1:1 count = %d", full.Count)
	}
}

func TestRunRefusesBadInputWithStatus2(t *testing.T) {
	status, stdout, stderr := runXref(t, "Hezekiah 1:1")
	if status != exitUsage || stdout != "" || stderr != "xref: \"Hezekiah 1:1\": unknown book \"Hezekiah\"\n" {
		t.Errorf("unknown book = %d, %q, %q", status, stdout, stderr)
	}
	for _, args := range [][]string{{"   "}, {}, {"John 3"}, {"John 3:16-17"}, {"--limit", "0", "John 3:16"}} {
		if status, _, _ := runXref(t, args...); status != exitUsage {
			t.Errorf("xref %q = %d, want %d", args, status, exitUsage)
		}
	}
	tests := []struct{ args []string }{
		{[]string{"--json", "John 99:1"}},
		{[]string{"--json"}},
		{[]string{"--json", "--limit", "0", "x"}},
	}
	wants := []string{
		`{"error":{"code":"bad_reference","message":"\"John 99:1\": John has 21 chapters, not 99"}}` + "\n",
		`{"error":{"code":"bad_reference","message":"give a verse reference, such as \"John 3:16\""}}` + "\n",
		`{"error":{"code":"bad_limit","message":"--limit must be at least 1"}}` + "\n",
	}
	for i, tt := range tests {
		if status, stdout, _ := runXref(t, tt.args...); status != exitUsage || stdout != wants[i] {
			t.Errorf("xref %q = %d, %s", tt.args, status, stdout)
		}
	}
}

func TestRunExits1WhenTSKListsNothing(t *testing.T) {
	status, stdout, stderr := runXref(t, "Ps 23:7")
	if status != exitNone || stdout != "" || stderr != "xref: TSK lists no cross references for Psalms 23:7\n" {
		t.Errorf("xref Ps 23:7 = %d, %q, %q", status, stdout, stderr)
	}
	status, stdout, _ = runXref(t, "--json", "Ps 23:7")
	want := `{"query":"Ps 23:7","verse":{"display":"Psalms 23:7","osis":"Ps.23.7","book":19,"chapter":23,"verse":7},"source":"Treasury of Scripture Knowledge","count":0,"entries":[]}` + "\n"
	if status != exitNone || stdout != want {
		t.Errorf("xref --json Ps 23:7 = %d, %s", status, stdout)
	}
}

func TestRunExits3WhenTheDataIsMissingOrDamaged(t *testing.T) {
	status, _, stderr := runXref(t, "--data", "no/such/file.tsv.gz", "John 3:16")
	if status != exitData || stderr != "xref: cannot read no/such/file.tsv.gz\n" {
		t.Errorf("missing file = %d, %q", status, stderr)
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.tsv")
	os.WriteFile(bad, []byte("1\t1\t1\t1\t2.1.1;70.1.1\n"), 0o644)
	status, stdout, stderr := runXref(t, "--json", "--data", bad, "Gen 1:1")
	message := bad + `:1: \"70.1.1\": no book 70`
	if status != exitData || stdout != `{"error":{"code":"bad_data","message":"`+message+`"}}`+"\n" {
		t.Errorf("bad data = %d, %q, %q", status, stdout, stderr)
	}
	// Bad lines elsewhere do not stop a lookup of a verse whose lines are good.
	if status, _, _ := runXref(t, "--data", bad, "Gen 1:2"); status != exitNone {
		t.Errorf("good verse in bad data = %d, want %d", status, exitNone)
	}
	empty := filepath.Join(dir, "empty.tsv")
	os.WriteFile(empty, nil, 0o644)
	if status, _, stderr := runXref(t, "--data", empty, "Gen 1:1"); status != exitData || stderr != "xref: "+empty+":0: no entries\n" {
		t.Errorf("empty data = %d, %q", status, stderr)
	}
}

func TestDataPath(t *testing.T) {
	noEnv := func(string) string { return "" }
	explicit := "given.tsv"
	if p, ok := dataPath(&explicit, func(string) string { return "env.tsv" }); !ok || p != explicit {
		t.Errorf("--data: %q, %v", p, ok)
	}
	if p, ok := dataPath(nil, func(string) string { return "env.tsv" }); !ok || p != "env.tsv" {
		t.Errorf("XREF_DATA: %q, %v", p, ok)
	}
	// From an empty directory, the test binary has no data beside it either.
	t.Chdir(t.TempDir())
	if p, ok := dataPath(nil, noEnv); ok {
		t.Errorf("found %q in an empty directory", p)
	}
	var stdout, stderr bytes.Buffer
	status := run([]string{"--json", "John 3:16"}, &stdout, &stderr, noEnv)
	if status != exitData || stderr.String() != "xref: cannot find data/tsk.tsv.gz; pass --data PATH or set XREF_DATA\n" {
		t.Errorf("no data = %d, %q", status, stderr)
	}
	os.Mkdir("data", 0o755)
	os.WriteFile(filepath.Join("data", "tsk.tsv.gz"), []byte("x"), 0o644)
	if p, ok := dataPath(nil, noEnv); !ok || p != filepath.Join("data", "tsk.tsv.gz") {
		t.Errorf("current directory: %q, %v", p, ok)
	}
}

func TestLossyUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"John 3:16":            "John 3:16",
		"a\xff\xffb":           "a��b",
		"a\xe2\x82b":           "a�b",
		"a\xe2\x82\xffb":       "a��b",
		"a\xed\xa0\x80b":       "a���b",
		"a\xf0\x9f\x98b":       "a�b",
		"\xef\xbf\xbd\xc0\xaf": "���",
	} {
		if got := lossyUTF8(in); got != want {
			t.Errorf("lossyUTF8(%q) = %q, want %q", in, got, want)
		}
	}
}
