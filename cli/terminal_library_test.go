package cli

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTerminalLibrary(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "test.epub")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("application/epub+zip\n"))
	w, e = z.Create("META-INF/container.xml")
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("<container/>"))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	f.Close()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(d, "copy.epub"), b, 0600); e != nil {
		t.Fatal(e)
	}
	r, e := scanLibrary(d)
	if e != nil || len(r) != 2 {
		t.Fatalf("%v %v", r, e)
	}
	if !strings.Contains(r[0].Status, "WARN") || !strings.Contains(r[1].Status, "duplicate") {
		t.Fatal(r)
	}
}
