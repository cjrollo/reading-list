import { computed, inject, Service, signal } from '@angular/core';

import { Api, Entry, EntryChange, Label, NewEntry, Status } from '../api/api';

export const STATUS_NAMES: Record<Status, string> = {
  to_read: 'To read',
  reading: 'Reading now',
  read: 'Read',
};
export const STATUS_PATHS: Record<Status, string> = {
  to_read: '/to-read',
  reading: '/reading',
  read: '/read',
};

/** The user's books and labels, as the last answer from the API showed them. */
@Service()
export class Library {
  private api = inject(Api);

  private readonly all = signal<Entry[]>([]);
  readonly entries = this.all.asReadonly();
  readonly genres = signal<Label[]>([]);
  readonly tags = signal<Label[]>([]);
  readonly loaded = signal(false);

  readonly toRead = computed(() =>
    this.all()
      .filter((e) => e.status === 'to_read')
      .sort((a, b) => a.rank! - b.rank!),
  );
  readonly reading = computed(() => this.all().filter((e) => e.status === 'reading'));
  readonly read = computed(() =>
    this.all()
      .filter((e) => e.status === 'read')
      .sort((a, b) => (b.dateRead ?? '').localeCompare(a.dateRead ?? '')),
  );

  /** Sources of recommendations already used, to suggest while typing. */
  readonly recommenders = computed(() =>
    [...new Set(this.all().map((e) => e.recommendedBy))].filter(Boolean).sort(),
  );

  list(status: Status): Entry[] {
    return { to_read: this.toRead, reading: this.reading, read: this.read }[status]();
  }

  async load() {
    const [entries, genres, tags] = await Promise.all([
      this.api.entries(),
      this.api.labels('genres'),
      this.api.labels('tags'),
    ]);
    this.all.set(entries.entries);
    this.genres.set(genres.labels);
    this.tags.set(tags.labels);
    this.loaded.set(true);
  }

  async add(entry: NewEntry): Promise<Entry> {
    const added = await this.api.addEntry(entry);
    await this.load();
    return added;
  }

  async update(id: string, change: EntryChange): Promise<Entry> {
    const updated = await this.api.updateEntry(id, change);
    // Ranks and label counts of other books can change too.
    if (change.status || change.dateRead || change.genres || change.tags) await this.load();
    else this.all.update((all) => all.map((e) => (e.id === id ? updated : e)));
    return updated;
  }

  async remove(id: string) {
    await this.api.deleteEntry(id);
    await this.load();
  }

  async import(entries: NewEntry[]) {
    const result = await this.api.runImport(entries);
    await this.load();
    return result;
  }

  /**
   * Places a book to read after another one, or at the top. The list changes at
   * once, and goes back if the API refuses.
   */
  async move(id: string, after: string | null) {
    const before = this.all();
    const ids = this.toRead().map((e) => e.id);
    const reordered = ids.filter((x) => x !== id);
    reordered.splice(after ? reordered.indexOf(after) + 1 : 0, 0, id);
    this.all.set(
      before.map((e) => (e.status === 'to_read' ? { ...e, rank: reordered.indexOf(e.id) + 1 } : e)),
    );
    try {
      const { entries } = await this.api.moveEntry(id, after);
      this.all.update((all) => [...all.filter((e) => e.status !== 'to_read'), ...entries]);
    } catch (error) {
      this.all.set(before);
      throw error;
    }
  }
}
