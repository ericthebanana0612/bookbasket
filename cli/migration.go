package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func MigrateLegacyData() error {
	if os.Getenv("XDG_CONFIG_HOME") != "" {
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	legacy := filepath.Join(home, ".config", "bookbasket")
	target := SettingsDir()

	if filepath.Clean(legacy) == filepath.Clean(target) {
		return nil
	}

	if runtime.GOOS == "windows" {
		if filepath.Clean(target) == "." {
			return fmt.Errorf("invalid configuration directory")
		}
	}

	return migrateLegacyFiles(legacy, target)
}

func migrateLegacyFiles(legacy, target string) error {
	files := []string{
		"settings.json",
		"terminal.json",
		"basket.json",
		"download-history.json",
		"library-history.json",
		"library-audit.json",
	}

	for _, name := range files {
		source := filepath.Join(legacy, name)
		destination := filepath.Join(target, name)

		data, err := os.ReadFile(source)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}

		if err := os.MkdirAll(target, 0700); err != nil {
			return err
		}

		f, err := os.OpenFile(
			destination,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			0600,
		)

		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}

		_, writeErr := f.Write(data)
		closeErr := f.Close()

		if writeErr != nil {
			os.Remove(destination)
			return writeErr
		}
		if closeErr != nil {
			os.Remove(destination)
			return closeErr
		}

		fmt.Println("Migrated:", name)
	}

	return nil
}
