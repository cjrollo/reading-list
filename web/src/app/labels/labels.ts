import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { Api, Label, LabelKind } from '../api/api';
import { Library } from '../shared/library';
import { Notice } from '../shared/notice';

/** Lets the user add, rename and delete genres and tags. */
@Component({
  selector: 'app-labels',
  imports: [FormsModule],
  template: `
    <section class="narrow">
      <h1>Genres and tags</h1>
      <p>
        Genres are filled in for new books from what the book sources say. Tags are your own.
        Deleting one removes it from its books, which stay on your lists.
      </p>
      <div class="columns">
        @for (kind of kinds; track kind.id) {
          <div>
            <h2 [id]="kind.id">{{ kind.heading }}</h2>
            <form class="inline" (submit)="add($event, kind.id)">
              <input
                maxlength="60"
                autocomplete="off"
                [name]="kind.id"
                [attr.aria-label]="kind.placeholder"
                [placeholder]="kind.placeholder"
                [(ngModel)]="kind.typed"
              />
              <button>Add</button>
            </form>
            <ul class="labels" [attr.aria-labelledby]="kind.id">
              @for (label of library[kind.id](); track label.id) {
                <li>
                  @if (deleting() === label.id) {
                    <span
                      >Delete “{{ label.name }}” from {{ label.count }}
                      {{ label.count === 1 ? 'book' : 'books' }}?</span
                    >
                    <button class="danger" (click)="remove(kind.id, label)">Delete</button>
                    <button (click)="deleting.set('')">Keep</button>
                  } @else {
                    <input
                      #name
                      maxlength="60"
                      [attr.aria-label]="'Name of ' + label.name"
                      [value]="label.name"
                      (change)="rename(kind.id, label, name)"
                    />
                    <span class="count" [attr.aria-label]="label.count + ' books'">{{
                      label.count
                    }}</span>
                    <button
                      class="quiet"
                      [attr.aria-label]="'Delete ' + label.name"
                      (click)="label.count ? deleting.set(label.id) : remove(kind.id, label)"
                    >
                      Delete
                    </button>
                  }
                </li>
              }
            </ul>
          </div>
        }
      </div>
    </section>
  `,
})
export class Labels {
  private readonly api = inject(Api);
  private readonly notice = inject(Notice);
  protected readonly library = inject(Library);

  protected readonly kinds: {
    id: LabelKind;
    heading: string;
    placeholder: string;
    typed: string;
  }[] = [
    { id: 'genres', heading: 'Genres', placeholder: 'New genre', typed: '' },
    { id: 'tags', heading: 'Tags', placeholder: 'New tag', typed: '' },
  ];
  protected readonly deleting = signal('');

  protected async add(event: Event, id: LabelKind) {
    event.preventDefault();
    const kind = this.kinds.find((k) => k.id === id)!;
    const name = kind.typed.trim();
    if (name && (await this.attempt(() => this.api.addLabel(id, name)))) kind.typed = '';
  }

  protected async rename(kind: LabelKind, label: Label, input: HTMLInputElement) {
    if (!(await this.attempt(() => this.api.renameLabel(kind, label.id, input.value)))) {
      input.value = label.name;
    }
  }

  protected async remove(kind: LabelKind, label: Label) {
    this.deleting.set('');
    await this.attempt(() => this.api.deleteLabel(kind, label.id));
  }

  private async attempt(action: () => Promise<unknown>): Promise<boolean> {
    try {
      await action();
      await this.library.load();
      return true;
    } catch (error) {
      this.notice.error(error);
      return false;
    }
  }
}
