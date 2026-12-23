package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationIsolation(t *testing.T) {
	isolateSettings(t)

	home := t.TempDir()
	t.Setenv("HOME", home)

	legacy := filepath.Join(home, ".config", "bookbasket")

	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(legacy, "basket.json")

	if err := os.WriteFile(source, []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyData(); err != nil {
		t.Fatal(err)
	}

	destination := filepath.Join(SettingsDir(), "basket.json")

	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatal("Migration ignored configuration isolation")
	}

	if _, err := os.Stat(source); err != nil {
		t.Fatal("Original data was removed")
	}
}

func TestMigrationCopiesFiles(t *testing.T) {
	legacy := t.TempDir()
	target := t.TempDir()

	files := []string{
		"settings.json",
		"terminal.json",
		"basket.json",
		"download-history.json",
		"library-history.json",
		"library-audit.json",
	}

	for _, name := range files {
		if err := os.WriteFile(
			filepath.Join(legacy, name),
			[]byte("original-"+name),
			0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	if err := migrateLegacyFiles(legacy, target); err != nil {
		t.Fatal(err)
	}

	for _, name := range files {
		for _, dir := range []string{legacy, target} {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "original-"+name {
				t.Fatalf("Data changed: %s", name)
			}
		}
	}
}

func TestMigrationNeverOverwrites(t *testing.T) {
	legacy := t.TempDir()
	target := t.TempDir()

	source := filepath.Join(legacy, "basket.json")
	destination := filepath.Join(target, "basket.json")

	if err := os.WriteFile(source, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(destination, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		if err := migrateLegacyFiles(legacy, target); err != nil {
			t.Fatal(err)
		}
	}

	data, err := os.ReadFile(destination)
	if err != nil || string(data) != "new" {
		t.Fatal("Migration overwrote existing data")
	}

	data, err = os.ReadFile(source)
	if err != nil || string(data) != "old" {
		t.Fatal("Migration altered original data")
	}
}

func TestMigrationMissingSource(t *testing.T) {
	legacy := filepath.Join(t.TempDir(), "missing")
	target := t.TempDir()

	if err := migrateLegacyFiles(legacy, target); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Fatal("Unexpected migration files")
	}
}
