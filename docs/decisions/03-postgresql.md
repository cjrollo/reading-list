# 3. PostgreSQL

**Decision:** PostgreSQL 18, in its own container.

| Option | For | Against |
| --- | --- | --- |
| **PostgreSQL** | Handles many users at once; every large cloud provider offers it managed | One more container to run |
| SQLite | One file, nothing to run | Harder to move to a cloud setup with more than one copy of the app |

Version 19 came out in November 2026. Version 18 has had longer to settle.

**Ranks** are whole numbers from 1. A move names the book to place this one after, and the service renumbers the list in one transaction. Changes to one user's list take turns, so two moves at once can't damage the order. Storing gaps between numbers would save writes on lists far longer than a person's.

**Book facts never change once stored.** Editing a book points the entry at another row. So users can share facts without one user's edit reaching another's list.
