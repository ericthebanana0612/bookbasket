package cli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type transferRecord struct {
	At         time.Time `json:"at"`
	Identifier string    `json:"identifier"`
	File       string    `json:"file,omitempty"`
	Status     string    `json:"status"`
}

func transferHistory(path string, record transferRecord) error {
	var records []transferRecord
	b, err := os.ReadFile(path)
	if err == nil {
		if err = json.Unmarshal(b, &records); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return saveTerminalJSON(path, append(records, record))
}

func fileDigest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), e
}

// Commit a verified staged EPUB without overwriting an existing file.
func commitTransfer(src, dir string) (string, error) {
	if !strings.EqualFold(filepath.Ext(src), ".epub") {
		return "", fmt.Errorf("expected EPUB")
	}
	status := inspectEPUB(src)
	if strings.HasPrefix(status, "FAIL") {
		return "", fmt.Errorf("%s", status)
	}
	fmt.Println(status)
	digest, e := fileDigest(src)
	if e != nil {
		return "", e
	}
	records, e := scanLibrary(dir)
	if e != nil {
		return "", e
	}
	for _, r := range records {
		if r.SHA256 == digest {
			return r.Name, nil
		}
	}
	name := cleanLocalName(filepath.Base(src))
	dst := filepath.Join(dir, name)
	in, e := os.Open(src)
	if e != nil {
		return "", e
	}
	defer in.Close()
	out, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		if !ok {
			os.Remove(dst)
		}
	}()
	_, e = io.Copy(out, in)
	if e == nil {
		e = out.Sync()
	}
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return "", e
	}
	ok = true
	return name, nil
}

func runPermittedTransfer(ctx context.Context, config Config, identifier string) (string, error) {
	if !strings.HasPrefix(identifier, "!") || strings.ContainsAny(identifier, "\r\n") {
		return "", fmt.Errorf("invalid identifier")
	}
	stage, e := os.MkdirTemp("", "bookbasket-transfer-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	executable, e := os.Executable()
	if e != nil {
		return "", e
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	nick := config.UserName
	if len(nick) > 29 {
		nick = nick[:29]
	}
	nick += "q"
	if config.UserName == "" {
		nick = fmt.Sprintf("obq%d", time.Now().Unix()%1000000)
	}
	cmd := exec.CommandContext(ctx, executable, "cli", "download", "--name", nick, "--server", config.Server, fmt.Sprintf("--tls=%t", config.EnableTLS), "--dir", stage, "--", identifier)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e = cmd.Run(); e != nil {
		return "", e
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	entries, e := os.ReadDir(stage)
	if e != nil {
		return "", e
	}
	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".epub") {
			files = append(files, filepath.Join(stage, entry.Name()))
		}
	}
	if len(files) != 1 {
		return "", fmt.Errorf("expected one EPUB, found %d", len(files))
	}
	return commitTransfer(files[0], config.Dir)
}
