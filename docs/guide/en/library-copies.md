---
id: guide.library-copies
title: Copies of the library
chapter: Keeping things safe
lead: Your tags, answers, collections and notes live in one file, and the app copies it in the background. You can go back to a copy at the next start, from the app or from the command line.
version: 0.1.0
minutes: 4
screens: [board 122]
---

# Copies of the library

Everything you tell the app, your tags, answers to suggestions, collections and notes, is in one file in the data folder, `library.db`. The app copies it on a schedule, so a bad day can be taken back. Your pictures are not in the copies; they stay where they are.

## Set how often copies are made

1. Open **Settings** and choose **Data and thumbnails**.
2. Under **Copies of the library**, choose how often to **Copy the library**: **Every day**, **Every week**, **Every month** or **Off**.
3. Set how many **Copies kept**. The oldest goes when a new one is made.

A copy is made only when the file passes its quick check, so a sound copy is never pushed out by a damaged one. A computer that was off catches up a few minutes after it starts again, and a copy waits while background work is paused. Press **Make a copy now** before a big change, such as a large import.

The app also keeps the last 3 copies made before a database update, whatever you choose here.

## Restore a copy

1. Press **Restore a copy…**.
2. Choose the copy to go back to. Each says when it was made, its kind and its size.
3. Press **Restart and restore**, or **Restore at the next start instead**.

![Restoring the library from a copy: the copies, the newest first, and what is not in the one chosen.](../img/en/library-copies.png)

At the next start the copy is checked, then used in place of the library as it is now. The library as it was is kept beside it, as **The library before a restore**, so a restore can be undone the same way.

> **Caution: what you did since is not in the copy**
> Tags, answers, collections and notes made after the copy are not in it. Files added since are found again by the next scan, without their tags.

While a restore waits for the next start, the section says so, with **Restart now** and **Cancel the restore**.

## When the copy cannot be used

If the copy fails its check at the start, the library is not changed. The start-up window offers **Open the library as it was** or **Choose another copy**.

If the library file itself is found damaged, the start-up window says **The library file is damaged** and offers a way on, such as **Use the copy**, **Add from an export** or **Start a new library**. Nothing is deleted: the damaged file stays in the data folder.

## Restore from the command line

When the app does not start at all, `rl` can still choose a copy for the next start. It works without the app.

1. Open a Command Prompt or PowerShell.
2. Type `rl restore --list` to see the copies, each with when it was made and its kind.
3. Type `rl restore` and the copy's time, such as `rl restore 2026-12-03T09:12`.
4. Start the app. The restore happens as it starts.

`rl restore --cancel` takes the waiting restore back. While the app runs, `rl restore` asks it instead, and the app shows the restore at once.

## Related

- [Undo and redo](undo.md)
- [Using rl, the command line](rl.md)
- [Export and import](export.md)
