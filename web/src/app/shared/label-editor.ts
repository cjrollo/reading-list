import { Component, computed, input, output, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { Label } from '../api/api';
import { Icon } from './icon';

let nextId = 0;

/** Edits a book's genres or tags: remove with a button, add by typing. */
@Component({
  selector: 'app-label-editor',
  imports: [FormsModule, Icon],
  template: `
    <label [for]="id">{{ heading() }}</label>
    @if (chosen().length) {
      <ul class="chips">
        @for (name of chosen(); track name) {
          <li class="chip">
            {{ name }}
            <button type="button" (click)="remove(name)" [attr.aria-label]="'Remove ' + name">
              <app-icon name="close" />
            </button>
          </li>
        }
      </ul>
    }
    <form class="inline" (submit)="add($event)">
      <input
        [id]="id"
        name="name"
        maxlength="60"
        autocomplete="off"
        [attr.list]="id + '-known'"
        [placeholder]="placeholder()"
        [ngModel]="typed()"
        (ngModelChange)="typed.set($event)"
      />
      <datalist [id]="id + '-known'">
        @for (label of unused(); track label.id) {
          <option [value]="label.name"></option>
        }
      </datalist>
      <button class="quiet" [disabled]="!typed().trim()">Add</button>
    </form>
  `,
})
export class LabelEditor {
  readonly heading = input.required<string>();
  readonly placeholder = input('');
  readonly chosen = input.required<string[]>();
  readonly known = input.required<Label[]>();
  readonly changed = output<string[]>();

  protected readonly id = `labels-${nextId++}`;
  protected readonly typed = signal('');
  protected readonly unused = computed(() =>
    this.known().filter((l) => !this.chosen().includes(l.name)),
  );

  protected add(event: Event) {
    event.preventDefault();
    const name = this.typed().trim();
    this.typed.set('');
    if (name) this.changed.emit([...this.chosen(), name]);
  }

  protected remove(name: string) {
    this.changed.emit(this.chosen().filter((n) => n !== name));
  }
}
