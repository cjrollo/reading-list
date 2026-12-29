// Package importer reads books out of an uploaded file or pasted text. It only
// finds titles and authors; looking the books up comes later.
package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cjrollo/reading-list/api/internal/library"
)

// MaxItems is the most books one import can hold.
const MaxItems = 200

// Item is one book found in the input. Line is where it was found, from 1.
type Item struct {
	Line   int    `json:"line"`
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Source string `json:"source"`
	Link   string `json:"link"`
	Notes  string `json:"notes"`
}

// Result is everything found, and the lines that didn't look like a book, so
// the user can see what was left out.
type Result struct {
	Items   []Item   `json:"items"`
	Ignored []string `json:"ignored"`
}

func invalid(message string) error { return &library.InvalidError{Message: message} }

// Parse reads a CSV when the file name or the first line says it is one, and
// anything else as plain text.
func Parse(filename, content string) (Result, error) {
	content = strings.TrimPrefix(content, "\ufeff")
	if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return Result{}, invalid("This doesn't look like a text or CSV file.")
	}
	res := Result{Items: []Item{}, Ignored: []string{}}
	var err error
	if strings.HasSuffix(strings.ToLower(filename), ".csv") || looksLikeCSV(content) {
		err = parseCSV(content, &res)
	} else {
		parseText(content, &res)
	}
	if err != nil {
		return Result{}, err
	}
	if len(res.Items) > MaxItems {
		return Result{}, invalid("An import can hold at most 200 books. Please split it into smaller parts.")
	}
	return res, nil
}

// csvColumns maps the headings people use to the fields they mean.
var csvColumns = map[string]string{
	"title": "title", "book": "title", "book title": "title",
	"author": "author", "authors": "author",
	"isbn": "isbn", "isbn13": "isbn", "isbn-13": "isbn",
	"source": "source", "recommended by": "source",
	"link": "link", "source link": "link", "url": "link",
	"notes": "notes", "note": "notes",
}

func looksLikeCSV(content string) bool {
	line, _, _ := strings.Cut(content, "\n")
	headings := strings.Split(line, ",")
	return len(headings) > 1 && slices.ContainsFunc(headings, func(h string) bool { return heading(h) == "title" })
}

func heading(h string) string { return csvColumns[strings.ToLower(strings.Trim(h, " \"\r\t"))] }

func parseCSV(content string, res *Result) error {
	r := csv.NewReader(strings.NewReader(content))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return invalid("The file is empty.")
	}
	if err != nil {
		return invalid("The CSV file couldn't be read. Check that every quotation mark is closed.")
	}
	column := map[string]int{}
	for i, h := range header {
		if name := heading(h); name != "" {
			if _, taken := column[name]; !taken {
				column[name] = i
			}
		}
	}
	if _, ok := column["title"]; !ok {
		return invalid("The CSV file needs a heading row with a \"title\" column.")
	}
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return invalid("The CSV file couldn't be read. Check that every quotation mark is closed.")
		}
		field := func(name string) string {
			if i, ok := column[name]; ok && i < len(record) {
				return strings.TrimSpace(record[i])
			}
			return ""
		}
		line, _ := r.FieldPos(0)
		item := Item{Line: line, Title: field("title"), Author: field("author"), ISBN: library.NormalizeISBN(field("isbn")),
			Source: field("source"), Notes: field("notes")}
		if item.Title == "" {
			if text := strings.Trim(strings.Join(record, " "), " "); text != "" {
				res.Ignored = append(res.Ignored, text)
			}
			continue
		}
		link, err := library.CleanLink(field("link"))
		if err != nil {
			return invalid(fmt.Sprintf("Line %d of the file has a link that isn't a web address: %.80q.", line, field("link")))
		}
		item.Link = link
		res.Items = append(res.Items, item)
	}
}

