import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

import { errorMessage } from './api/api';
import { Icon } from './shared/icon';
import { Library } from './shared/library';
import { Notice } from './shared/notice';

@Component({
  selector: 'app-root',
  imports: [FormsModule, Icon, RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <header>
      <a class="name" routerLink="/to-read">Reading list</a>
      <form class="add" role="search" (submit)="find($event)">
        <label class="hidden" for="new-title">Title or ISBN of a book to add</label>
        <input
          id="new-title"
          name="title"
          maxlength="300"
          autocomplete="off"
          placeholder="Add a book by title or ISBN"
          [(ngModel)]="title"
        />
        <button class="main">Find</button>
      </form>
      <nav class="lists" aria-label="Lists">
        <a routerLink="/to-read" routerLinkActive="here" ariaCurrentWhenActive="page">
          To read <span class="count">{{ library.toRead().length }}</span>
        </a>
        <a routerLink="/reading" routerLinkActive="here" ariaCurrentWhenActive="page">
          Reading now <span class="count">{{ library.reading().length }}</span>
        </a>
        <a routerLink="/read" routerLinkActive="here" ariaCurrentWhenActive="page">
          Read <span class="count">{{ library.read().length }}</span>
        </a>
      </nav>
      <nav class="tools" aria-label="Tools">
        <a routerLink="/import" routerLinkActive="here" ariaCurrentWhenActive="page"
          >Import a list</a
        >
        <a routerLink="/labels" routerLinkActive="here" ariaCurrentWhenActive="page"
          >Genres and tags</a
        >
      </nav>
    </header>

    <main>
      @if (library.loaded()) {
        <router-outlet />
      } @else if (failure()) {
        <div class="empty">
          <h1>Your lists couldn't be loaded</h1>
          <p>{{ failure() }}</p>
          <button class="main" (click)="load()">Try again</button>
        </div>
      } @else {
        <p class="empty">Loading your lists…</p>
      }
    </main>

    <div class="notice-area" aria-live="polite">
      @if (notice.message(); as message) {
        <div class="notice" [class.error]="message.kind === 'error'">
          <span>{{ message.text }}</span>
          @if (message.link; as link) {
            <a
              [routerLink]="link.path"
              [queryParams]="{ book: link.book }"
              (click)="notice.clear()"
              >{{ link.label }}</a
            >
          }
          <button aria-label="Dismiss" (click)="notice.clear()"><app-icon name="close" /></button>
        </div>
      }
    </div>
  `,
})
export class App {
  protected readonly library = inject(Library);
  protected readonly notice = inject(Notice);
  private readonly router = inject(Router);

  protected title = '';
  protected readonly failure = signal('');

  constructor() {
    void this.load();
  }

  protected async load() {
    this.failure.set('');
    try {
      await this.library.load();
    } catch (error) {
      this.failure.set(errorMessage(error));
    }
  }

  protected find(event: Event) {
    event.preventDefault();
    const title = this.title.trim();
    if (!title) return;
    this.title = '';
    void this.router.navigate(['/add'], { queryParams: { title } });
  }
}
