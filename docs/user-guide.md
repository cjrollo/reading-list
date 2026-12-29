# User guide

## Add a book

Type a title or an ISBN in the box at the top and choose **Find**. The app shows the books that match, with their authors, first publication date, publisher and ISBN. Choose **Add** on the right one.

- **To pick a particular edition,** choose the number of editions under **Add**, then the ISBN you want.
- **If there are too many matches,** fill in the author too.
- **If the book isn't there,** choose **Add as typed** and fill in the details yourself.

Before adding, you can also choose which list the book goes on who recommended it, and a link to the post or page it came from.

## Rank the books you want to read

Drag a book by the dots on its left. The arrows on the right move it up, down or to the top without dragging.

When you filter the list, moving a book places it next to the books you can see.

## Keep track of your reading

- **Start reading** moves a book to **Reading now**.
- **Finished today** moves it to **Read** with today's date.
- Entering a **Date read** on any book also moves it to **Read**. Moving a book off that list clears the date.

Choose a book's title to see and change everything about it: rating, notes, source of the recommendation and its link, genres, tags and the book's own details. Each change is saved as soon as you leave the field.

A book with a link shows its source as a link on your lists. If other books from the same source have no link yet, the book's details offer to add it to all of them.

**Find this book** searches for it at Amazon, Powell's and ThriftBooks. The links search by title and author, so they show every edition.

## See what is missing

When some of your books lack an author, date, publisher, ISBN, cover or genre, a link under each list says how many. It opens **Missing details**, which lists those books and what each one lacks.

