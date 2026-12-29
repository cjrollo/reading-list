import { emptyBook, plain, storeLinks, today } from './format';

describe('format', () => {
  it('uses the date in the user’s own time zone', () => {
    expect(today(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05');
  });

  it('ignores case, punctuation and a leading article', () => {
    expect(plain("The Hitchhiker's Guide—Vol. 1")).toBe('hitchhikers guide vol 1');
    expect(plain('A')).toBe('a');
    expect(plain('Émile')).toBe('émile');
  });

  it('links to stores with the title and author', () => {
    const urls = storeLinks(emptyBook('Pride & Prejudice', 'Jane Austen')).map((l) => l.url);
    expect(urls).toHaveLength(3);
    expect(urls[0]).toBe('https://www.amazon.com/s?k=Pride+%26+Prejudice+Jane+Austen&i=stripbooks');
    for (const url of urls.slice(1)) {
      expect(url).toContain('Pride%20%26%20Prejudice%20Jane%20Austen');
    }
  });
});
