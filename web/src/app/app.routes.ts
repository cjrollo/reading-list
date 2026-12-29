import { Routes } from '@angular/router';

import { BookList } from './lists/book-list';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'to-read' },
  { path: 'to-read', title: 'To read', component: BookList, data: { status: 'to_read' } },
  { path: 'reading', title: 'Reading now', component: BookList, data: { status: 'reading' } },
  { path: 'read', title: 'Read', component: BookList, data: { status: 'read' } },
  {
    path: 'add',
    title: 'Add a book',
    loadComponent: () => import('./add/add-book').then((m) => m.AddBook),
  },
  {
    path: 'import',
    title: 'Import a list',
    loadComponent: () => import('./import/import-list').then((m) => m.ImportList),
  },
  {
    path: 'labels',
    title: 'Genres and tags',
    loadComponent: () => import('./labels/labels').then((m) => m.Labels),
  },
  {
    path: 'missing',
    title: 'Missing details',
    loadComponent: () => import('./missing/missing-details').then((m) => m.MissingDetails),
  },
  { path: '**', redirectTo: 'to-read' },
];
