# API reference

<!-- Generated from api/openapi.yaml by ./scripts/generate.sh. Don't edit this file. -->

Keeps three lists of books: to read (ranked), reading now, and read.

Every answer is JSON. A failed request answers with an `Error`, whose
`message` can be shown to the user.

With the app running on your computer, every path below starts with `http://localhost:8080/api/v1`.

## Entries

Books on the lists, with the user's own details.

### List entries

`GET /entries`

Entries to read are in rank order, and read entries are newest first.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `status` | query | No | [Status](#status) |
| `genre` | query | No | Only entries with this genre. string |
| `tag` | query | No | Only entries with this tag. string |

| Status | Answer |
| --- | --- |
| 200 | The entries: object with `entries` (list of [Entry](#entry)) |
| 422 | The request failed: [Error](#error) |

### Add a book to a list

`POST /entries`

A book to read is added at the bottom of the ranking.

Send: [NewEntry](#newentry)

| Status | Answer |
| --- | --- |
| 201 | The new entry: [Entry](#entry) |
| 409 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Change a book's rank

`POST /entries/{id}/move`

Places the book directly after another one, and returns the whole to-read list in its new order.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `after` | string or null | Yes | The entry to place this one after, or null for the top. |

| Status | Answer |
| --- | --- |
| 200 | The entries: object with `entries` (list of [Entry](#entry)) |
| 404 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Get one entry

`GET /entries/{id}`

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

| Status | Answer |
| --- | --- |
| 200 | The entry: [Entry](#entry) |
| 404 | The request failed: [Error](#error) |

### Change an entry

`PATCH /entries/{id}`

Only the fields that are sent change. Setting `dateRead` moves the book
to the read list. Moving a book off the read list clears `dateRead`.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

Send: [EntryChange](#entrychange)

| Status | Answer |
| --- | --- |
| 200 | The changed entry: [Entry](#entry) |
| 404 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Remove an entry

`DELETE /entries/{id}`

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

| Status | Answer |
| --- | --- |
| 204 | Removed |
| 404 | The request failed: [Error](#error) |

## Books

Looking up books at Open Library, Google Books and ISBNdb.

### Find books by title or ISBN

`GET /books/search`

Returns up to 10 matches, best first. Nothing is added to a list.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `title` | query | Yes | A title, or an ISBN with or without hyphens. string |
| `author` | query | No | string |

| Status | Answer |
| --- | --- |
| 200 | The matches: object with `matches` (list of [Match](#match)) |
| 422 | The request failed: [Error](#error) |
| 502 | The request failed: [Error](#error) |

### List the editions of a book that have an ISBN

`GET /books/editions`

English editions come first, then newest first. Authors and the first publication date are left empty, because they belong to the book and not the edition.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `source` | query | Yes | The book's `source`. string |
| `workId` | query | Yes | The book's `sourceWorkId`. string |

| Status | Answer |
| --- | --- |
| 200 | The editions: object with `editions` (list of [Edition](#edition)) |
| 404 | The request failed: [Error](#error) |
| 502 | The request failed: [Error](#error) |

## Labels

Genres, which are filled in for new books, and tags, which are entirely the user's.

### List tags

`GET /tags`

| Status | Answer |
| --- | --- |
| 200 | The labels, in alphabetical order: object with `labels` (list of [Label](#label)) |

### Add a tag

`POST /tags`

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `name` | string | Yes |  |

| Status | Answer |
| --- | --- |
| 201 | The label: [Label](#label) |
| 409 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### List genres

`GET /genres`

| Status | Answer |
| --- | --- |
| 200 | The labels, in alphabetical order: object with `labels` (list of [Label](#label)) |

### Add a genre

`POST /genres`

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `name` | string | Yes |  |

| Status | Answer |
| --- | --- |
| 201 | The label: [Label](#label) |
| 409 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Rename a tag

`PATCH /tags/{id}`

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `name` | string | Yes |  |

| Status | Answer |
| --- | --- |
| 200 | The label: [Label](#label) |
| 404 | The request failed: [Error](#error) |
| 409 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Delete a tag

`DELETE /tags/{id}`

Books that have it stay on their lists without it.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

| Status | Answer |
| --- | --- |
| 204 | Deleted |
| 404 | The request failed: [Error](#error) |

### Rename a genre

`PATCH /genres/{id}`

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `name` | string | Yes |  |

| Status | Answer |
| --- | --- |
| 200 | The label: [Label](#label) |
| 404 | The request failed: [Error](#error) |
| 409 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Delete a genre

`DELETE /genres/{id}`

Books that have it stay on their lists without it.

| Parameter | In | Required | Meaning |
| --- | --- | --- | --- |
| `id` | path | Yes | string |

| Status | Answer |
| --- | --- |
| 204 | Deleted |
| 404 | The request failed: [Error](#error) |

## Import

Adding many books at once.

### Find the books in a file or pasted text

`POST /imports/preview`

Only finds titles and authors. Look each one up with a book search, then send the chosen ones to `/imports`. Nothing is added to a list.

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `content` | string | Yes |  |
| `filename` | string | No | A name ending in `.csv` makes the content be read as CSV. Without one, CSV is recognised by its heading row. |

| Status | Answer |
| --- | --- |
| 200 | What was found: [ImportPreview](#importpreview) |
| 413 | The request failed: [Error](#error) |
| 422 | The request failed: [Error](#error) |

### Add up to 200 books at once

`POST /imports`

Adds all of them or, if one isn't valid, none. Books that are already on a list are skipped.

Send:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `entries` | list of [NewEntry](#newentry) | Yes |  |

| Status | Answer |
| --- | --- |
| 200 | What was added: object with `added` (list of [Entry](#entry)), `skipped` (list of string) |
| 422 | The request failed: [Error](#error) |

## Service



### List the book sources that are switched on, in the order they are asked

`GET /sources`

| Status | Answer |
| --- | --- |
| 200 | The sources: object with `sources` (list of one of `openlibrary`, `googlebooks`, `isbndb`) |

### Check that the API and its database are working

`GET /health`

| Status | Answer |
| --- | --- |
| 200 | Working: object with `status` (one of `ok`) |
| 503 | The request failed: [Error](#error) |

## Data

### Book

Facts about one edition of a book.

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `authors` | list of string | No |  |
| `coverUrl` | string | No | An https address, or empty. |
| `editionPublished` | string | No | When this edition appeared, as the source writes it. |
| `firstPublished` | string | No | When the book first appeared, in any edition. |
| `isbn10` | string | No |  |
| `isbn13` | string | No |  |
| `pages` | integer or null | No |  |
| `publisher` | string | No |  |
| `source` | string | No | Where the facts came from, or empty when typed in. |
| `sourceEditionId` | string | No |  |
| `sourceWorkId` | string | No |  |
| `subtitle` | string | No |  |
| `title` | string | Yes |  |

### Edition

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `book` | [Book](#book) | Yes | Facts about one edition of a book. |
| `language` | string | Yes | A three-letter code such as eng, or empty when unknown. |

### Entry

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `addedAt` | string (date-time) | Yes |  |
| `book` | [Book](#book) | Yes | Facts about one edition of a book. |
| `dateRead` | string (date) or null | Yes |  |
| `genres` | list of string | Yes |  |
| `id` | string | Yes |  |
| `notes` | string | Yes |  |
| `rank` | integer or null | Yes | Position among the books to read, from 1. Null on the other lists. |
| `rating` | integer or null | Yes |  |
| `recommendedBy` | string | Yes |  |
| `sourceLink` | string | Yes | The web page the recommendation came from, or empty. |
| `status` | [Status](#status) | Yes |  |
| `tags` | list of string | Yes |  |

### EntryChange

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `book` | [Book](#book) | No | Facts about one edition of a book. |
| `dateRead` | string (date) or null | No |  |
| `genres` | list of string | No |  |
| `notes` | string | No |  |
| `rating` | integer or null | No |  |
| `recommendedBy` | string | No |  |
| `sourceLink` | string | No | A web address. https:// is added when it is left out. |
| `status` | [Status](#status) | No |  |
| `tags` | list of string | No |  |

### Error

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `error` | object with `code` (one of `invalid`, `not_found`, `duplicate`, `too_large`, `sources_unavailable`, `unavailable`, `unauthorized`, `internal`), `message` (string) | Yes |  |

### ImportPreview

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `ignored` | list of string | Yes | Lines that didn't look like a book. |
| `items` | list of object with `author` (string), `isbn` (string), `line` (integer), `link` (string), `notes` (string), `source` (string), `title` (string) | Yes |  |

### Label

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `count` | integer | Yes | How many entries have it. |
| `id` | string | Yes |  |
| `name` | string | Yes |  |

### Match

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `book` | [Book](#book) | Yes | Facts about one edition of a book. |
| `editionCount` | integer | Yes |  |
| `genres` | list of string | Yes | Suggested genres, from the user's own list. |
| `onList` | object with `id` (string), `status` ([Status](#status)) or null | Yes | The entry, if this book is already on a list. |

### NewEntry

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `book` | [Book](#book) | Yes | Facts about one edition of a book. |
| `dateRead` | string (date) or null | No |  |
| `genres` | list of string | No |  |
| `notes` | string | No |  |
| `rating` | integer or null | No |  |
| `recommendedBy` | string | No |  |
| `sourceLink` | string | No | A web address. https:// is added when it is left out. |
| `status` | [Status](#status) | No |  |
| `tags` | list of string | No |  |

### Status

one of `to_read`, `reading`, `read`
