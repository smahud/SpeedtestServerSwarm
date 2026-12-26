package durable

import (
	"os"
	"path/filepath"
	"testing"
)

// V50-S5: the atomic durable write must produce the exact content at the
// final path with the requested mode and leave no temp file behind.
func TestV50WriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	data := []byte(`{"hello":"world"}`)
	if err := WriteFileAtomic(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Fatalf("content mismatch: %q", got)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("perm %v", st.Mode().Perm())
	}
	// overwrite path (the rename-over-existing case used by every persist site)
	if err := WriteFileAtomic(path, []byte(`{"x":2}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got2, _ := os.ReadFile(path)
	if string(got2) != `{"x":2}` {
		t.Fatalf("overwrite mismatch: %q", got2)
	}
}

func TestV50DirOf(t *testing.T) {
	cases := map[string]string{
		"/a/b/c.json": "/a/b",
		"/x":          "/",
		"c.json":      ".",
	}
	for in, want := range cases {
		if got := dirOf(in); got != want {
			t.Errorf("dirOf(%q)=%q want %q", in, got, want)
		}
	}
}
