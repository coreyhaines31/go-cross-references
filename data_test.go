// Tests against the bundled TSK data, data/tsk.tsv.gz. Expected values were read from the
// source file, ariseshinestudio/TSK tskxref.txt, not from this library's output.

package xref_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"reflect"
	"slices"
	"sync"
	"testing"

	xref "github.com/coreyhaines31/go-cross-references"
)

// bundledSHA256 is the checksum data/NOTICE.md records for data/tsk.tsv.gz, the same file
// blood-cross-references ships.
const bundledSHA256 = "d9a56347f6b10d9044222a3d9d2f05aa84a716d38f81c4d7e1c441d2ce37696d"

var bundled = sync.OnceValues(func() (*xref.Index, error) {
	return xref.Load("data/tsk.tsv.gz")
})

func bundledIndex(t *testing.T) *xref.Index {
	t.Helper()
	idx, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func look(t *testing.T, text string, limit int) []string {
	t.Helper()
	v, err := xref.ParseVerse(text)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := bundledIndex(t).Lookup(v, limit)
	if err != nil {
		t.Fatal(err)
	}
	return displays(entries)
}

func lookup(t *testing.T, text string) []xref.Entry {
	t.Helper()
	v, err := xref.ParseVerse(text)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := bundledIndex(t).Lookup(v, xref.NoLimit)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestBundledDataIsTheBloodFile(t *testing.T) {
	b, err := os.ReadFile("data/tsk.tsv.gz")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != bundledSHA256 {
		t.Errorf("data/tsk.tsv.gz sha256 = %s, want %s", got, bundledSHA256)
	}
}

func TestBundledDataHasEveryTSKEntry(t *testing.T) {
	idx := bundledIndex(t)
	if idx.VerseCount() != 29055 || idx.EntryCount() != 63681 {
		t.Errorf("VerseCount, EntryCount = %d, %d; want 29055, 63681", idx.VerseCount(), idx.EntryCount())
	}
}

func TestJohn316ListsTSKsThreeEntriesInOrder(t *testing.T) {
	entries := lookup(t, "John 3:16")
	if len(entries) != 3 || entries[0].Number != 1 || entries[2].Number != 3 || xref.ReferenceCount(entries) != 17 {
		t.Fatalf("Lookup(John 3:16) = %+v", entries)
	}
	want := []string{
		"Luke 2:14", "Romans 5:8", "2 Corinthians 5:19-21", "Titus 3:4", "1 John 4:9",
		"1 John 4:10", "1 John 4:19", "John 1:14", "John 1:18", "Genesis 22:12", "Mark 12:6",
		"Romans 5:10", "Romans 8:32", "John 3:15", "Matthew 9:13", "1 Timothy 1:15",
		"1 Timothy 1:16",
	}
	if got := displays(entries); !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup(John 3:16) = %q", got)
	}
}

func TestGenesis11KeepsRangesAndSplitsCommaLists(t *testing.T) {
	entries := lookup(t, "Gen 1:1")
	// TSK numbers Genesis 1:1's first entry 2.
	if entries[0].Number != 2 || entries[0].References[0].String() != "Proverbs 8:22-24" || entries[0].References[3].String() != "John 1:1-3" {
		t.Errorf("first entry = %+v", entries[0])
	}
	all := displays(entries)
	if !slices.Contains(all, "Psalms 33:6") || !slices.Contains(all, "Psalms 33:9") || slices.Contains(all, "Psalms 33:6-9") {
		t.Errorf("Psalms 33:6,9 was not split: %q", all)
	}
}

func TestGenesis126DropsReferencesRepeatedFromAnEarlierEntry(t *testing.T) {
	v := verse(1, 1, 26)
	raw, err := bundledIndex(t).Entries(v)
	if err != nil || xref.ReferenceCount(raw) != 40 {
		t.Fatalf("Entries(Genesis 1:26) has %d references, %v; want 40", xref.ReferenceCount(raw), err)
	}
	entries := lookup(t, "Genesis 1:26")
	if xref.ReferenceCount(entries) != 32 || len(entries[2].References) != 10 || entries[2].References[7].String() != "Acts 17:20" {
		t.Errorf("Lookup(Genesis 1:26) = %+v", entries)
	}
}

func TestTheLimitCutsAcrossEntriesInTSKOrder(t *testing.T) {
	nine := look(t, "John 3:16", 9)
	if len(nine) != 9 || nine[7] != "John 1:14" || nine[8] != "John 1:18" {
		t.Errorf("John 3:16, limit 9 = %q", nine)
	}
	ten := look(t, "Ps 23:1", 10)
	if len(ten) != 10 || ten[0] != "Psalms 79:13" || ten[9] != "Micah 5:2" {
		t.Errorf("Ps 23:1, limit 10 = %q", ten)
	}
}

func TestNumberedAndOneChapterBooksResolve(t *testing.T) {
	want := []string{"1 John 2:4", "1 John 2:9", "1 John 3:6", "John 8:54", "John 8:55"}
	if got := look(t, "1 Jn 4:8", 5); !reflect.DeepEqual(got, want) {
		t.Errorf("1 Jn 4:8 = %q", got)
	}
	jude := lookup(t, "Jude 3")
	if len(jude) != 5 || jude[4].References[0].String() != "Ephesians 1:1" {
		t.Errorf("Jude 3 = %+v", jude)
	}
}

func TestACrossChapterRangeFromTheSourceSurvives(t *testing.T) {
	want := []string{"Leviticus 5:2", "Leviticus 5:3", "Leviticus 12:1-13:59"}
	if got := look(t, "Lev 7:21", 3); !reflect.DeepEqual(got, want) {
		t.Errorf("Lev 7:21 = %q", got)
	}
}

func TestVersesTSKDoesNotListComeBackEmpty(t *testing.T) {
	for _, text := range []string{"Ps 23:7", "Jude 26"} {
		if got := look(t, text, xref.NoLimit); len(got) != 0 {
			t.Errorf("%s = %q, want nothing", text, got)
		}
	}
}

func TestEveryBundledEntryReads(t *testing.T) {
	idx := bundledIndex(t)
	refs := 0
	for b := 1; b <= xref.BookCount; b++ {
		for c := 1; c <= xref.ChapterCount(b); c++ {
			for v := 1; v <= 176; v++ {
				entries, err := idx.Entries(verse(b, c, v))
				if err != nil {
					t.Fatalf("%v: %v", verse(b, c, v), err)
				}
				refs += xref.ReferenceCount(entries)
			}
		}
	}
	if refs != 378691 {
		t.Errorf("the data holds %d references, want 378691", refs)
	}
}
