import { Entry, Match } from '../api/api';
import { emptyBook } from '../shared/format';
import { countMissing, fillIn, missingFrom } from './missing';

const entry = (book: Partial<Entry['book']>, genres: string[] = []) =>
  ({ book: { ...emptyBook('A title'), ...book }, genres }) as Entry;
const complete = entry(
  {
    authors: ['Someone'],
    firstPublished: '1969',
    publisher: 'Ace',
    isbn10: '0441478123',
    coverUrl: 'https://covers.example/1.jpg',
  },
  ['Science Fiction'],
);
const typed = entry({ authors: ['Someone'] });

describe('missing details', () => {
  it('finds nothing missing from a complete book, with either kind of ISBN', () => {
    expect(missingFrom(complete)).toEqual([]);
  });

  it('names what a book lacks', () => {
    expect(missingFrom(typed)).toEqual([
      'first publication date',
      'publisher',
      'ISBN',
      'cover',
      'genre',
    ]);
  });

  it('counts the books that lack each detail', () => {
    const noCover = { ...complete, book: { ...complete.book, coverUrl: '' } };
    expect(countMissing([complete, noCover])).toEqual([{ name: 'cover', count: 1 }]);
    expect(countMissing([typed, noCover])).toContainEqual({ name: 'cover', count: 2 });
  });
});

describe('filling in details', () => {
  const found = (book: Partial<Entry['book']>, genres: string[] = []) =>
    ({ ...entry(book, genres), editionCount: 1, onList: null }) as Match;
  const isbn13 = '9780441478125';

  it('fills only what is empty', () => {
    const mine = entry({ isbn13, authors: ['Me'], publisher: 'My publisher' }, ['Mine']);
    const theirs = found(
      { isbn13, authors: ['Them'], publisher: 'Theirs', firstPublished: '1969', pages: 304 },
      ['Science Fiction'],
    );
    expect(fillIn(mine, [theirs])).toEqual({
      book: { ...mine.book, firstPublished: '1969', pages: 304 },
    });
  });

  it('adds an author and genres when there are none', () => {
    const change = fillIn(entry({ isbn13 }), [found({ isbn13, authors: ['Them'] }, ['Fantasy'])]);
    expect(change).toMatchObject({ book: { authors: ['Them'] }, genres: ['Fantasy'] });
  });

  it('ignores other editions, and answers that add nothing', () => {
    const other = found({ isbn13: '9781399638319', publisher: 'Gollancz' });
    expect(fillIn(entry({ isbn13 }), [other])).toBeNull();
    expect(fillIn(entry({}), [found({ publisher: 'Ace' })])).toBeNull();
    expect(fillIn(entry({ isbn13 }), [found({ isbn13 })])).toBeNull();
  });
});
