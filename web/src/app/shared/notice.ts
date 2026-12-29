import { Service, signal } from '@angular/core';

import { errorMessage } from '../api/api';

export interface Message {
  text: string;
  kind: 'info' | 'error';
  link?: { label: string; path: string; book?: string };
}

/** The one-line message at the bottom of the screen. */
@Service()
export class Notice {
  readonly message = signal<Message | null>(null);
  private timer?: ReturnType<typeof setTimeout>;

  info(text: string, link?: Message['link']) {
    this.show({ text, kind: 'info', link });
    this.timer = setTimeout(() => this.clear(), 8000);
  }

  /** Errors stay until the user dismisses them or something else happens. */
  error(error: unknown) {
    this.show({ text: errorMessage(error), kind: 'error' });
  }

  clear() {
    clearTimeout(this.timer);
    this.message.set(null);
  }

  private show(message: Message) {
    clearTimeout(this.timer);
    this.message.set(message);
  }
}
