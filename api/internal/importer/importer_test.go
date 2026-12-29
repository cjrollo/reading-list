package importer

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/cjrollo/reading-list/api/internal/library"
)

type found struct{ title, author string }

func TestParseLine(t *testing.T) {
	tests := []struct {
		line string
		want []found
	}{
		// List items
		{"1. The Left Hand of Darkness by Ursula K. Le Guin", []found{{"The Left Hand of Darkness", "Ursula K. Le Guin"}}},
		{"2) Piranesi - Susanna Clarke", []found{{"Piranesi", "Susanna Clarke"}}},
		{"- Pachinko — Min Jin Lee", []found{{"Pachinko", "Min Jin Lee"}}},
		{"• Gaudy Night", []found{{"Gaudy Night", ""}}},
		{"* **Middlemarch** by George Eliot (1871)", []found{{"Middlemarch", "George Eliot"}}},
		{"3. Dune (1965) by Frank Herbert, a classic for a reason", []found{{"Dune", "Frank Herbert"}}},
		{"- Beloved by Toni Morrison. It stayed with me for years.", []found{{"Beloved", "Toni Morrison"}}},
		{"- Good Omens by Neil Gaiman and Terry Pratchett", []found{{"Good Omens", "Neil Gaiman and Terry Pratchett"}}},
		{"- The Second Sex by Simone de Beauvoir", []found{{"The Second Sex", "Simone de Beauvoir"}}},
		{"- The Fire Next Time – short, but it hits hard", []found{{"The Fire Next Time", ""}}},
		{"- Stand by Me by Stephen King", []found{{"Stand by Me", "Stephen King"}}},
		{"5. “Kindred” by Octavia E. Butler", []found{{"Kindred", "Octavia E. Butler"}}},
		{"#4 The Overstory by Richard Powers", []found{{"The Overstory", "Richard Powers"}}},
		// Outside a list
		{"The Power Broker by Robert Caro", []found{{"The Power Broker", "Robert Caro"}}},
		{"I loved \"Station Eleven\" by Emily St. John Mandel, and “Severance” by Ling Ma.",
			[]found{{"Station Eleven", "Emily St. John Mandel"}, {"Severance", "Ling Ma"}}},
		// Lists and tables with bars
		{"January | Thérèse Raquin by Émile Zola | A dark story, told by a friend", []found{{"Thérèse Raquin", "Émile Zola"}}},
		{"* **April** | ***The Moon and Sixpence*** by W. Somerset Maugham | A stockbroker leaves.", []found{{"The Moon and Sixpence", "W. Somerset Maugham"}}},
		{"| Kindred | Octavia E. Butler |", []found{{"Kindred", "Octavia E. Butler"}}},
		{"Week 3 | Gaudy Night", []found{{"Gaudy Night", ""}}},
		{"| 1984 | George Orwell |", []found{{"1984", "George Orwell"}}},
		{"| Title | Author |", nil},
		{"| --- | --- |", nil},
		{"Home | About Us", nil},
		// Not books
		{"Here is what I read this summer:", nil},
		{"I was moved by this more than I expected", nil},
		{"My summer was made better by Italian ice cream", nil},
		{"She called it \"a triumph\" and I agree.", nil},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			var got []found
			for _, i := range parseLine(tt.line) {
				got = append(got, found{i.Title, i.Author})
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q; want %q", got, tt.want)
			}
		})
	}
}

func TestParseText(t *testing.T) {
	res, err := Parse("", "Summer reading\r\n\r\n1. Piranesi by Susanna Clarke\r\nhttps://example.com\r\n#books #reading\r\n2. Dune by Frank Herbert\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 2 || res.Items[0].Line != 3 || res.Items[1].Line != 6 || res.Items[1].Author != "Frank Herbert" {
		t.Errorf("items: %+v", res.Items)
	}
	if !reflect.DeepEqual(res.Ignored, []string{"Summer reading"}) {
		t.Errorf("ignored: %q", res.Ignored)
	}
}

func TestParseTextKeepsDescriptions(t *testing.T) {
	res, err := Parse("", "May | Kindred by Octavia E. Butler | A woman is pulled back in time.")
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{{Line: 1, Title: "Kindred", Author: "Octavia E. Butler", Notes: "A woman is pulled back in time."}}
	if !reflect.DeepEqual(res.Items, want) {
		t.Errorf("got %+v; want %+v", res.Items, want)
	}
}

func TestParseCSV(t *testing.T) {
	const file = "\ufeffTitle,Author,ISBN,Source,Link,Notes\r\n" +
		"\"Thinking, Fast and Slow\",Daniel Kahneman,978-0-374-27563-1,Reading list from XYZ,xyz.example/list,\"Dense, but \"\"worth it\"\"\"\r\n" +
		"Piranesi,,123,,,\r\n" +
		",Nobody,,,,\r\n"
	res, err := Parse("list.csv", file)
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{
		{Line: 2, Title: "Thinking, Fast and Slow", Author: "Daniel Kahneman", ISBN: "9780374275631", Source: "Reading list from XYZ", Link: "https://xyz.example/list", Notes: `Dense, but "worth it"`},
		{Line: 3, Title: "Piranesi"}, // an ISBN with a wrong check digit is dropped
	}
	if !reflect.DeepEqual(res.Items, want) {
		t.Errorf("got %+v", res.Items)
	}
	if len(res.Ignored) != 1 {
		t.Errorf("ignored: %q", res.Ignored)
	}
	// Pasted CSV has no file name.
	if res, err := Parse("", "title,author\nDune,Frank Herbert"); err != nil || len(res.Items) != 1 || res.Items[0].Author != "Frank Herbert" {
		t.Errorf("pasted CSV: %+v, %v", res, err)
	}
}

func TestParseRejects(t *testing.T) {
	for name, in := range map[string][2]string{
		"no title column": {"a.csv", "name,writer\nDune,Frank Herbert"},
		"empty CSV":       {"a.csv", ""},
		"a picture":       {"a.txt", "\x89PNG\r\n\x1a\n\x00\x00"},
		"a bad link":      {"a.csv", "title,link\nDune,javascript:alert(1)"},
		"too many":        {"a.csv", "title\n" + strings.Repeat("Dune\n", MaxItems+1)},
	} {
		var inv *library.InvalidError
		if _, err := Parse(in[0], in[1]); !errors.As(err, &inv) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
