# 7. Daily backups to a folder on this computer

**Decision:** a small container saves the lists once a day while the app runs, and keeps the newest 30. `BACKUP_FOLDER` and `BACKUP_KEEP` change that.

| Option | For | Against |
| --- | --- | --- |
| **A container in the app** | Works the same on Mac, Windows and Linux, with nothing to set up | Backs up only while the app runs, but the lists can't change otherwise |
| The computer's own scheduler | Runs without the app | Different on every system, and the database must be running anyway |
| A cloud storage service | Survives the loss of the computer | An account and a key to manage. A synced folder does the same for free. |

It looks every hour whether a backup is due, because a computer that sleeps would miss a fixed time. Each file is checked before it counts as a backup, and only files named `automatic-` are ever deleted.
