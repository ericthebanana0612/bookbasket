package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var retailMarker = regexp.MustCompile(`(?i)\s*(\(retail\)|\[retail\])\s*`)
var spaces = regexp.MustCompile(`\s+`)

func cleanLocalName(name string) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	stem = terminalID.ReplaceAllString(stem, "")
	stem = strings.TrimSpace(spaces.ReplaceAllString(retailMarker.ReplaceAllString(stem, " "), " "))
	if stem == "" || stem == "." || stem == ".." {
		return name
	}
	return stem + strings.ToLower(ext)
}

type localChange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func localRenamePlan(records []libraryRecord) []localChange {
	var plan []localChange
	for _, r := range records {
		if n := cleanLocalName(r.Name); n != r.Name {
			plan = append(plan, localChange{r.Name, n})
		}
	}
	return plan
}

func applyLocalRename(dir string, c localChange) error {
	if filepath.Base(c.From) != c.From || filepath.Base(c.To) != c.To || c.From == c.To {
		return fmt.Errorf("invalid rename")
	}
	src, dst := filepath.Join(dir, c.From), filepath.Join(dir, c.To)
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	}
	// Exclusive destination creation also works on Android shared storage.
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			os.Remove(dst)
		}
	}()
	if _, err = out.ReadFrom(in); err != nil {
		out.Close()
		return err
	}
	if err = out.Sync(); err != nil {
		out.Close()
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	if err = os.Chtimes(dst, info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	// Windows requires the source handle to be closed
	// before the original file can be removed.
	if err = in.Close(); err != nil {
		return err
	}
	if err = os.Remove(src); err != nil {
		return err
	}
	ok = true
	return nil
}

type localSnapshot struct {
	At    time.Time       `json:"at"`
	Files []libraryRecord `json:"files"`
}

func recordLocalSnapshot(path string, records []libraryRecord) error {
	var history []localSnapshot
	b, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(b, &history); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	history = append(history, localSnapshot{time.Now(), records})
	if len(history) > 30 {
		history = history[len(history)-30:]
	}
	return saveTerminalJSON(path, history)
}
