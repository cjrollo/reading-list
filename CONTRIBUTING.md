# Contributor guide

## Propose a change

1. Look for an [open issue](https://github.com/cjrollo/reading-list/issues), or open one that describes the problem. Agree on the approach there before a large change.
2. Create a branch from `main`, named after the change, such as `fix-date-read`.
3. Make the change with its tests and documentation. A bug fix needs a test that failed before it.
4. Run `./scripts/test.sh`.
5. Open a pull request and fill in the template.

The [developer guide](docs/developer-guide.md) explains the code and the tools.

## Commits

Write what the commit does, as an instruction, in under 72 characters: "Keep the rank when a book is edited". Add a paragraph on why, if the reason isn't plain. Keep separate changes in separate commits.

## Style

- **Go:** `gofmt` decides the layout.
- **TypeScript, HTML and CSS:** Prettier decides. Run `npm run format` in `web`.
- **Shell:** the scripts must run on the bash 3.2 that macOS includes, and pass ShellCheck.
- **Words on screen:** plain and short. An error says what happened and what to do.

## Review checklist

- Does it do what the issue asks, and nothing else?
- Do the checks on GitHub pass? On the free plan GitHub can't block a merge when they fail, so look before merging.
- Can one user reach another user's books through it?
- Does it work with a keyboard, and on a phone?
- Does it send anything about the user to another service? If so, does the user guide say so?
- Is a choice that would be hard to reverse recorded in [design decisions](docs/decisions/README.md)?

## Report a problem

[Open an issue](https://github.com/cjrollo/reading-list/issues/new) with what you did, what you expected and what happened. Never include a key or your `.env` file.
