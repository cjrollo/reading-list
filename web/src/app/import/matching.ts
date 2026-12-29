import { ImportPreview, Match, NewEntry } from '../api/api';
import { emptyBook, plain } from '../shared/format';

export type ImportItem = ImportPreview['items'][number];

/** One book found in the import, and what the sources know about it. */
export interface Row {
  item: ImportItem;
  state: 'waiting' | 'found' | 'nothing' | 'failed';
  matches: Match[];
  /** Position in matches, or -1 to add the book as it was typed. */
  chosen: number;
  include: boolean;
}

export function newRow(item: ImportItem): Row {
  return { item, state: 'waiting', matches: [], chosen: -1, include: false };
}

/** Picks the first match with the same title. Without one, the first match is
 * offered but not ticked, so that the user decides. */
export function withMatches(row: Row, matches: Match[]): Row {
  if (!matches.length) return { ...row, state: 'nothing', matches, chosen: -1, include: true };
  const exact = row.item.isbn ? 0 : matches.findIndex((m) => sameBook(row.item, m));
  const chosen = Math.max(exact, 0);
  return {
    ...row,
    state: 'found',
    matches,
    chosen,
    include: exact >= 0 && !matches[chosen].onList,
  };
}

function sameBook(item: ImportItem, match: Match): boolean {
  const wanted = plain(item.title);
  const title = plain(match.book.title);
  const titleFits =
    title === wanted ||
    plain(match.book.title.split(':')[0]) === wanted ||
    plain(item.title.split(':')[0]) === title;
  if (!titleFits || !item.author) return titleFits;
  // The last word of the first author's name is enough: "R. Caro", "Robert A. Caro".
  const surname = plain(item.author.split(/ and | & |, |;/)[0])
    .split(' ')
    .at(-1)!;
  return match.book.authors.some((a) => plain(a).split(' ').includes(surname));
}

export function needsChecking(row: Row): boolean {
  return (
    row.state === 'found' &&
    row.chosen >= 0 &&
    !row.item.isbn &&
    !sameBook(row.item, row.matches[row.chosen])
  );
}

export function alreadyListed(row: Row): boolean {
  return row.chosen >= 0 && !!row.matches[row.chosen]?.onList;
}

export function toEntry(row: Row, source: string, link: string): NewEntry {
  const match = row.matches[row.chosen];
  const { title, author, isbn, notes } = row.item;
  return {
    book: match?.book ?? {
      ...emptyBook(title, author),
      isbn13: isbn.length === 13 ? isbn : '',
      isbn10: isbn.length === 10 ? isbn : '',
    },
    genres: match?.genres ?? [],
    recommendedBy: row.item.source || source.trim(),
    sourceLink: row.item.link || link.trim(),
    notes,
  };
}
