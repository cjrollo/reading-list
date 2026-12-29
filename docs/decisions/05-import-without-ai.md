# 5. No AI inside the app

**Decision:** the app imports a CSV file or pasted text. Reading a post or picture is Claude's job, outside the app.

| Option | For | Against |
| --- | --- | --- |
| **A file that Claude prepares** | Works for any post or picture. The app needs no AI key, and has no cost for each import. | One extra step |
| AI inside the app | One step | A paid key to manage, and posts are sent to a provider |
| Fetch the post from its link | Shortest for the user | Meta prohibits using Instagram's embed service for this, and paid posts can't be read. [Substack's terms](https://substack.com/tos), read in December 2026, prohibit crawling or scraping any page, and its developer API doesn't offer posts. |

A review step comes before anything is added, because any of these can be wrong. The app ticks a match only when its title and author agree with the list.

The [instructions for Claude](../../.claude/skills/book-list-file/SKILL.md) say to leave out what a post doesn't show, since a made-up ISBN would add the wrong book.
