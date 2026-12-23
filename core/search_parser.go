package core

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// List of file extensions that I've encountered.
// Some of them aren't eBooks, but they were returned
// in previous search results.
var fileTypes = [...]string{
	"epub",
	"mobi",
	"azw3",
	"html",
	"rtf",
	"pdf",
	"cdr",
	"lit",
	"cbr",
	"doc",
	"htm",
	"jpg",
	"txt",
	"rar", // Compressed extensions should always be last 2 items
	"zip",
}

// BookDetail contains the details of a single Book found on the IRC server
type BookDetail struct {
	Server string `json:"server"`
	Author string `json:"author"`
	Title  string `json:"title"`
	Format string `json:"format"`
	Size   string `json:"size"`
	Full   string `json:"full"`
}

type ParseError struct {
	Line  string `json:"line"`
	Error error  `json:"error"`
}

func (p *ParseError) MarshalJSON() ([]byte, error) {
	item := struct {
		Line  string `json:"line"`
		Error string `json:"error"`
	}{
		Line:  p.Line,
		Error: p.Error.Error(),
	}
	return json.Marshal(item)
}

func (p ParseError) String() string {
	return fmt.Sprintf("Error: %s. Line: %s.", p.Error, p.Line)
}

// ParseSearchFile converts a single search file into an array of BookDetail
func ParseSearchFile(filePath string) ([]BookDetail, []ParseError, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	books, errs := ParseSearchV2(file)
	return books, errs, nil
}

func ParseSearch(reader io.Reader) ([]BookDetail, []ParseError) {
	var books []BookDetail
	var parseErrors []ParseError

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "!") {
			dat, err := parseLine(line)
			if err != nil {
				parseErrors = append(parseErrors, ParseError{Line: line, Error: err})
			} else {
				books = append(books, dat)
			}
		}
	}

	sort.Slice(books, func(i, j int) bool { return books[i].Server < books[j].Server })

	return books, parseErrors
}

// Parse line extracts data from a single line
func parseLine(line string) (BookDetail, error) {

	//First check if it follows the correct format. Some servers don't include file info...
	if !strings.Contains(line, "::INFO::") {
		return BookDetail{}, errors.New("invalid line format. ::INFO:: not found")
	}

	var book BookDetail
	book.Full = line[:strings.Index(line, " ::INFO:: ")]
	var tmp int

	// Get Server
	if tmp = strings.Index(line, " "); tmp == -1 {
		return BookDetail{}, errors.New("could not parse server")
	}
	book.Server = line[1:tmp] // Skip the "!"
	line = line[tmp+1:]

	// Get the Author
	if tmp = strings.Index(line, " - "); tmp == -1 {
		return BookDetail{}, errors.New("could not parse author")
	}
	book.Author = line[:tmp]
	line = line[tmp+len(" - "):]

	// Get the Title
	for _, ext := range fileTypes { //Loop through each possible file extension we've got on record
		tmp = strings.Index(line, "."+ext) // check if it contains our extension
		if tmp == -1 {
			continue
		}
		book.Format = ext
		if ext == "rar" || ext == "zip" { // If the extension is .rar or .zip the actual format is contained in ()
			for _, ext2 := range fileTypes[:len(fileTypes)-2] { // Range over the eBook formats (exclude archives)
				if strings.Contains(line[:tmp], ext2) {
					book.Format = ext2
				}
			}
		}
		book.Title = line[:tmp]
		line = line[tmp+len(ext)+1:]
	}

	if book.Title == "" { // Got through the entire loop without finding a single match
		return BookDetail{}, errors.New("could not parse title")
	}

	// Get the Size
	if tmp = strings.Index(line, "::INFO:: "); tmp == -1 {
		return BookDetail{}, errors.New("could not parse size")
	}

	line = strings.TrimSpace(line)
	splits := strings.Split(line, " ")

	if len(splits) >= 2 {
		book.Size = splits[1]
	}

	return book, nil
}

func ParseSearchV2(reader io.Reader) ([]BookDetail, []ParseError) {
	books := make([]BookDetail, 0)
	parseErrors := make([]ParseError, 0)

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "!") {
			dat, err := parseLineV2(line)
			if err != nil {
				parseErrors = append(parseErrors, ParseError{Line: line, Error: err})
			} else {
				books = append(books, dat)
			}
		}
	}

	sort.Slice(books, func(i, j int) bool { return books[i].Server < books[j].Server })

	return books, parseErrors
}

var catalogueSize = regexp.MustCompile(
	`(?i)^\d+(?:\.\d+)?\s*(?:[KMGT]i?B|B)\b`)

var cataloguePrefix = regexp.MustCompile(
	`(?i)^%[a-f0-9]+%\s+`)

var catalogueArchive = regexp.MustCompile(
	`(?i)(?:[.(\s])(epub|mobi|azw3|azw|pdf|fb2|rtf|txt|html|lit)\)?$`)

func parseLineV2(line string) (BookDetail, error) {
	line = strings.TrimSpace(line)

	if !strings.HasPrefix(line, "!") {
		return BookDetail{}, errors.New("invalid record prefix")
	}

	full := line
	size := "N/A"

	if i := strings.LastIndex(line, "::INFO::"); i >= 0 {
		full = strings.TrimSpace(line[:i])
		info := strings.TrimSpace(line[i+len("::INFO::"):])

		if value := catalogueSize.FindString(info); value != "" {
			size = value
		}
	}

	split := strings.IndexAny(full, " \t")

	if split <= 1 {
		return BookDetail{}, errors.New("missing provider")
	}

	server := full[1:split]
	filename := strings.TrimSpace(full[split:])

	dot := strings.LastIndex(filename, ".")

	if dot <= 0 || dot == len(filename)-1 {
		return BookDetail{}, errors.New("unknown file format")
	}

	format := strings.ToLower(filename[dot+1:])
	stem := strings.TrimSpace(filename[:dot])

	supported := map[string]bool{
		"epub": true, "mobi": true,
		"azw": true, "azw3": true,
		"pdf": true, "fb2": true,
		"rtf": true, "txt": true,
		"html": true, "htm": true,
		"lit": true, "doc": true,
		"docx": true, "odt": true,
		"cbr": true, "cbz": true,
		"cdr": true, "jpg": true,
		"png": true, "zip": true,
		"rar": true, "7z": true,
		"m4b": true, "mp3": true,
		"djvu": true,
	}

	if !supported[format] {
		return BookDetail{}, errors.New("unknown file format")
	}

	if format == "zip" || format == "rar" || format == "7z" {
		match := catalogueArchive.FindStringSubmatch(stem)

		if len(match) > 1 {
			format = strings.ToLower(match[1])
		}
	}

	stem = cataloguePrefix.ReplaceAllString(stem, "")

	author := ""
	title := stem

	if a, t, ok := strings.Cut(stem, " - "); ok {
		author = strings.TrimSpace(a)
		title = strings.TrimSpace(t)
	}

	if title == "" {
		return BookDetail{}, errors.New("empty title")
	}

	return BookDetail{
		Server: server,
		Author: author,
		Title:  title,
		Format: format,
		Size:   size,
		Full:   full,
	}, nil
}
