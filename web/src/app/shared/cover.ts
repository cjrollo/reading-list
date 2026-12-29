import { Component, computed, input, linkedSignal } from '@angular/core';

import { Book } from '../api/api';

/** A book's cover, or its first letter when there is no cover to show. */
@Component({
  selector: 'app-cover',
  template: `
    @if (url(); as src) {
      <img [src]="src" alt="" loading="lazy" referrerpolicy="no-referrer" (error)="url.set('')" />
    } @else {
      <span aria-hidden="true">{{ letter() }}</span>
    }
  `,
})
export class Cover {
  readonly book = input.required<Book>();
  protected readonly url = linkedSignal(() => this.book().coverUrl);
  protected readonly letter = computed(() =>
    this.book()
      .title.replace(/^(the|an?) /i, '')[0]
      .toUpperCase(),
  );
}
