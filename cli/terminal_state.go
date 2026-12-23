package cli

import (
	"encoding/json"
	"fmt"
	"github.com/ericthebanana0612/bookbasket/core"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func saveTerminalJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".terminal-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func terminalSelection(input string, limit int) ([]int, error) {
	var out []int
	seen := map[int]bool{}
	for _, part := range strings.Split(input, ",") {
		a, b, rangeOK := strings.Cut(strings.TrimSpace(part), "-")
		lo, err := strconv.Atoi(strings.TrimSpace(a))
		if err != nil {
			return nil, fmt.Errorf("invalid selection: %s", part)
		}
		hi := lo
		if rangeOK {
			hi, err = strconv.Atoi(strings.TrimSpace(b))
			if err != nil {
				return nil, fmt.Errorf("invalid range: %s", part)
			}
		}
		if lo < 1 || hi < lo || hi > limit {
			return nil, fmt.Errorf("selection out of range: %s", part)
		}
		for i := lo; i <= hi; i++ {
			if !seen[i] {
				seen[i] = true
				out = append(out, i-1)
			}
		}
	}
	return out, nil
}

var terminalID = regexp.MustCompile(`(?i)^[a-f0-9]{12}\s*\|\s*`)

func terminalBookName(b core.BookDetail) string {
	a, t := strings.TrimSpace(b.Author), strings.TrimSpace(b.Title)
	name := strings.Trim(strings.Join([]string{a, t}, " - "), " ")
	if a == "" {
		name = t
	}
	if t == "" {
		name = a
	}
	if strings.EqualFold(b.Server, "artemis_serv") {
		name = terminalID.ReplaceAllString(name, "")
	}
	return name
}
