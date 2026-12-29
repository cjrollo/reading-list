import { Book } from '../api/api';

/** The publisher and date of the edition, such as "Ace, March 15, 1987". */
export function editionLine(book: Book): string {
  return [book.publisher, book.editionPublished].filter(Boolean).join(', ');
}

/** The site a link leads to, such as "substack.com". */
export function siteName(link: string): string {
  return URL.parse(link)?.hostname.replace(/^www\./, '') ?? link;
}

/** Today in the user's own time zone, as 2026-12-29. */
export function today(now = new Date()): string {
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function longDate(date: string): string {
  const [y, m, d] = date.split('-').map(Number);
  return new Date(y, m - 1, d).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  });
}

/** Lower-case letters and digits only, without a leading article. */
export function plain(text: string): string {
  return text
    .toLowerCase()
    .replace(/['’]/g, '')
    .replace(/[^\p{L}\p{N}]+/gu, ' ')
    .trim()
    .replace(/^(the|an?) (?=.)/, '');
}

export function emptyBook(title = '', author = ''): Book {
  return {
    title,
    subtitle: '',
    authors: author ? [author] : [],
    publisher: '',
    firstPublished: '',
    editionPublished: '',
    isbn13: '',
    isbn10: '',
    pages: null,
    coverUrl: '',
    source: '',
    sourceWorkId: '',
    sourceEditionId: '',
  };
}

/**
 * Searches for a book at three stores. Title and first author find every
 * edition, where an ISBN would hide the copies a used-book store has.
 */
export function storeLinks(book: Book): { store: string; url: string }[] {
  const words = encodeURIComponent([book.title, book.authors[0]].filter(Boolean).join(' '));
  return [
    // Written the way Amazon's own search box does: keywords first, joined by plus signs.
    {
      store: 'Amazon',
      url: `https://www.amazon.com/s?k=${words.replaceAll('%20', '+')}&i=stripbooks`,
    },
    { store: 'Powell’s', url: `https://www.powells.com/searchresults?keyword=${words}` },
    { store: 'ThriftBooks', url: `https://www.thriftbooks.com/browse/?b.search=${words}` },
  ];
}
