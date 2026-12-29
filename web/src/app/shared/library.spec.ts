import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideHttpClient } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';

import { Entry, Status } from '../api/api';
import { emptyBook } from './format';
import { Library } from './library';

const entry = (
  id: string,
  status: Status,
  rank: number | null,
  dateRead: string | null = null,
): Entry => ({
  id,
  book: emptyBook(id),
  status,
  rank,
  dateRead,
  recommendedBy: '',
  sourceLink: '',
  rating: null,
  notes: '',
  genres: [],
  tags: [],
  addedAt: '2026-12-29T00:00:00Z',
});

describe('Library', () => {
  let library: Library;
  let http: HttpTestingController;
  const order = () =>
    library
      .toRead()
      .map((e) => e.id)
      .join('');

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    library = TestBed.inject(Library);
    http = TestBed.inject(HttpTestingController);
    const loading = library.load();
    http.expectOne('/api/v1/entries').flush({
      entries: [
        entry('C', 'to_read', 3),
        entry('A', 'to_read', 1),
        entry('B', 'to_read', 2),
        entry('old', 'read', null, '2020-01-01'),
        entry('new', 'read', null, '2026-01-01'),
        entry('now', 'reading', null),
      ],
    });
    http.expectOne('/api/v1/genres').flush({ labels: [] });
    http.expectOne('/api/v1/tags').flush({ labels: [] });
    await loading;
  });
  afterEach(() => http.verify());

  it('sorts each list', () => {
    expect(order()).toBe('ABC');
    expect(library.read().map((e) => e.id)).toEqual(['new', 'old']);
    expect(library.reading().map((e) => e.id)).toEqual(['now']);
  });

  it('shows a move at once and then takes the API’s order', async () => {
    const moving = library.move('A', 'C');
    expect(order()).toBe('BCA');
    const request = http.expectOne('/api/v1/entries/A/move');
    expect(request.request.body).toEqual({ after: 'C' });
    request.flush({
      entries: [entry('B', 'to_read', 1), entry('C', 'to_read', 2), entry('A', 'to_read', 3)],
    });
    await moving;
    expect(order()).toBe('BCA');
    expect(library.read()).toHaveLength(2);
  });

  it('puts the list back when a move fails', async () => {
    const moving = library.move('C', null);
    expect(order()).toBe('CAB');
    http.expectOne('/api/v1/entries/C/move').flush(null, { status: 500, statusText: 'no' });
    await expect(moving).rejects.toBeTruthy();
    expect(order()).toBe('ABC');
  });
});