Use it to judge whether your book sources are enough. If many books lack a publisher, ISBN or cover, [add a Google Books key](#add-a-google-books-key) first. Only consider ISBNdb, which is paid, if many still lack them after that.

**Look up missing details** looks up those books again by ISBN and fills in only what is empty. It never changes anything you entered. Use it after adding a source.

## Genres and tags

The app chooses genres for a new book from what the book sources say about it. Tags are your own. You can add or remove both on each book, and rename or delete them for all books under **Genres and tags**. If you rename a genre, new books keep landing in it.

## Import a list

Use this for a post or article that recommends several books.

1. Give Claude the post, or a screenshot of it, and ask for a book list file for your reading list app. The [instructions for Claude](../.claude/skills/book-list-file/SKILL.md) describe the file, so include them if Claude doesn't know them yet.
2. Choose **Import a list** and upload the file. You can also paste the text of a post instead.
3. If the file doesn't name its source, enter it, such as "Reading list from XYZ". You can also add a link to the post.
4. Review the books. Ones marked in yellow need a look, and you can pick another match from the menu. Books already on your lists are left out.
5. Choose **Add**. The books go to the bottom of **To read**.

The file is a CSV with the columns `title,author,isbn,source,link,notes`, and only the title is required. An import can hold up to 200 books. The app looks up about one book a second.

Pasted text works best with one book on each line, such as `1. Piranesi by Susanna Clarke` or `January | Piranesi by Susanna Clarke | A man lives in an endless house`. In the second form, what follows the author goes into the book's notes. Titles in the middle of a paragraph are found only when they are in quotation marks and followed by the author.

## Settings

Settings are in the `.env` file in the app's folder. `./scripts/start.sh` creates it the first time. The file's name starts with a dot, so Finder hides it: press Command-Shift-period to show it, or run `open -e .env`. After a change, run `./scripts/start.sh` again.

### Add a Google Books key

Open Library doesn't know every publisher or cover. With a key, the app also asks Google Books and fills in what is missing.

1. Open the [Credentials page](https://console.cloud.google.com/apis/credentials) in Google Cloud and sign in. If you have no project yet, create one when asked.
2. Open the [Books API page](https://console.cloud.google.com/apis/library/books.googleapis.com) and choose **Enable**.
3. Back on the Credentials page, choose **Create credentials**, then **API key**.
4. Restrict the key to the Books API, so that it is of no use for anything else.
5. In `.env`, put the key after `GOOGLE_BOOKS_API_KEY=`, with no spaces.
6. Run `./scripts/start.sh`.
7. Open **Missing details** from the link under your lists, and choose **Look up missing details** to fill in the books you already have.

To make sure it works, see [Check that the Google Books key works](#check-that-the-google-books-key-works).

Keep the key to yourself. `.env` is never sent to GitHub. Don't paste the key into an issue or a chat.

### Make lookups faster

Open Library allows three lookups a second instead of one for apps that give a contact email. Put yours after `OPEN_LIBRARY_CONTACT_EMAIL=`. It is sent only to Open Library.

### Use the app on a phone or tablet at home

**There is no sign-in yet.** While this is on, anyone on the same network can see and change your lists. Use it only on a network you trust, and never forward the port on your router.

1. In `.env`, change `WEB_BIND_ADDRESS=127.0.0.1` to `WEB_BIND_ADDRESS=0.0.0.0`.
2. Run `./scripts/start.sh`.
3. If macOS asks whether Docker may accept incoming connections, allow it.
4. Find your Mac's address: open System Settings, then Wi-Fi, then **Details** next to your network. It looks like `192.168.1.20`.
5. On a phone or tablet on the same Wi-Fi, open `http://192.168.1.20:8080`, with your own address in place of the example.

To close access again, change the address back to `127.0.0.1` and run `./scripts/start.sh`.

### Use another port

If another program uses port 8080, set `WEB_PORT` to another number, such as `8090`, and open <http://localhost:8090>.

## Backups

While the app is running, it saves all your lists once a day to the `backups` folder. The files are named `automatic-` with the date and time, and the newest 30 are kept. `./scripts/start.sh` shows the latest one.

**Keep them off this computer too,** because backups on the same disk are lost with it. In `.env`, add or change `BACKUP_FOLDER`. Give the full path of a folder that is copied elsewhere, such as one in iCloud Drive. Then run `./scripts/start.sh`:

```
BACKUP_FOLDER=/Users/you/Library/Mobile Documents/com~apple~CloudDocs/Reading list backups
```

To keep more or fewer, set `BACKUP_KEEP`, such as `BACKUP_KEEP=90`.

### Back up now

```
./scripts/backup.sh
```

This saves to the `backups` folder in the app's folder. Do it before a change you may want to undo. These backups are never deleted for you.

### Restore a backup

```
./scripts/restore.sh backups/<file>
```

This replaces everything on your lists with the backup. It backs up the current lists first, so you can go back.

## Troubleshooting

Start with the setup check. It finds most problems and gives the command that fixes each one.

```
cd ~/projects/reading-list
./scripts/check-setup.sh
```

| What you see | What to do |
| --- | --- |
| The page doesn't open | Run the setup check, then `./scripts/start.sh` |
| "Docker isn't running" or "Cannot connect to the Docker daemon" | Run `docker desktop start` or, if that fails, `open -a Docker`. When Docker is ready, run `./scripts/start.sh`. |
| "Port is already allocated" or "address already in use" | Another program uses the app's port. [Use another port](#use-another-port); the setup check gives the command. |
| "The book sources can't be reached right now" | Check your internet connection and try again. Open Library is sometimes down for a while. You can add the book as typed. |
| "Something went wrong" | Run `docker compose logs api` in the app's folder to see the details |
| "Automatic backups aren't working" | Run `docker compose logs backup`. Check that the folder in `BACKUP_FOLDER` exists and that you can save files there. |
| A phone or tablet can't open the app | Check that it is on the same Wi-Fi and that you followed [all the steps](#use-the-app-on-a-phone-or-tablet-at-home). Your Mac's address can change, so look it up again. |

**Never run `docker compose down --volumes`.** It deletes your books.

### Check that the Google Books key works

1. Open **Missing details** at <http://localhost:8080/missing>. "Book sources in use" must include Google Books. If it doesn't, check `GOOGLE_BOOKS_API_KEY=` in `.env` and run `./scripts/start.sh` again.
2. In the box at the top, search for a book by its ISBN. You don't have to add it. Use an ISBN you haven't searched for before, because the app reuses each answer for 30 days.
3. See whether Google answered. These commands never show your key.

   ```
   docker compose exec db psql -P pager=off -U reading_list -c "SELECT key AS lookup, jsonb_array_length(response) AS books, fetched_at FROM lookup_cache WHERE key LIKE 'search:googlebooks:%' ORDER BY fetched_at DESC LIMIT 5"
   docker compose logs api | grep '"source":"googlebooks"'
   ```

| Result | Meaning |
| --- | --- |
| The first command lists your ISBN | The key works |
| The second command prints a line with 400 or 403 | Google refused the key. Check that it was copied whole, that the Books API is enabled, and that any restriction on the key allows the Books API. |
| The second command prints a line with 429 | You have reached Google's limit for now. Try again later. |
| Neither prints anything | Google doesn't know that book. Try another ISBN. |

### Books still lack details

Sources are asked when you add a book. After adding a key, open **Missing details** and choose **Look up missing details**.

If details are still missing, no source knows them for that edition. Choose the book, open **Edit book details**, and fill them in or choose another edition. A book without an ISBN can't be looked up this way, so add its ISBN first.
