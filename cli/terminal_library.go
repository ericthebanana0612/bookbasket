package cli

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type libraryRecord struct {
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	SHA256   string    `json:"sha256"`
	Status   string    `json:"status"`
	Modified time.Time `json:"modified"`
}

func inspectEPUB(path string) string {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "FAIL: invalid ZIP"
	}
	defer z.Close()
	mime, container := false, false
	warning := false
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			return "FAIL: unreadable entry"
		}
		if f.Name == "mimetype" {
			b, e := io.ReadAll(io.LimitReader(r, 1025))
			err = e
			mime = strings.TrimSpace(string(b)) == "application/epub+zip"
			warning = string(b) != "application/epub+zip" || f.Method != zip.Store
		} else {
			_, err = io.Copy(io.Discard, r)
		}
		r.Close()
		if err != nil {
			return "FAIL: damaged entry"
		}
		if f.Name == "META-INF/container.xml" {
			container = true
		}
	}
	if !mime || !container {
		return "FAIL: missing EPUB structure"
	}
	if warning {
		return "WARN: nonstandard mimetype"
	}
	return "PASS: basic integrity"
}

func scanLibrary(dir string) ([]libraryRecord, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	records := []libraryRecord{}
	seen := map[string]string{}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".epub", ".mobi", ".azw", ".azw3", ".pdf", ".fb2":
		default:
			continue
		}
		p := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return nil, err
		}
		hash := fmt.Sprintf("%x", h.Sum(nil))
		status := "Not validated"
		if strings.EqualFold(filepath.Ext(p), ".epub") {
			status = inspectEPUB(p)
		}
		if old, ok := seen[hash]; ok {
			status += "; duplicate of " + old
		} else {
			seen[hash] = e.Name()
		}
		records = append(records, libraryRecord{e.Name(), info.Size(), hash, status, info.ModTime()})
	}
	return records, nil
}
