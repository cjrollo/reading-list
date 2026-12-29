import {
  Component,
  computed,
  ElementRef,
  inject,
  input,
  linkedSignal,
  output,
  afterNextRender,
  signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';

import { Book, Edition, Api, Entry, EntryChange, errorMessage, Status } from '../api/api';
import { Cover } from '../shared/cover';
import { editionLine, siteName, storeLinks } from '../shared/format';
import { Icon } from '../shared/icon';
import { LabelEditor } from '../shared/label-editor';
import { Library, STATUS_NAMES } from '../shared/library';

type TextField =
  | 'title'
  | 'subtitle'
  | 'publisher'
  | 'firstPublished'
  | 'editionPublished'
  | 'isbn13'
  | 'isbn10'
  | 'coverUrl';

/** Everything about one book. Each change is saved as soon as it is made. */
@Component({
  selector: 'app-book-details',
  imports: [Cover, FormsModule, Icon, LabelEditor],
  templateUrl: './book-details.html',
  host: {
    role: 'complementary',
    'aria-label': 'Book details',
    '(keydown.escape)': 'closed.emit()',
  },
})
export class BookDetails {
  protected readonly library = inject(Library);
  private readonly api = inject(Api);

  readonly entry = input.required<Entry>();
  readonly closed = output<void>();

  private readonly id = computed(() => this.entry().id);
  protected readonly state = linkedSignal<string, { text: string; failed: boolean }>({
    source: this.id,
    computation: () => ({ text: '', failed: false }),
  });
  protected readonly removing = linkedSignal({ source: this.id, computation: () => false });
  protected readonly editions = linkedSignal<string, Edition[] | 'loading' | null>({
    source: this.id,
    computation: () => null,
  });
  protected readonly stores = computed(() => storeLinks(this.entry().book));

  /** Other books from the same source that have no link yet. */
  protected readonly unlinked = computed(() => {
    const { id, recommendedBy } = this.entry();
    if (!recommendedBy) return [];
    return this.library
      .entries()
      .filter((e) => e.id !== id && e.recommendedBy === recommendedBy && !e.sourceLink);
  });
  protected readonly linking = signal(false);

  protected readonly statuses = Object.entries(STATUS_NAMES) as [Status, string][];
  protected readonly editionLine = editionLine;
  protected readonly siteName = siteName;
  protected readonly bookFields: { name: TextField; label: string }[] = [
    { name: 'title', label: 'Title' },
    { name: 'subtitle', label: 'Subtitle' },
    { name: 'firstPublished', label: 'First published' },
    { name: 'publisher', label: 'Publisher' },
    { name: 'editionPublished', label: 'This edition published' },
    { name: 'isbn13', label: 'ISBN-13' },
    { name: 'isbn10', label: 'ISBN-10' },
    { name: 'coverUrl', label: 'Cover image link' },
  ];

  constructor() {
    const host: HTMLElement = inject(ElementRef).nativeElement;
    afterNextRender(() => host.querySelector<HTMLElement>('h2')?.focus());
  }

  protected async save(change: EntryChange) {
    const id = this.id();
    this.state.set({ text: 'Saving…', failed: false });
    try {
      await this.library.update(id, change);
      if (id === this.id()) this.state.set({ text: 'Saved', failed: false });
    } catch (error) {
      if (id === this.id())
        this.state.set({ text: `Not saved. ${errorMessage(error)}`, failed: true });
    }
  }

  protected async linkOthers() {
    const id = this.id();
    const { sourceLink } = this.entry();
    const others = this.unlinked();
    this.linking.set(true);
    this.state.set({ text: 'Saving…', failed: false });
    try {
      for (const other of others) await this.library.update(other.id, { sourceLink });
      if (id === this.id()) this.state.set({ text: 'Saved', failed: false });
    } catch (error) {
      // The button stays, with the number of books that are left.
      if (id === this.id())
        this.state.set({ text: `Not all saved. ${errorMessage(error)}`, failed: true });
    } finally {
      this.linking.set(false);
    }
  }

  protected saveBook(change: Partial<Book>) {
    return this.save({ book: { ...this.entry().book, ...change } });
  }

  protected saveText(field: TextField, value: string) {
    return this.saveBook({ [field]: value.trim() });
  }

  protected saveAuthors(value: string) {
    return this.saveBook({
      authors: value
        .split(';')
        .map((a) => a.trim())
        .filter(Boolean),
    });
  }

  protected savePages(value: string) {
    return this.saveBook({ pages: value ? Number(value) : null });
  }

  protected rate(rating: number) {
    return this.save({ rating: this.entry().rating === rating ? null : rating });
  }

  protected async showEditions() {
    const { source, sourceWorkId } = this.entry().book;
    const id = this.id();
    this.editions.set('loading');
    try {
      const { editions } = await this.api.editions(source, sourceWorkId);
      if (id === this.id()) this.editions.set(editions);
    } catch (error) {
      if (id !== this.id()) return;
      this.editions.set(null);
      this.state.set({ text: errorMessage(error), failed: true });
    }
  }

  protected async useEdition(edition: Edition) {
    const { authors, firstPublished } = this.entry().book;
    this.editions.set(null);
    await this.save({ book: { ...edition.book, authors, firstPublished } });
  }

  protected async remove() {
    try {
      await this.library.remove(this.id());
      this.closed.emit();
    } catch (error) {
      this.state.set({ text: errorMessage(error), failed: true });
    }
  }
}
