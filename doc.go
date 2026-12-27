// Package xref looks up the cross references the Treasury of Scripture Knowledge (TSK, about
// 1880, public domain) lists for a Bible verse.
//
// It works with references only: it holds verse numbers, never Bible text, and makes no
// network calls. Load the bundled data file data/tsk.tsv.gz with [Load], parse a verse with
// [ParseVerse], and ask the index for its entries with [Index.Lookup]:
//
//	idx, err := xref.Load("data/tsk.tsv.gz")
//	if err != nil { ... }
//	v, err := xref.ParseVerse("John 3:16")
//	if err != nil { ... }
//	entries, err := idx.Lookup(v, 5)
//
// Each [Entry] is one TSK entry for the verse, in TSK order, holding its [Reference] values.
package xref
