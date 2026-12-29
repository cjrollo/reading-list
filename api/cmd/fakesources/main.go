// Command fakesources stands in for Open Library while the whole-app tests run,
// so that they need no internet and always see the same books.
package main

import (
	"log"
	"net/http"

	"github.com/cjrollo/reading-list/api/internal/catalog/catalogtest"
)

func main() {
	log.Fatal(http.ListenAndServe(":8081", catalogtest.OpenLibrary()))
}
