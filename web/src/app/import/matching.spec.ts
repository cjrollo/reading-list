import { Match } from '../api/api';
import { emptyBook } from '../shared/format';
import { alreadyListed, ImportItem, needsChecking, newRow, toEntry, withMatches } from './matching';

const item = (title: string, author = '', more: Partial<ImportItem> = {}): ImportItem => ({
  line: 1,
  title,
  author,
  isbn: '',
  source: '',
  link: '',
  notes: '',
  ...more,
});
const match = (title: string, author: string, onList: Match['onList'] = null): Match => ({
  book: emptyBook(title, author),
  genres: ['Fantasy'],
  editionCount: 1,
  onList,
});

describe('import matching', () => {
  it('ticks a match with the same title and author', () => {
    const row = withMatches(newRow(item('Power Broker', 'R. Caro')), [
      match('The Power Broker', 'Stephen Frey'),
      match('The power broker: Robert Moses and the fall of New York', 'Robert A. Caro'),
    ]);
    expect(row.chosen).toBe(1);
    expect(row.include).toBe(true);
    expect(needsChecking(row)).toBe(false);
  });

  it('offers a doubtful match without ticking it', () => {
    const row = withMatches(newRow(item('Dune', 'Frank Herbert')), [
      match('Dune Boy', 'Edwin Teale'),
    ]);
    expect(row).toMatchObject({ chosen: 0, include: false });
    expect(needsChecking(row)).toBe(true);
  });

  it('never ticks a book that is already on a list', () => {
    const row = withMatches(newRow(item('Emma')), [
      match('Emma', 'Jane Austen', { id: '1', status: 'read' }),
    ]);
    expect(row.include).toBe(false);
    expect(alreadyListed(row)).toBe(true);
  });

  it('adds a book nobody knows as it was typed', () => {
    const row = withMatches(newRow(item('A Zine', 'Someone', { notes: 'Lovely' })), []);
    expect(row.include).toBe(true);
    expect(toEntry(row, ' XYZ ', ' https://xyz.example ')).toMatchObject({
      book: { title: 'A Zine', authors: ['Someone'] },
      recommendedBy: 'XYZ',
      sourceLink: 'https://xyz.example',
      notes: 'Lovely',
    });
  });

  it('prefers the source and link written in the file', () => {
    const row = withMatches(
      newRow(item('Emma', '', { source: 'Sam', link: 'https://sam.example' })),
      [match('Emma', 'Jane Austen')],
    );
    expect(toEntry(row, 'XYZ', 'https://xyz.example')).toMatchObject({
      recommendedBy: 'Sam',
      sourceLink: 'https://sam.example',
      genres: ['Fantasy'],
    });
  });
});
