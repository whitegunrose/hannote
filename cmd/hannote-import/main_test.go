package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSortNatural(t *testing.T) {
	files := []string{
		"x/10_5000_20261019.xml", "x/2_5000_20261019.xml", "x/notes.xml",
		"x/1_5000_20261019.xml", "x/11_3671_20261019.xml", "x/5000.xml",
	}
	sortNatural(files)
	got := strings.Join(files, " ")
	want := "x/1_5000_20261019.xml x/2_5000_20261019.xml x/10_5000_20261019.xml " +
		"x/11_3671_20261019.xml x/5000.xml x/notes.xml"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// goodXML holds one valid entry.
const goodXML = `<?xml version="1.0" encoding="UTF-8"?>
<LexicalResource dtdVersion="16">
	<Lexicon>
		<LexicalEntry att="id" val="92065">
			<feat att="homonym_number" val="2" />
			<feat att="lexicalUnit" val="단어" />
			<feat att="partOfSpeech" val="부사" />
			<Lemma>
				<feat att="writtenForm" val="방금" />
			</Lemma>
			<Sense att="id" val="1">
				<feat att="definition" val="말하고 있는 시점보다 바로 조금 전에." />
			</Sense>
		</LexicalEntry>
	</Lexicon>
</LexicalResource>
`

// noLemmaXML holds an entry without a Lemma, so it has no headword.
const noLemmaXML = `<?xml version="1.0" encoding="UTF-8"?>
<LexicalResource dtdVersion="16">
	<Lexicon>
		<LexicalEntry att="id" val="57833">
			<feat att="lexicalUnit" val="단어" />
			<Sense att="id" val="1">
				<feat att="definition" val="뜻" />
			</Sense>
		</LexicalEntry>
	</Lexicon>
</LexicalResource>
`

// brokenXML closes LexicalEntry with the wrong tag.
const brokenXML = `<?xml version="1.0" encoding="UTF-8"?>
<LexicalResource dtdVersion="16">
	<Lexicon>
		<LexicalEntry att="id" val="57833">
			<Lemma>
				<feat att="writtenForm" val="방금" />
			</Lemma>
		</Lexicon>
</LexicalResource>
`

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runFailingImport imports 1_good.xml then 2_bad.xml (holding bad) over an
// existing krdict.db, and checks the import fails without touching it.
// The good file goes first so entries are already written when the import
// fails: the test checks they are thrown away.
func runFailingImport(t *testing.T, bad, wantErr string) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "1_good.xml"), goodXML)
	writeFile(t, filepath.Join(dir, "2_bad.xml"), bad)

	outDir := t.TempDir()
	out := filepath.Join(outDir, "krdict.db")
	const old = "old dictionary"
	writeFile(t, out, old)

	err := run(dir, out, false)
	if err == nil {
		t.Fatal("run succeeded on a bad file")
	}
	if !strings.Contains(err.Error(), "2_bad.xml") || !strings.Contains(err.Error(), wantErr) {
		t.Errorf("error = %q, want it to name 2_bad.xml and say %q", err, wantErr)
	}
	if got, err := os.ReadFile(out); err != nil || string(got) != old {
		t.Errorf("krdict.db = %q, %v; want it unchanged (%q)", got, err, old)
	}
	if _, err := os.Stat(out + ".tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("krdict.db.tmp left behind (stat error: %v)", err)
	}
}

func TestRunFailureKeepsExistingDB(t *testing.T) {
	runFailingImport(t, noLemmaXML, "has no headword")
}

func TestRunBrokenXMLKeepsExistingDB(t *testing.T) {
	runFailingImport(t, brokenXML, "XML syntax error")
}

func TestRunNoXMLFiles(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(t.TempDir(), "krdict.db")
	err := run(dir, out, false)
	if err == nil || !strings.Contains(err.Error(), "no .xml files") {
		t.Fatalf("error = %v, want \"no .xml files\"", err)
	}
	for _, p := range []string{out, out + ".tmp"} {
		if _, err := os.Stat(p); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s was created (stat error: %v)", filepath.Base(p), err)
		}
	}
}
