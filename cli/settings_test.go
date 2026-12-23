package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func isolateSettings(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	if runtime.GOOS == "darwin" {
		t.Setenv("HOME", dir)
	}
}

func TestSettingsPersistence(t *testing.T) {
	isolateSettings(t)

	first, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}

	second, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Fatal("Settings did not persist")
	}
}

func TestCustomSettings(t *testing.T) {
	isolateSettings(t)

	expected := AppSettings{
		Nickname:          "BookBasketTest",
		DownloadDirectory: t.TempDir(),
	}

	if err := SaveSettings(expected); err != nil {
		t.Fatal(err)
	}

	actual, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}

	if actual != expected {
		t.Fatal("Custom settings did not persist")
	}
}

func TestInvalidNicknames(t *testing.T) {
	for _, nick := range []string{
		"", "123test", "bad nickname",
		"bad!nick", "bad@nick",
		strings.Repeat("a", 31),
	} {
		settings := AppSettings{
			Nickname:          nick,
			DownloadDirectory: t.TempDir(),
		}

		if ValidateSettings(settings) == nil {
			t.Errorf("Accepted invalid nickname: %q", nick)
		}
	}
}

func TestSetupWizard(t *testing.T) {
	isolateSettings(t)

	dir := t.TempDir()
	input := strings.NewReader(
		"2\nBookBasketTest\n" + dir + "\n1\n",
	)

	var output bytes.Buffer

	completed, err := RunSetup(input, &output)
	if err != nil || !completed {
		t.Fatalf("Setup failed: %v", err)
	}

	settings, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}

	if settings.Nickname != "BookBasketTest" ||
		settings.DownloadDirectory != dir {
		t.Fatal("Wizard settings were not saved")
	}

	needed, err := NeedsSetup()
	if err != nil || needed {
		t.Fatal("Wizard would appear again")
	}
}

func TestSetupCancellation(t *testing.T) {
	isolateSettings(t)

	var output bytes.Buffer

	completed, err := RunSetup(
		strings.NewReader("0\n"), &output,
	)

	if err != nil || completed {
		t.Fatal("Setup cancellation failed")
	}

	path := filepath.Join(SettingsDir(), "settings.json")

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("Cancelled setup created settings")
	}
}

func TestDownloadDirectoryValidation(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "books")

	if err := CheckDownloadDirectory(dir); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}

	if CheckDownloadDirectory(file) == nil {
		t.Fatal("Accepted a file as a directory")
	}
}
