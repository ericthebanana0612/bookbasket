package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTerminalSelection(t *testing.T) {
	got, err := terminalSelection("1,3-5,3", 5)
	if err != nil || !reflect.DeepEqual(got, []int{0, 2, 3, 4}) {
		t.Fatal(got, err)
	}
	for _, s := range []string{"", "0", "6", "4-2", "1,x"} {
		if _, err := terminalSelection(s, 5); err == nil {
			t.Fatal(s)
		}
	}
}
func TestTerminalSave(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state", "test.json")
	if err := saveTerminalJSON(p, []int{1}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || len(b) == 0 {
		t.Fatal(err)
	}
}
