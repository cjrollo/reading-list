import { Component, inject, input, linkedSignal, resource, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { Api, Book, Edition, errorMessage, Match, Status } from '../api/api';
import { Cover } from '../shared/cover';
import { editionLine, emptyBook } from '../shared/format';
import { Library, STATUS_NAMES } from '../shared/library';
import { Notice } from '../shared/notice';

const orEmpty = (value: string | undefined) => value ?? '';

/** Finds books by title and adds the one the user picks. */
@Component({
  selector: 'app-add-book',
  imports: [Cover, FormsModule, RouterLink],
  templateUrl: './add-book.html',
})
export class AddBook {
  private readonly api = inject(Api);
  private readonly library = inject(Library);
  private readonly notice = inject(Notice);
  private readonly router = inject(Router);

  /**
   * What to look for. Comes from the address, so that Back works. The router
   * passes undefined for whatever the address leaves out.
   */
  readonly title = input('', { transform: orEmpty });
  readonly author = input('', { transform: orEmpty });

  protected readonly names = STATUS_NAMES;
  protected readonly statuses = Object.entries(STATUS_NAMES) as [Status, string][];
  protected readonly paths: Record<Status, string> = {
    to_read: '/to-read',
    reading: '/reading',
    read: '/read',
  };
  protected readonly editionLine = editionLine;
  protected readonly errorMessage = errorMessage;

  protected readonly typedTitle = linkedSignal(() => this.title());
  protected readonly typedAuthor = linkedSignal(() => this.author());
  protected readonly status = signal<Status>('to_read');
  protected readonly recommendedBy = signal('');
  protected readonly sourceLink = signal('');
  protected readonly adding = signal(false);

  protected readonly search = resource({
    params: () => (this.title() ? { title: this.title(), author: this.author() } : undefined),
    loader: ({ params }) => this.api.searchBooks(params.title, params.author),
  });

  /** The match whose editions are open, and its editions. */
  protected readonly expanded = linkedSignal<unknown, Match | null>({
    source: () => this.title() + this.author(),
    computation: () => null,
  });
  protected readonly editions = resource({
    params: () => this.expanded()?.book,
    loader: ({ params }) => this.api.editions(params.source, params.sourceWorkId),
  });

  protected find(event: Event) {
    event.preventDefault();
    const title = this.typedTitle().trim();
    const author = this.typedAuthor().trim();
    if (!title) return;
    if (title === this.title() && author === this.author()) this.search.reload();
    else void this.router.navigate(['/add'], { queryParams: { title, author: author || null } });
  }

  protected add(match: Match) {
    return this.save(match.book, match.genres);
  }

  protected addEdition(match: Match, edition: Edition) {
    const { authors, firstPublished } = match.book;
    return this.save({ ...edition.book, authors, firstPublished }, match.genres);
  }

  protected addAsTyped() {
    return this.save(emptyBook(this.typedTitle().trim(), this.typedAuthor().trim()), []);
  }

  private async save(book: Book, genres: string[]) {
    this.adding.set(true);
    try {
      const status = this.status();
      const entry = await this.library.add({
        book,
        genres,
        status,
        recommendedBy: this.recommendedBy().trim(),
        sourceLink: this.sourceLink().trim(),
      });
      await this.router.navigate([this.paths[status]]);
      this.notice.info(`${book.title} added to ${STATUS_NAMES[status]}.`, {
        label: 'Add your own details',
        path: this.paths[status],
        book: entry.id,
      });
    } catch (error) {
      this.notice.error(error);
    } finally {
      this.adding.set(false);
    }
  }
}
