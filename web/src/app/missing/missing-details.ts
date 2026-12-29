import { Component, computed, inject, resource } from '@angular/core';
import { RouterLink } from '@angular/router';

import { Api, SourceName } from '../api/api';
import { Cover } from '../shared/cover';
import { Library, STATUS_NAMES, STATUS_PATHS } from '../shared/library';
import { countMissing, missingFrom } from './missing';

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
          Book sources in use: {{ sources.value() }}. They are asked when you add a book, so turning
          on another one doesn't fill in books you already have.
        </p>
      }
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
  protected readonly counts = computed(() => countMissing(this.library.entries()));
  protected readonly sources = resource({
    loader: async () =>
      (await this.api.sources()).sources.map((name) => SOURCE_NAMES[name]).join(', '),
  });
}
