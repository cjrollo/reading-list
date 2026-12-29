import { Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';

import { Api, errorMessage } from '../api/api';
import { Cover } from '../shared/cover';
import { editionLine } from '../shared/format';
import { Library, STATUS_NAMES } from '../shared/library';
import { Notice } from '../shared/notice';
import { alreadyListed, needsChecking, newRow, Row, toEntry, withMatches } from './matching';

/** Adds many books at once, from a file or pasted text, after a review. */
@Component({
  selector: 'app-import-list',
  imports: [Cover, FormsModule],
  templateUrl: './import-list.html',
})
export class ImportList {
  private readonly api = inject(Api);
  protected readonly library = inject(Library);
  private readonly notice = inject(Notice);
  private readonly router = inject(Router);

  protected readonly names = STATUS_NAMES;
  protected readonly editionLine = editionLine;
  protected readonly needsChecking = needsChecking;
  protected readonly alreadyListed = alreadyListed;

  protected readonly text = signal('');
  protected readonly source = signal('');
  protected readonly link = signal('');
  protected readonly problem = signal('');
  protected readonly busy = signal(false);
  protected readonly rows = signal<Row[]>([]);
  protected readonly ignored = signal<string[]>([]);

  protected readonly looked = computed(
    () => this.rows().filter((r) => r.state !== 'waiting').length,
  );
  protected readonly included = computed(() => this.rows().filter((r) => r.include).length);
  protected readonly missingSource = computed(() =>
    this.rows().some((r) => r.include && !r.item.source),
  );
  protected readonly missingLink = computed(() =>
    this.rows().some((r) => r.include && !r.item.link),
  );

  /** Goes up when a review starts or ends, which stops lookups of an old one. */
  private run = 0;

  constructor() {
    inject(DestroyRef).onDestroy(() => this.run++);
  }

  protected async chooseFile(input: HTMLInputElement) {
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    if (file.size > 1_000_000) {
      this.problem.set('That file is too big. The limit is 1 MB.');
      return;
    }
    await this.review(await file.text(), file.name);
  }

  protected pasted(event: Event) {
    event.preventDefault();
    if (this.text().trim()) void this.review(this.text());
  }

  private async review(content: string, filename?: string) {
    this.problem.set('');
    this.busy.set(true);
    try {
      const { items, ignored } = await this.api.previewImport(content, filename);
      if (!items.length) {
        this.problem.set(
          'No books were found. Put each book on its own line, such as “Piranesi by Susanna Clarke”, with a dash or number in front.',
        );
        return;
      }
      this.rows.set(items.map(newRow));
      this.ignored.set(ignored);
      void this.lookUpAll();
    } catch (error) {
      this.problem.set(errorMessage(error));
    } finally {
      this.busy.set(false);
    }
  }

  /** Looks books up one after another, because the free sources limit speed. */
  private async lookUpAll() {
    const run = ++this.run;
    for (let i = 0; i < this.rows().length && run === this.run; i++) {
      await this.lookUp(i, run);
    }
  }

  protected async lookUp(index: number, run = this.run) {
    const row = this.rows()[index];
    this.change(index, { state: 'waiting' });
    let result: Row;
    try {
      const { title, author, isbn } = row.item;
      let { matches } = await this.api.searchBooks(isbn || title, isbn ? '' : author);
      // The author may be misspelled, or credited differently. What this finds
      // is offered for checking and isn't ticked.
      if (!matches.length && (author || isbn)) ({ matches } = await this.api.searchBooks(title));
      result = withMatches(row, matches);
    } catch {
      result = { ...row, state: 'failed', include: false };
    }
    if (run === this.run) this.change(index, result);
  }

  protected change(index: number, change: Partial<Row>) {
    this.rows.update((rows) => rows.map((r, i) => (i === index ? { ...r, ...change } : r)));
  }

  protected choose(index: number, chosen: number) {
    const row = { ...this.rows()[index], chosen };
    this.change(index, { chosen, include: !alreadyListed(row) });
  }

  protected startOver() {
    this.run++;
    this.rows.set([]);
    this.ignored.set([]);
  }

  protected async addAll() {
    this.busy.set(true);
    try {
      const chosen = this.rows().filter((r) => r.include);
      const { added, skipped } = await this.library.import(
        chosen.map((r) => toEntry(r, this.source(), this.link())),
      );
      await this.router.navigate(['/to-read']);
      const books = added.length === 1 ? '1 book' : `${added.length} books`;
      const rest = skipped.length ? ` Already on your lists: ${skipped.join(', ')}.` : '';
      this.notice.info(`${books} added to To read.${rest}`);
    } catch (error) {
      this.notice.error(error);
    } finally {
      this.busy.set(false);
    }
  }
}
