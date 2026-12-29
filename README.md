# Reading list

A web app for keeping track of the books you want to read, in the order you want to read them. Type a title, and it fills in the author, publisher, dates, genre and ISBN.

It runs on your own computer, in Docker.

## Start it

1. Check that your computer has what the app needs. This installs nothing, and suggests a fix for anything missing.

   ```
   ./scripts/check-setup.sh
   ```

2. Build and start the app. The first time takes a few minutes.

   ```
   ./scripts/start.sh
   ```

3. Open <http://localhost:8080>.

To stop it, run `./scripts/stop.sh`. Your books are kept.

If something doesn't work, see [Troubleshooting](docs/user-guide.md#troubleshooting). For problems with the code, tests or GitHub, see the [developer's version](docs/developer-guide.md#troubleshooting).

## Documentation

| Read this | To |
| --- | --- |
| [User guide](docs/user-guide.md) | Use the app, import lists, make backups, open it to your phone, add a Google Books key |
| [Developer guide](docs/developer-guide.md) | Understand and change the code, run the tests, make a release |
| [API reference](docs/api-reference.md) | Use the app's API from another program |
| [Contributor guide](CONTRIBUTING.md) | Propose a change |
| [Design decisions](docs/decisions/README.md) | See what was chosen, and why |
| [Open issues](https://github.com/cjrollo/reading-list/issues) | See what is still to do or decide |
