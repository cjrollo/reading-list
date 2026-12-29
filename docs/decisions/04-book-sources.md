# 4. Open Library first, others by key

**Decision:** ask Open Library first. Ask Google Books, and then ISBNdb, only when their keys are set and something is still missing.

| Source | Cost | Verdict |
| --- | --- | --- |
| Open Library | Free, no key | First. Knows when a book first appeared, which the others don't. Publishers and covers can be missing. |
| Google Books | Needs a key from a Google Cloud account | Fills gaps |
| ISBNdb | $14.99 a month in December 2026 | Built in, but off unless the other two prove insufficient |
| Amazon | Reportedly needs an approved affiliate account with recent sales | Not used. The app links to a search there. |
| Powell's, ThriftBooks | No official public API was found | Not used. The app links to a search there. |

**Works and editions.** A work has a first publication date, and each edition has its own publisher and ISBN. The app keeps them apart, and asks Open Library for an edition with an ISBN, because its default choice often has none.

**Genres.** Sources give up to hundreds of loose subjects for a book. The app counts which of about 25 genres they point to and keeps at most three. This is a guess, and easy to correct.

**What would change this:** too many books still missing details with Google Books on, as the app's **Missing details** page shows. That is when to try ISBNdb.
