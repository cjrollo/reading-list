import { Entry } from '../api/api';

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
