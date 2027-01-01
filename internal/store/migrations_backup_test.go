package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestDataIsCopiedBeforeAnUpdate(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "punisher.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	files := fstest.MapFS{"001_a.sql": {Data: []byte(`CREATE TABLE notes (body TEXT); INSERT INTO notes VALUES ('mine');`)}}
	copies := func() []string {
		found, err := filepath.Glob(path + ".before-*")
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	for range 2 { // a new database, then a start with nothing to update
		if err := s.Migrate(ctx, files); err != nil {
			t.Fatal(err)
		}
	}
	if c := copies(); len(c) != 0 {
		t.Fatalf("nothing to back up yet: %v", c)
	}
	files["002_b.sql"] = &fstest.MapFile{Data: []byte(`DELETE FROM notes;`)}
	files["003_c.sql"] = &fstest.MapFile{Data: []byte(`broken`)}
	for range 2 { // fails at 003, and again on the next start
		if err := s.Migrate(ctx, files); err == nil {
			t.Fatal("003 must fail")
		}
	}
	old, err := Open(path + ".before-002_b")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = old.Close() }()
	var body string
	if err := old.DB().QueryRow(`SELECT body FROM notes`).Scan(&body); err != nil || body != "mine" {
		t.Fatalf("copy = %q, %v", body, err)
	}
	if fi, err := os.Stat(path + ".before-002_b"); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v %v", fi, err)
	}
}
