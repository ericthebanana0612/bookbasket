package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTerminalLocalRename(t *testing.T) {
	d := t.TempDir()
	old := "Book (retail).EPUB"
	next := "Book.epub"
	if cleanLocalName(old) != next {
		t.Fatal("clean name")
	}
	if err := os.WriteFile(filepath.Join(d, old), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, next), []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if applyLocalRename(d, localChange{old, next}) == nil {
		t.Fatal("overwrote destination")
	}
	for name, expected := range map[string]string{
		old:  "test",
		next: "existing",
	} {
		data, err := os.ReadFile(filepath.Join(d, name))
		if err != nil || string(data) != expected {
			t.Fatalf("Collision changed file: %s", name)
		}
	}

	if err := os.Remove(filepath.Join(d, next)); err != nil {
		t.Fatal(err)
	}
	if err := applyLocalRename(d, localChange{old, next}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(d, next))
	if err != nil || string(b) != "test" {
		t.Fatal("content changed")
	}

	if _, err := os.Stat(filepath.Join(d, old)); !os.IsNotExist(err) {
		t.Fatal("Original file was not removed")
	}
}
