# 2. One Go service with a written API contract

**Decision:** one API service in Go, divided inside into packages, with `openapi.yaml` as its contract.

| Option | For | Against |
| --- | --- | --- |
| **One service, separate packages** | Clear duties, one thing to run and deploy, changes to lists and ranks in one transaction | Parts can't be scaled separately |
| A service each for lists, lookups and imports | Could be scaled and released separately | More to run, and failures between services to handle, for no gain at this size |

The contract is written first. The web app's types and the API reference are generated from it, and tests check every answer against it. That keeps the two sides honest without sharing code.

**What would change this:** lookups becoming slow or heavy enough to disturb the lists. `catalog` could then become its own service, since it already stands apart.
