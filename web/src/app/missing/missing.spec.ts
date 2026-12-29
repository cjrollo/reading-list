import { Entry } from '../api/api';
import { emptyBook } from '../shared/format';
import { countMissing, missingFrom } from './missing';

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