var (
	bullet = regexp.MustCompile(`^\s*(?:[-*•·▪◦‣–—✅📚📖👉]\x{FE0F}?|#?\d{1,3}[.):]|#\d{1,3}\b)\s*`)
	quoted = regexp.MustCompile(`[“"]([^“”"]{2,150})[”"]`)
	byline = regexp.MustCompile(`(?i)^[,.]?\s*(?:\(\d{4}\)\s*)?(?:by|—|–|-)\s+(.+)$`)
	dash   = regexp.MustCompile(`\s+[—–-]\s+|\s*—\s*`)
	aYear  = regexp.MustCompile(`\s*\(\d{4}\)\s*$`)
	// What a list puts before a title in "January | Title by Author | About it".
	label = regexp.MustCompile(`(?i)^(?:(?:jan|feb|mar|apr|may|june?|july?|aug|sept?|oct|nov|dec)[a-z]*\.?(?:\s+\d{1,4})?|(?:week|month|day|book|no\.?|#)\s*\d{1,3}|\d{1,2})$`)
	marks = regexp.MustCompile(`[*_]{1,3}`) // Markdown bold and italics
)

func parseText(content string, res *Result) {
	for i, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "http") || (strings.HasPrefix(line, "#") && !bullet.MatchString(line)) {
			continue // blank lines, links and hashtags are never worth reporting
		}
		found := parseLine(line)
		if len(found) == 0 {
			res.Ignored = append(res.Ignored, line)
			continue
		}
		for _, item := range found {
			item.Line = i + 1
			res.Items = append(res.Items, item)
		}
	}
}

// parseLine finds the books on one line. In order, it tries quoted titles,
// "Title by Author", and then, only for lines in a list, "Title - Author" and
// a title alone. Outside a list those last two would pick up ordinary sentences.
func parseLine(line string) []Item {
	listed := bullet.MatchString(line)
	line = bullet.ReplaceAllString(line, "")
	line = strings.TrimSpace(marks.ReplaceAllString(line, ""))

	if strings.Contains(line, "|") {
		if item, ok := parsePiped(line, listed); ok {
			return []Item{item}
		}
	}
	if items := quotedTitles(line, listed); len(items) > 0 {
		return items
	}
	if title, author, ok := splitBy(line); ok && (listed || looksLikeTitle(title)) {
		return []Item{{Title: title, Author: author}}
	}
	if !listed {
		return nil
	}
	if parts := dash.Split(line, 2); len(parts) == 2 {
		if author := leadingName(parts[1]); author != "" {
			return []Item{{Title: cleanTitle(parts[0]), Author: author}}
		}
		// What follows the dash is a comment, not an author.
		line = parts[0]
	}
	if title := cleanTitle(line); title != "" && len(strings.Fields(title)) <= 15 {
		return []Item{{Title: title}}
	}
	return nil
}

// parsePiped reads "January | Title by Author | About it" and table rows such as
// "| Title | Author |". What follows the author becomes the notes.
func parsePiped(line string, listed bool) (Item, bool) {
	listed = listed || strings.HasPrefix(line, "|")
	var parts []string
	for _, p := range strings.Split(line, "|") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) > 1 && label.MatchString(parts[0]) {
		parts, listed = parts[1:], true
	}
	if len(parts) == 0 || heading(parts[0]) != "" { // a table's heading row
		return Item{}, false
	}
	var item Item
	rest := parts[1:]
	if title, author, ok := splitBy(parts[0]); ok {
		item = Item{Title: title, Author: author}
	} else if len(rest) > 0 && leadingName(rest[0]) == rest[0] {
		item = Item{Title: cleanTitle(parts[0]), Author: rest[0]}
		rest = rest[1:]
	} else {
		item = Item{Title: cleanTitle(parts[0])}
	}
	if item.Title == "" || !looksLikeTitle(item.Title) && (!listed || item.Author == "") || !listed && (item.Author == "" || len(rest) == len(parts)-2) {
		return Item{}, false // such as a page's menu: "Home | About Us"
	}
	item.Notes = strings.Join(rest, " | ")
	return item, true
}

// quotedTitles finds “Title” by Author. A quoted phrase with no author counts
// only at the start of a list item, since prose quotes many other things.
func quotedTitles(line string, listed bool) []Item {
	var items []Item
	for _, m := range quoted.FindAllStringSubmatchIndex(line, -1) {
		item := Item{Title: cleanTitle(line[m[2]:m[3]])}
		if b := byline.FindStringSubmatch(line[m[1]:]); b != nil {
			item.Author = leadingName(b[1])
		}
		if item.Title != "" && (item.Author != "" || listed && m[0] == 0) {
			items = append(items, item)
		}
	}
	return items
}

