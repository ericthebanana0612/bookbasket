package cli

import (
	"github.com/ericthebanana0612/bookbasket/core"
	"testing"
)

func TestTerminalDisplay(t *testing.T) {
	b := core.BookDetail{Server: "artemis_serv", Author: "032ae2b4fb2c | Pride and Prejudice", Title: "Jane Austen"}
	if got := terminalBookName(b); got != "Pride and Prejudice - Jane Austen" {
		t.Fatal(got)
	}
}
