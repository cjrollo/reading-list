import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { inject, Service } from '@angular/core';
import { firstValueFrom, Observable } from 'rxjs';

import type { components, paths } from './schema';

type Schemas = components['schemas'];

export type Status = Schemas['Status'];
export type Book = Required<Schemas['Book']>;
export type Entry = Omit<Schemas['Entry'], 'book'> & { book: Book };
export type NewEntry = Schemas['NewEntry'];
export type EntryChange = Schemas['EntryChange'];
export type Match = Omit<Schemas['Match'], 'book'> & { book: Book };
export type Edition = Omit<Schemas['Edition'], 'book'> & { book: Book };
export type Label = Schemas['Label'];
export type LabelKind = 'genres' | 'tags';
export type ImportPreview = Schemas['ImportPreview'];
export type SourceName =
  paths['/sources']['get']['responses'][200]['content']['application/json']['sources'][number];

/** The web API. Every method matches one operation in api/openapi.yaml. */
@Service()
export class Api {
  private http = inject(HttpClient);

  entries() {
    return this.get<{ entries: Entry[] }>('entries');
  }
  addEntry(entry: NewEntry) {
    return this.send<Entry>(this.http.post<Entry>('/api/v1/entries', entry));
  }
  updateEntry(id: string, change: EntryChange) {
    return this.send<Entry>(this.http.patch<Entry>(`/api/v1/entries/${id}`, change));
  }
  deleteEntry(id: string) {
    return this.send<void>(this.http.delete<void>(`/api/v1/entries/${id}`));
  }
  moveEntry(id: string, after: string | null) {
    return this.send(this.http.post<{ entries: Entry[] }>(`/api/v1/entries/${id}/move`, { after }));
  }
  searchBooks(title: string, author = '') {
    return this.get<{ matches: Match[] }>('books/search', author ? { title, author } : { title });
  }
  editions(source: string, workId: string) {
    return this.get<{ editions: Edition[] }>('books/editions', { source, workId });
  }
  sources() {
    return this.get<{ sources: SourceName[] }>('sources');
  }
  labels(kind: LabelKind) {
    return this.get<{ labels: Label[] }>(kind);
  }
  addLabel(kind: LabelKind, name: string) {
    return this.send(this.http.post<Label>(`/api/v1/${kind}`, { name }));
  }
  renameLabel(kind: LabelKind, id: string, name: string) {
    return this.send(this.http.patch<Label>(`/api/v1/${kind}/${id}`, { name }));
  }
  deleteLabel(kind: LabelKind, id: string) {
    return this.send(this.http.delete<void>(`/api/v1/${kind}/${id}`));
  }
  previewImport(content: string, filename?: string) {
    return this.send(
      this.http.post<ImportPreview>('/api/v1/imports/preview', { content, filename }),
    );
  }
  runImport(entries: NewEntry[]) {
    return this.send(
      this.http.post<{ added: Entry[]; skipped: string[] }>('/api/v1/imports', { entries }),
    );
  }

  private get<T>(path: string, params: Record<string, string> = {}) {
    return this.send(this.http.get<T>(`/api/v1/${path}`, { params }));
  }

  private send<T>(request: Observable<T>): Promise<T> {
    return firstValueFrom(request);
  }
}

/** Words for a failed request that can be shown to the user. */
export function errorMessage(error: unknown): string {
  if (error instanceof HttpErrorResponse) {
    const message = error.error?.error?.message;
    if (typeof message === 'string') return message;
    return "The app's service isn't answering. Check that it is running, then try again.";
  }
  return 'Something went wrong. Please try again.';
}
