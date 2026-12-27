package xref_test

import (
	"fmt"
	"log"

	xref "github.com/coreyhaines31/go-cross-references"
)

func Example() {
	idx, err := xref.Load("data/tsk.tsv.gz")
	if err != nil {
		log.Fatal(err)
	}
	verse, err := xref.ParseVerse("John 3:16")
	if err != nil {
		log.Fatal(err)
	}
	entries, err := idx.Lookup(verse, 5)
	if err != nil {
		log.Fatal(err)
	}
	for _, entry := range entries {
		for _, r := range entry.References {
			fmt.Printf("%d\t%s\t%s\n", entry.Number, r, r.OSIS())
		}
	}
	// Output:
	// 1	Luke 2:14	Luke.2.14
	// 1	Romans 5:8	Rom.5.8
	// 1	2 Corinthians 5:19-21	2Cor.5.19-2Cor.5.21
	// 1	Titus 3:4	Titus.3.4
	// 1	1 John 4:9	1John.4.9
}
