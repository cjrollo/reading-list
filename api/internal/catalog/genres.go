package catalog

import (
	"cmp"
	"slices"
	"strings"
)

// Sources describe books with hundreds of loosely worded subjects. This table
// maps them to a short list of genres. A subject counts towards a genre when it
// contains one of the genre's phrases.
var genreTable = []struct {
	name    string
	phrases []string
	factual bool // never given to a novel
}{
	{"Science Fiction", []string{"science fiction", "sci-fi", "dystopia", "space opera", "cyberpunk"}, false},
	{"Fantasy", []string{"fantasy", "magic realism", "wizards", "dragons"}, false},
	{"Mystery & Crime", []string{"mystery", "detective", "crime fiction", "murder", "police procedural"}, false},
	{"Thriller", []string{"thriller", "suspense", "spy stories", "espionage"}, false},
	{"Romance", []string{"romance", "love stories"}, false},
	{"Horror", []string{"horror", "ghost stories", "vampires"}, false},
	{"Historical Fiction", []string{"historical fiction", "fiction, historical", "fiction, war"}, false},
	{"General Fiction", []string{"literary fiction", "fiction, general", "fiction, literary", "psychological fiction",
		"domestic fiction", "fiction, family life", "humorous fiction"}, false},
	{"Young Adult", []string{"young adult"}, false},
	{"Children's", []string{"juvenile", "children's"}, false},
	{"Graphic Novels", []string{"graphic novel", "comic books", "manga"}, false},
	{"Poetry", []string{"poetry", "poems"}, false},
	{"Drama", []string{"drama", "plays"}, false},
	{"Essays", []string{"essays"}, true},
	{"Biography & Memoir", []string{"biography", "autobiography", "memoir", "diaries"}, true},
	{"History", []string{"history", "world war", "civilization"}, true},
	{"Science & Nature", []string{"science", "nature", "physics", "biology", "evolution", "mathematics", "ecology",
		"astronomy", "climat", "medicine"}, true},
	{"Technology", []string{"technology", "computer", "programming", "software", "engineering", "artificial intelligence"}, true},
	{"Politics & Society", []string{"politic", "social science", "sociology", "government", "race relations",
		"feminism", "economic", "current affairs"}, true},
	{"Business", []string{"business", "management", "leadership", "entrepreneur", "marketing", "finance", "investing"}, true},
	{"Philosophy & Religion", []string{"philosophy", "religion", "ethics", "christianity", "buddhis", "islam", "judaism", "spiritual"}, true},
	{"Psychology & Self-Help", []string{"psychology", "self-help", "habit", "conduct of life", "happiness", "mental health"}, true},
	{"Art & Design", []string{"art", "design", "architecture", "photography", "music"}, true},
	{"Food & Cooking", []string{"cooking", "cookbook", "cookery", "food"}, true},
	{"Travel", []string{"travel", "voyages", "guidebooks"}, true},
}

// DefaultGenres are the genres every user starts with.
func DefaultGenres() []string {
	names := make([]string, len(genreTable))
	for i, g := range genreTable {
		names[i] = g.name
	}
	return names
}

// GenresFor picks up to three genres from a source's subjects: the one that
// most subjects point to, and any others with more than half as many.
func GenresFor(subjects []string) []string {
	score := make([]int, len(genreTable))
	fiction := false
	for _, s := range subjects {
		s = strings.ToLower(s)
		if g, ok := strings.CutPrefix(s, "genre:"); ok {
			s = g
		} else if strings.ContainsAny(s, ":=") {
			continue // bookkeeping, such as "award:hugo_award=novel"
		}
		if hasWord(s, "fiction") && !strings.Contains(s, "criticism") {
			fiction = true
		}
		for i, g := range genreTable {
			if slices.ContainsFunc(g.phrases, func(p string) bool { return hasWord(s, p) }) {
				score[i]++
			}
		}
	}
	if fiction {
		// A novel about a war isn't a history book, and science fiction isn't science.
		for i, g := range genreTable {
			if g.factual {
				score[i] = 0
			}
		}
	}
	top := slices.Max(score)
	if top == 0 {
		if fiction {
			return []string{"General Fiction"}
		}
		return []string{}
	}
	var order []int
	for i := range genreTable {
		if score[i]*2 > top {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(score[b], score[a]) })
	out := make([]string, 0, 3)
	for _, i := range order[:min(3, len(order))] {
		out = append(out, genreTable[i].name)
	}
	return out
}

// hasWord reports whether text contains phrase at the start of a word, so that
// "art" matches "art history" but not "hearts" or "department".
func hasWord(text, phrase string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], phrase)
		if i < 0 {
			return false
		}
		i += from
		boundary := i == 0 || strings.ContainsRune(" ,-(/&;", rune(text[i-1]))
		if boundary && (len(phrase) > 4 || i+len(phrase) == len(text) || !isLetter(text[i+len(phrase)])) {
			return true
		}
		from = i + 1
	}
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' }