// splitBy splits "Title by Author" at the last "by" that a name follows.
func splitBy(line string) (title, author string, ok bool) {
	lower := strings.ToLower(line)
	if len(lower) != len(line) { // a rare letter changed size; positions wouldn't match
		lower = line
	}
	for end := len(lower); ; {
		i := strings.LastIndex(lower[:end], " by ")
		if i < 0 {
			return "", "", false
		}
		title, author = cleanTitle(line[:i]), leadingName(line[i+4:])
		if title != "" && author != "" {
			return title, author, true
		}
		end = i
	}
}

func cleanTitle(s string) string {
	s = strings.TrimSpace(aYear.ReplaceAllString(s, ""))
	return strings.Trim(s, " ,;:“”\"'‘’\t")
}

// looksLikeTitle tells a title from the start of a sentence, for lines that
// aren't in a list: most of its longer words are capitalised.
func looksLikeTitle(s string) bool {
	words := strings.Fields(s)
	if len(words) == 0 || len(words) > 15 || strings.Contains(s, ". ") || !startsUpper(words[0]) {
		return false
	}
	long, capitalised := 0, 0
	for _, w := range words {
		if utf8.RuneCountInString(w) > 3 {
			long++
			if startsUpper(w) {
				capitalised++
			}
		}
	}
	return capitalised*3 >= long*2
}

var particles = []string{"de", "da", "del", "della", "di", "du", "la", "le", "van", "von", "den", "der", "ter", "bin", "ibn", "al", "el", "y", "dos", "e"}

var abbreviations = []string{"Jr", "Sr", "Dr", "St", "Mr", "Mrs", "Ms", "Prof"}

// leadingName returns the names at the start of s, such as "Ursula K. Le Guin"
// or "Neil Gaiman and Terry Pratchett", or "" when s doesn't start with one.
func leadingName(s string) string {
	words := strings.Fields(s)
	var name []string
	for i := 0; i < len(words) && len(name) < 12; i++ {
		w := words[i]
		bare := strings.TrimRight(w, ",;:!?)”\"")
		joins := bare == "and" || bare == "&" || bare == "with"
		if joins || slices.Contains(particles, bare) {
			if len(name) == 0 && joins || i+1 == len(words) || !startsUpper(words[i+1]) && !slices.Contains(particles, words[i+1]) {
				break
			}
			name = append(name, bare)
			continue
		}
		if !startsUpper(bare) {
			break
		}
		stop := bare != w && !(strings.HasSuffix(w, ",") && listContinues(words[i+1:]))
		// A full stop ends the name unless it follows an initial, "Jr." or "Dr.".
		if n := strings.TrimSuffix(bare, "."); n != bare {
			if utf8.RuneCountInString(n) > 1 && !strings.Contains(n, ".") && !slices.Contains(abbreviations, n) {
				bare, stop = n, true
			}
		}
		if bare != w && !stop {
			bare = w // keep the comma between co-authors
		}
		name = append(name, bare)
		if stop {
			break
		}
	}
	for len(name) > 0 && !startsUpper(name[len(name)-1]) {
		name = name[:len(name)-1]
	}
	return strings.Join(name, " ")
}

// listContinues reports whether the words after a comma look like more authors,
// as in "Abby Smith, Bo Lee, and Cy Young".
func listContinues(rest []string) bool {
	if len(rest) > 0 && (rest[0] == "and" || rest[0] == "&") {
		rest = rest[1:]
	}
	for i, w := range rest {
		if w == "and" || w == "&" {
			return i >= 2
		}
		if !startsUpper(w) || i > 4 {
			return false
		}
	}
	return len(rest) >= 2
}

func startsUpper(w string) bool {
	r, _ := utf8.DecodeRuneInString(strings.TrimLeft(w, "“\"'‘("))
	return unicode.IsUpper(r) || unicode.IsLetter(r) && !unicode.IsLower(r) // scripts without case, such as Japanese
}
