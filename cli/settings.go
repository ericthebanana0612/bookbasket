package cli

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type AppSettings struct {
	Nickname          string `json:"nickname"`
	DownloadDirectory string `json:"download_directory"`
}

func SettingsDir() string {
	dir, err := os.UserConfigDir()
	if err == nil {
		return filepath.Join(dir, "bookbasket")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "bookbasket")
}

func DefaultDownloadDirectory() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	if runtime.GOOS == "android" ||
		strings.Contains(os.Getenv("PREFIX"), "com.termux") {

		shared := filepath.Join(home, "storage", "downloads")

		if info, err := os.Stat(shared); err == nil && info.IsDir() {
			dir := filepath.Join(shared, "BookBasket")
			if os.MkdirAll(dir, 0700) == nil {
				f, err := os.CreateTemp(dir, ".write-test-*")
				if err == nil {
					f.Close()
					os.Remove(f.Name())
					return dir
				}
			}
		}
	}

	return filepath.Join(home, "Downloads", "BookBasket")
}

func DefaultSettings() AppSettings {
	var random [4]byte
	if _, err := rand.Read(random[:]); err != nil {
		panic(err)
	}

	return AppSettings{
		Nickname:          "bb" + hex.EncodeToString(random[:]),
		DownloadDirectory: DefaultDownloadDirectory(),
	}
}

func LoadSettings() (AppSettings, error) {
	path := filepath.Join(SettingsDir(), "settings.json")

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		settings := DefaultSettings()
		return settings, SaveSettings(settings)
	}
	if err != nil {
		return AppSettings{}, err
	}

	var settings AppSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, err
	}

	if err := ValidateSettings(settings); err != nil {
		return settings, err
	}

	return settings, nil
}

func ValidateSettings(settings AppSettings) error {
	nick := settings.Nickname
	if len(nick) < 1 || len(nick) > 30 {
		return fmt.Errorf("nickname must contain 1-30 characters")
	}

	for i, c := range nick {
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		digit := c >= '0' && c <= '9'

		if !letter && !(i > 0 && (digit || c == '_' || c == '-')) {
			return fmt.Errorf("invalid IRC nickname")
		}
	}

	if strings.TrimSpace(settings.DownloadDirectory) == "" {
		return fmt.Errorf("download directory cannot be empty")
	}

	return nil
}

func SaveSettings(settings AppSettings) error {
	if err := ValidateSettings(settings); err != nil {
		return err
	}

	return saveTerminalJSON(
		filepath.Join(SettingsDir(), "settings.json"),
		settings,
	)
}
