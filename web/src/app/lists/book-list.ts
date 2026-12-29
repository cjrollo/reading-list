import { LiveAnnouncer } from '@angular/cdk/a11y';
import { CdkDrag, CdkDragDrop, CdkDragHandle, CdkDropList } from '@angular/cdk/drag-drop';
import { Component, computed, inject, input, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { Entry, Status } from '../api/api';
import { Cover } from '../shared/cover';
import { longDate, plain, siteName, today } from '../shared/format';
import { Icon } from '../shared/icon';
import { missingFrom } from '../missing/missing';
import { Library, STATUS_NAMES } from '../shared/library';
import { Notice } from '../shared/notice';
import { BookDetails } from './book-details';

@Component({
  selector: 'app-book-list',
  imports: [BookDetails, CdkDrag, CdkDragHandle, CdkDropList, Cover, FormsModule, Icon, RouterLink],
  templateUrl: './book-list.html',
})
export class BookList {
  protected readonly library = inject(Library);
  private readonly announcer = inject(LiveAnnouncer);
  private readonly notice = inject(Notice);
  private readonly router = inject(Router);

  /** Which list this is. Comes from the route. */
  readonly status = input.required<Status>();
  /** The entry whose details are open. Comes from the address's ?book=. */
  readonly book = input<string>();

  protected readonly names = STATUS_NAMES;
  protected readonly longDate = longDate;
  protected readonly siteName = siteName;

  protected readonly text = signal('');
  protected readonly genre = signal('');
  protected readonly tag = signal('');
  protected readonly filtering = computed(
    () => !!(this.text().trim() || this.genre() || this.tag()),
  );

  protected readonly all = computed(() => this.library.list(this.status()));
  protected readonly shown = computed(() => {
    const words = plain(this.text());
    return this.all().filter(
      (e) =>
        (!this.genre() || e.genres.includes(this.genre())) &&
        (!this.tag() || e.tags.includes(this.tag())) &&
        (!words ||
          plain([e.book.title, ...e.book.authors, e.recommendedBy].join(' ')).includes(words)),
    );
  });
  /** On all lists, since the page this leads to shows them all. */
  protected readonly incomplete = computed(
    () => this.library.entries().filter((e) => missingFrom(e).length).length,
  );
  protected readonly open = computed(() =>
    this.library.entries().find((e) => e.id === this.book()),
  );
  protected readonly genresInUse = computed(() => used(this.all(), (e) => e.genres));
  protected readonly tagsInUse = computed(() => used(this.all(), (e) => e.tags));

  protected clearFilters() {
    this.text.set('');
    this.genre.set('');
    this.tag.set('');
  }

  protected close() {
    const id = this.book();
    void this.router
      .navigate([], { queryParams: {} })
      .then(() => document.getElementById(`title-${id}`)?.focus());
  }

  protected dropped(event: CdkDragDrop<unknown>) {
    if (event.previousIndex === event.currentIndex) return;
    const shown = this.shown();
    const moved = shown[event.previousIndex];
    const others = shown.filter((e) => e.id !== moved.id);
    // While filtering, "first" means first of the books shown. So a book
    // dropped there goes just before the next one shown, not to number 1.
    const next = others[event.currentIndex];
    const previous = others[event.currentIndex - 1];
    void this.place(moved, previous ? previous.id : this.before(next, moved));
  }

  protected step(entry: Entry, by: -1 | 1) {
    const shown = this.shown();
    const neighbour = shown[shown.indexOf(entry) + by];
    void this.place(entry, by > 0 ? neighbour.id : this.before(neighbour, entry));
  }

  protected toTop(entry: Entry) {
    void this.place(entry, null);
  }

  /** The book ranked just above target, leaving out the one being moved. */
  private before(target: Entry, moved: Entry): string | null {
    const others = this.all().filter((e) => e.id !== moved.id);
    return others[others.indexOf(target) - 1]?.id ?? null;
  }

  private async place(entry: Entry, after: string | null) {
    try {
      await this.library.move(entry.id, after);
      const rank = this.all().find((e) => e.id === entry.id)?.rank;
      void this.announcer.announce(`${entry.book.title} is now number ${rank}`);
    } catch (error) {
      this.notice.error(error);
    }
  }

  protected async start(entry: Entry) {
    await this.change(entry, 'reading', () => this.library.update(entry.id, { status: 'reading' }));
  }

  protected async finish(entry: Entry) {
    await this.change(entry, 'read', () => this.library.update(entry.id, { dateRead: today() }));
  }

  private async change(entry: Entry, to: Status, update: () => Promise<unknown>) {
    try {
      await update();
      const text = `${entry.book.title} moved to ${STATUS_NAMES[to]}.`;
      this.notice.info(
        text,
        to === 'read'
          ? { label: 'Rate it or add notes', path: '/read', book: entry.id }
          : { label: 'Show', path: '/reading' },
      );
    } catch (error) {
      this.notice.error(error);
    }
  }
}

function used(entries: Entry[], labels: (e: Entry) => string[]): string[] {
  return [...new Set(entries.flatMap(labels))].sort((a, b) => a.localeCompare(b));
}
