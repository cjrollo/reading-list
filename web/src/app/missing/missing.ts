import { Entry, EntryChange, Match } from '../api/api';

/** The details a book source is expected to fill in, and how to tell if one is there. */
const DETAILS: { name: string; has: (entry: Entry) => boolean }[] = [
  { name: 'author', has: ({ book }) => book.authors.length > 0 },
  { name: 'first publication date', has: ({ book }) => !!book.firstPublished },
  { name: 'publisher', has: ({ book }) => !!book.publisher },
  { name: 'ISBN', has: ({ book }) => !!(book.isbn13 || book.isbn10) },
  { name: 'cover', has: ({ book }) => !!book.coverUrl },
  { name: 'genre', has: ({ genres }) => genres.length > 0 },
];

/** The names of the details a book lacks. */
export function missingFrom(entry: Entry): string[] {
  return DETAILS.filter((d) => !d.has(entry)).map((d) => d.name);
}

/** How many books lack each detail, leaving out those that none lack. */
export function countMissing(entries: Entry[]): { name: string; count: number }[] {
  return DETAILS.map(({ name, has }) => ({
    name,
    count: entries.filter((e) => !has(e)).length,
  })).filter((d) => d.count > 0);
}

/** Fields that a lookup may fill in. A subtitle isn't one, since many books have none. */
const FILLABLE = [
  'firstPublished',
  'publisher',
  'editionPublished',
  'isbn13',
  'isbn10',
  'coverUrl',
] as const;

/**
 * What a lookup adds to a book, or null if nothing. Only the same edition counts,
 * and only empty fields are filled, so nothing the user entered ever changes.
 */
export function fillIn(entry: Entry, matches: Match[]): EntryChange | null {
  const { book, genres } = entry;
  const match = matches.find(({ book: b }) =>
    book.isbn13 ? b.isbn13 === book.isbn13 : !!book.isbn10 && b.isbn10 === book.isbn10,
  );
  if (!match) return null;

  const filled = { ...book };
  for (const field of FILLABLE) filled[field] ||= match.book[field];
  filled.pages ??= match.book.pages;
  if (!filled.authors.length) filled.authors = match.book.authors;

  const change: EntryChange = {};
  if (JSON.stringify(filled) !== JSON.stringify(book)) change.book = filled;
  if (!genres.length && match.genres.length) change.genres = match.genres;
  return Object.keys(change).length ? change : null;
}
