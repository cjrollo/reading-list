import { Component, computed, DestroyRef, inject, resource, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { Api, errorMessage, SourceName } from '../api/api';
import { Cover } from '../shared/cover';
import { Library, STATUS_NAMES, STATUS_PATHS } from '../shared/library';
import { countMissing, fillIn, missingFrom } from './missing';

const SOURCE_NAMES: Record<SourceName, string> = {
  openlibrary: 'Open Library',
  googlebooks: 'Google Books',
  isbndb: 'ISBNdb',
};

/** Shows what the book sources didn't know, to help judge whether they are enough. */
@Component({
  selector: 'app-missing-details',
  imports: [Cover, RouterLink],
  template: `
    <section class="narrow">
      <h1>Missing details</h1>
      @if (books().length) {
        <p>
          {{ books().length }} of your {{ library.entries().length }}
          {{ library.entries().length === 1 ? 'book' : 'books' }}
          {{ books().length === 1 ? 'lacks' : 'lack' }} at least one detail. Choose a book to fill
          it in under “Edit book details”, or to choose another edition.
        </p>
        <ul class="chips" aria-label="Books that lack each detail">
          @for (detail of counts(); track detail.name) {
            <li class="chip">No {{ detail.name }}: {{ detail.count }}</li>
          }
        </ul>
      } @else {
        <p>
          {{ library.entries().length ? 'No book lacks any details.' : 'You have no books yet.' }}
        </p>
      }
      @if (sources.hasValue()) {
        <p class="small">
          Book sources in use: {{ sources.value() }}. They are asked when you add a book. After
          turning on another one, look up the missing details again.
        </p>
      }
      @if (books().length) {
        <p>
          <button class="main" [disabled]="busy() || !withISBN().length" (click)="lookUp()">
            Look up missing details
          </button>
        </p>
        <p class="small">
          This looks up each book by its ISBN and fills in only what is empty.
          @if (books().length - withISBN().length; as count) {
            {{ count }} {{ count === 1 ? 'book has' : 'books have' }} no ISBN, so fill
            {{ count === 1 ? 'it' : 'them' }} in by hand.
          }
        </p>
      }
      <p aria-live="polite" [class.failed]="failed()">{{ progress() }}</p>
      <ul class="matches">
        @for (item of books(); track item.entry.id) {
          <li class="match">
            <app-cover [book]="item.entry.book" />
            <div class="facts">
              <h2>
                <a
                  [routerLink]="paths[item.entry.status]"
                  [queryParams]="{ book: item.entry.id }"
                  >{{ item.entry.book.title }}</a
                >
              </h2>
              <p>{{ item.entry.book.authors.join(', ') }}</p>
              <p class="small">
                <span>Missing: {{ item.missing.join(', ') }}</span>
                <span>On your {{ names[item.entry.status] }} list</span>
                @if (!item.entry.book.source) {
                  <span>Added as typed</span>
                }
              </p>
            </div>
          </li>
        }
      </ul>
    </section>
  `,
})
export class MissingDetails {
  private readonly api = inject(Api);
  protected readonly library = inject(Library);

  protected readonly names = STATUS_NAMES;
  protected readonly paths = STATUS_PATHS;

  protected readonly books = computed(() =>
    this.library
      .entries()
      .map((entry) => ({ entry, missing: missingFrom(entry) }))
      .filter((item) => item.missing.length),
  );
  protected readonly withISBN = computed(() =>
    this.books().filter(({ entry }) => entry.book.isbn13 || entry.book.isbn10),
  );
  protected readonly counts = computed(() => countMissing(this.library.entries()));
  protected readonly sources = resource({
    loader: async () =>
      (await this.api.sources()).sources.map((name) => SOURCE_NAMES[name]).join(', '),
  });

  protected readonly busy = signal(false);
  protected readonly progress = signal('');
  protected readonly failed = signal(false);
  private left = false;

  constructor() {
    inject(DestroyRef).onDestroy(() => (this.left = true));
  }

  /** Looks books up one after another, because the free sources limit speed. */
  protected async lookUp() {
    const ids = this.withISBN().map(({ entry }) => entry.id);
    let filled = 0;
    this.busy.set(true);
    this.failed.set(false);
    try {
      for (const [i, id] of ids.entries()) {
        if (this.left) return;
        this.progress.set(`Looking up book ${i + 1} of ${ids.length}…`);
        const { isbn13, isbn10 } = this.find(id)!.book;
        const { matches } = await this.api.searchBooks(isbn13 || isbn10);
        // Read the book again, in case it changed or was removed meanwhile.
        const entry = this.find(id);
        const change = entry && fillIn(entry, matches);
        if (change) {
          await this.library.update(id, change);
          filled++;
        }
      }
      this.progress.set(filled ? `Added details to ${count(filled)}.` : 'Nothing new was found.');
    } catch (error) {
      this.failed.set(true);
      this.progress.set(`Stopped after adding details to ${count(filled)}. ${errorMessage(error)}`);
    } finally {
      this.busy.set(false);
    }
  }

  private find(id: string) {
    return this.library.entries().find((e) => e.id === id);
  }
}

const count = (books: number) => (books === 1 ? '1 book' : `${books} books`);
