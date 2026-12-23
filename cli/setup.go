package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func NeedsSetup() (bool, error) {
	_, err := os.Stat(filepath.Join(SettingsDir(), "settings.json"))

	if os.IsNotExist(err) {
		return true, nil
	}

	return false, err
}

func RunSetup(input io.Reader, output io.Writer) (bool, error) {
	settings := DefaultSettings()
	reader := bufio.NewReader(input)

	read := func() (string, error) {
		line, err := reader.ReadString('\n')
		return strings.TrimSpace(line), err
	}

	for {
		fmt.Fprintln(output, "\n================================")
		fmt.Fprintln(output, "     WELCOME TO BOOKBASKET")
		fmt.Fprintln(output, "   Discover. Collect. Organise.")
		fmt.Fprintln(output, "================================")
		fmt.Fprintln(output, "\nLet's get you started.")
		fmt.Fprintln(output, "\nNickname:", settings.Nickname)
		fmt.Fprintln(output, "Download folder:", settings.DownloadDirectory)
		fmt.Fprintln(output, "\n[1] Continue with these settings")
		fmt.Fprintln(output, "[2] Customise my settings")
		fmt.Fprintln(output, "[0] Exit")
		fmt.Fprint(output, "\nSelect [1]: ")

		choice, err := read()
		if err != nil {
			return false, err
		}

		switch choice {
		case "", "1":
			if err := ValidateSettings(settings); err != nil {
				fmt.Fprintln(output, err)
				continue
			}

			if err := CheckDownloadDirectory(settings.DownloadDirectory); err != nil {
				fmt.Fprintln(output, err)
				continue
			}

			if err := SaveSettings(settings); err != nil {
				return false, err
			}

			fmt.Fprintln(output, "\nSetup complete. Welcome to BookBasket!")
			return true, nil

		case "2":
			next := settings

			fmt.Fprint(output, "Nickname (blank to keep): ")
			nickname, err := read()
			if err != nil {
				return false, err
			}

			if nickname != "" {
				next.Nickname = nickname
			}

			fmt.Fprint(output, "Download folder (blank to keep): ")
			directory, err := read()
			if err != nil {
				return false, err
			}

			if directory != "" {
				directory = strings.Trim(directory, "\"")
				next.DownloadDirectory, err = filepath.Abs(directory)
				if err != nil {
					fmt.Fprintln(output, err)
					continue
				}
			}

			if err := ValidateSettings(next); err != nil {
				fmt.Fprintln(output, err)
				continue
			}

			settings = next

		case "0":
			return false, nil

		default:
			fmt.Fprintln(output, "Invalid selection.")
		}
	}
}

func CheckDownloadDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, ".bookbasket-write-test-*")
	if err != nil {
		return fmt.Errorf("download directory is not writable: %w", err)
	}

	name := f.Name()
	defer os.Remove(name)

	return f.Close()
}
