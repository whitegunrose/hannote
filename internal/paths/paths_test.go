package paths

import (
	"path/filepath"
	"testing"
)

func TestDataDirPrecedence(t *testing.T) {
	t.Setenv("HANNOTE_DATA_DIR", "/tmp/override")
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg")
	if d, _ := DataDir(); d != "/tmp/override" {
		t.Errorf("with HANNOTE_DATA_DIR: got %q", d)
	}

	t.Setenv("HANNOTE_DATA_DIR", "")
	if d, _ := DataDir(); d != filepath.Join("/tmp/xdg", "hannote") {
		t.Errorf("with XDG_DATA_HOME: got %q", d)
	}

	// Neither variable set: fall back to the home folder. HOME points at a
	// temporary folder so the answer is the same on every machine.
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", home)
	want := filepath.Join(home, ".local", "share", "hannote")
	if d, err := DataDir(); err != nil || d != want {
		t.Errorf("with neither variable: got %q, %v; want %q", d, err, want)
	}
	if p, _ := DictDB(); p != filepath.Join(want, "krdict.db") {
		t.Errorf("DictDB = %q", p)
	}
	if p, _ := VocabDB(); p != filepath.Join(want, "vocab.db") {
		t.Errorf("VocabDB = %q", p)
	}
}

// With no variables and no home folder there is nowhere to put data, so
// DataDir must say so rather than return a relative path.
func TestDataDirNoHome(t *testing.T) {
	t.Setenv("HANNOTE_DATA_DIR", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "")
	if d, err := DataDir(); err == nil {
		t.Errorf("DataDir = %q, want an error", d)
	}
}
