# 1. Angular for the web app

**Decision:** build the web app with Angular 22.

Ranking by drag and drop is at the center of this app, and Angular's own team maintains a toolkit for it. Angular also includes routing, forms and testing support, so few separate packages need choosing and updating. The owner knows and likes it.

| Option | For | Against |
| --- | --- | --- |
| **Angular 22** | Drag and drop, routing, forms and tests from one team, released together | More structure to learn |
| React 19 | Largest choice of libraries and examples | Routing, forms and data loading are separate choices. The new React package of dnd-kit, a leading drag and drop library, was at version 0.5. |
| Vue 3 | Gentle to learn | Drag and drop comes from third parties |
| Svelte 5 | Least code | Drag and drop comes from third parties; smaller community |
| Pages made by Go | One language and no web build | Drag and drop and instant feedback would still need JavaScript, written by hand |

Angular's drag and drop doesn't document keyboard support, so each book also has buttons to move it.

**What would change this:** little, short of Angular dropping its toolkit. The API doesn't depend on the web framework.
