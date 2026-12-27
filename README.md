# go-cross-references

A Go library and command-line tool that looks up the cross references the **Treasury of
Scripture Knowledge** (TSK, about 1880, public domain) lists for a Bible verse. Give it
"John 3:16" and it returns the related references, grouped by TSK entry, in TSK order.

This is the Go version of [blood-cross-references](https://github.com/coreyhaines31/blood-cross-references),
with the same behavior, command line and output. There is also a Rust version,
[rust-cross-references](https://github.com/coreyhaines31/rust-cross-references).

It works with references, dictionary entries or dates only; this library uses references only.
It contains no Bible text: it does not fetch, display, search or ship Bible text, it is not a
Bible API client, and it makes no network calls, keeps no accounts and sends no analytics. The
bundled data holds verse numbers and nothing else.

```console
$ xref "John 3:16"
John 3:16: 17 cross references (Treasury of Scripture Knowledge)
  1: Luke 2:14; Romans 5:8; 2 Corinthians 5:19-21; Titus 3:4; 1 John 4:9; 1 John 4:10; 1 John 4:19
  2: John 1:14; John 1:18; Genesis 22:12; Mark 12:6; Romans 5:10; Romans 8:32
  3: John 3:15; Matthew 9:13; 1 Timothy 1:15; 1 Timothy 1:16
```

The numbers on the left are TSK's entry numbers. In the printed TSK, each entry hangs off a word
or phrase of the verse; those catchwords quote the verse, so this project leaves them out.

## Build

You need Go 1.24 or newer. There are no other dependencies: the code uses only the Go standard
library.

```sh
git clone https://github.com/coreyhaines31/go-cross-references
cd go-cross-references
go test ./...
go build -o ./xref ./cmd/xref
```

`go install github.com/coreyhaines31/go-cross-references/cmd/xref@latest` also builds the
command, but it does not install the data file; point `XREF_DATA` at a copy of
`data/tsk.tsv.gz` (see "Finding the data" below).

## Command line

```console
$ xref --limit 10 "Ps 23:1"
Psalms 23:1: 10 cross references (Treasury of Scripture Knowledge)
  3: Psalms 79:13; Psalms 80:1; Isaiah 40:11; Jeremiah 23:3; Jeremiah 23:4; Ezekiel 34:11; Ezekiel 34:12; Ezekiel 34:23; Ezekiel 34:24; Micah 5:2

$ xref --flat --osis -n 3 1 Jn 4:8
1John.2.4
1John.2.9
1John.3.6

$ xref --json --limit 2 "Gen 1:1"
{"query":"Gen 1:1","verse":{"display":"Genesis 1:1","osis":"Gen.1.1","book":1,"chapter":1,"verse":1},"source":"Treasury of Scripture Knowledge","count":2,"entries":[{"entry":2,"references":[{"display":"Proverbs 8:22-24","osis":"Prov.8.22-Prov.8.24","book":20,"chapter":8,"verse":22,"end_chapter":8,"end_verse":24},{"display":"Proverbs 16:4","osis":"Prov.16.4","book":20,"chapter":16,"verse":4,"end_chapter":16,"end_verse":4}]}]}
```

| Option | Effect |
|---|---|
| `--json` | Print one JSON object. On an error, also print `{"error":{"code":...,"message":...}}`. |
| `-n N`, `--limit N` | Print at most N references, counted in TSK order across entries. |
| `--flat` | Print one reference per line, without entry numbers. |
| `--osis` | Print OSIS references (`Rom.5.8`) instead of names. |
| `--data PATH` | Read the data from PATH, gzip-compressed or plain. |
| `-h`, `--help` / `-V`, `--version` | Print help or the version. |

Options may come before or after the reference, values may be attached (`--limit=5`, `-n5`),
and `--` ends the options.

References can be written as `John 3:16`, `Jn 3.16`, `John.3.16`, `1 John 4:8`, `I John 4:8`,
`First John 4:8`, `Ps. 23:1`, `Song of Songs 2:1`, or as a unique start of a book name
(`Deuter 6:4`). In one-chapter books a bare number is the verse: `Jude 3`. Quotes are optional.

Each reference appears once, where TSK first lists it; repeats in later entries are dropped, and
an entry left empty disappears. A comma list in TSK (`Ps 33:6,9`) becomes separate references;
ranges (`Prov 8:22-24`) stay ranges.

**Exit status:** 0 when references were found; 1 when the reference is valid but TSK lists
nothing for it (which includes verses that do not exist, such as Psalm 23:7); 2 for bad input
(unknown book, chapter out of range, ranges, bad options); 3 when the data file is missing or
damaged.

**Finding the data:** `--data PATH`, else the `XREF_DATA` environment variable, else
`data/tsk.tsv.gz` in the current directory, beside the `xref` binary, or one directory above it.
Running the binary from the repository root, or keeping it next to a `data/` directory, needs no
setup.

## Library

```sh
go get github.com/coreyhaines31/go-cross-references
```

The package is named `xref`. Copy `data/tsk.tsv.gz` (and `data/NOTICE.md`) into your project,
then:

```go
package main

import (
	"fmt"
	"log"

	xref "github.com/coreyhaines31/go-cross-references"
)

func main() {
	idx, err := xref.Load("data/tsk.tsv.gz")
	if err != nil {
		log.Fatal(err) // an I/O error, or *xref.BadDataError when the file is damaged
	}
	verse, err := xref.ParseVerse("John 3:16")
	if err != nil {
		log.Fatal(err) // *xref.BadReferenceError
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
}
```

The API:

- `ParseVerse(text) (Verse, error)` parses one verse, failing with `*BadReferenceError` (`Input`,
  `Reason`). `Verse` has `Book` (1 to 66), `Chapter` and `Verse`, with `String()` ("John 3:16")
  and `OSIS()` ("John.3.16").
- `Load(path)` reads the data file. `FromBytes(b)` and `FromText(text)` build an index from data
  you already hold. A damaged file fails with `*BadDataError` (`Line`, `Reason`).
- `idx.Lookup(verse, limit) ([]Entry, error)` returns entries with each reference once, in TSK
  order, at most `limit` references; a negative limit such as `xref.NoLimit` keeps them all.
  `idx.Entries(verse)` returns the entries exactly as the data lists them. `idx.Contains(verse)`,
  `idx.VerseCount()` and `idx.EntryCount()` describe the data. An `*Index` is safe for
  concurrent use.
- `Entry` has `Number` (TSK's sort order) and `References []Reference`. `Reference` has `Book`,
  `Chapter`, `Verse`, `EndChapter` and `EndVerse`, with `String()` ("Leviticus 12:1-13:59"),
  `OSIS()` and `IsRange()`. `ParseCompact(text)` reads the data file's `B.C.V` form.
- `Dedupe(entries, limit)`, `Flatten(entries)` and `ReferenceCount(entries)` work on entry lists.
- `FindBook(name)` (failing with `*UnknownBookError`), `NormalizeBook(name)`, `BookName(book)`,
  `BookOSIS(book)`, `ChapterCount(book)` and `IsBook(book)` cover the 66-book table.

## Data source and license

`data/tsk.tsv.gz` (1.2 MB) is built from `tskxref.txt` in
[ariseshinestudio/TSK](https://github.com/ariseshinestudio/TSK), whose repository description
says "Treasury of Scripture Knowledge (original) ... License: Public Domain". The CrossWire SWORD
module of the same work states `DistributionLicense=Public Domain`. The data keeps its
public-domain status; the MIT license below covers the code only. The file is byte-for-byte the
one blood-cross-references ships, and a test checks its SHA-256.

[`data/NOTICE.md`](data/NOTICE.md) records the source file and its checksum, how and when the
license was verified, and every change made to the data. In short:
[`tools/prepare_tsk.py`](tools/prepare_tsk.py) drops the catchword column (quoted Bible words),
writes references as numbers, splits comma lists, fixes 14 oddly written source references, and
drops 60 tokens that cannot be resolved. The result is 63,681 entries on 29,055 verses, with
378,691 references. To rebuild it, download `tskxref.txt` and run
`python3 tools/prepare_tsk.py tskxref.txt data/tsk.tsv.gz`; the output is byte-for-byte the same.

## Limits of v1

- One verse per query. Ranges (`John 3:16-18`) and whole chapters are refused.
- KJV verse numbering and the 66-book Protestant canon only; TSK has no deuterocanonical
  entries. References in other numbering systems need converting first.
- Book names are English. Verses past the end of a chapter are not detected as invalid; they
  simply have no entries (exit status 1).
- Results show TSK's entry numbers but not the catchwords that label them in print.
- No reverse lookup ("which verses point to Romans 5:8").
- The data is read from a file at run time; it is not embedded in the binary.

## Development

`go test ./...` runs the unit tests and the tests against the bundled data, all offline.
`sh tools/smoke.sh ./xref` checks a built binary's output and exit statuses. CI
(`.github/workflows/ci.yml`) runs `gofmt`, `go vet ./...`, `go test -race ./...`,
`go build ./...` and the smoke test.

## License

MIT, copyright (c) 2026 Corey Haines. See [LICENSE](LICENSE). The bundled TSK data is public
domain; see [data/NOTICE.md](data/NOTICE.md).

## Related

[Scholion Bible](https://scholionbible.com) is a free study Bible.

## Other Go church libraries

- [go-versification](https://github.com/coreyhaines31/go-versification): a versification mapper that converts Bible references between numbering systems
- [go-strongs](https://github.com/coreyhaines31/go-strongs): looks up public-domain Strong's Hebrew and Greek dictionary entries by number
- [go-lectionary](https://github.com/coreyhaines31/go-lectionary): returns the appointed readings for a date from the 1871 revision of the 1662 Book of Common Prayer Table of Lessons, as references
- [go-liturgical-calendar](https://github.com/coreyhaines31/go-liturgical-calendar): computes Western church-year dates and seasons for a given year
