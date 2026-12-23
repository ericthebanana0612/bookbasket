package core

import "testing"

func TestCatalogueRegression(t *testing.T) {
	cases := []struct {
		line   string
		format string
		size   string
	}{
		{
			"!Example Jane Austen - Emma.EPUB ::INFO:: 500 KB",
			"epub", "500 KB",
		},
		{
			"!Example Emma.epub",
			"epub", "N/A",
		},
		{
			"!Example Jane Austen - Emma.fb2",
			"fb2", "N/A",
		},
		{
			"!Example Jane Austen - Emma.epub.RAR",
			"epub", "N/A",
		},
		{
			"!Example Jane Austen - Emma (EPUB).zip",
			"epub", "N/A",
		},
		{
			"!Example Jane Austen - Emma.pdf ::INFO:: 1.2 MiB",
			"pdf", "1.2 MiB",
		},
	}

	for _, c := range cases {
		book, err := parseLineV2(c.line)

		if err != nil {
			t.Errorf("%s: %v", c.line, err)
			continue
		}

		if book.Format != c.format || book.Size != c.size {
			t.Errorf("Unexpected metadata: %+v", book)
		}
	}
}

func TestMalformedCatalogue(t *testing.T) {
	for _, line := range []string{
		"", "!", "!Example", "!Example .epub",
		"!Example Unknown.invalid",
	} {
		if _, err := parseLineV2(line); err == nil {
			t.Errorf("Expected rejection: %q", line)
		}
	}
}
