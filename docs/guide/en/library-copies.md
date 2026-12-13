---
id: guide.library-copies
title: Copies of the library
chapter: Keeping things safe
lead: Your tags, answers, collections and notes are kept in one file, and the app copies it in the background. You can go back to a copy at the next start, either from the app or from the command line.
version: 0.1.0
minutes: 4
screens: [board 122]
---

# Copies of the library

Everything you tell the app, including your tags, your answers to suggestions, your collections and your notes, is kept in one file in the data folder, `library.db`. The app copies this file on a schedule, so if something goes wrong you can go back. Your pictures aren't part of the copies; they stay where they are.

## Set how often copies are made

1. Open **Settings** and choose **Backup and transfer**.
2. Under **Copies of the library**, choose how often to **Copy the library**: **Every day**, **Every week**, **Every month** or **Off**.
3. Set how many **Copies kept**. When a new copy is made, the oldest one goes.

A copy is only made if the file passes a quick check, so a damaged copy never pushes out a good one. If the computer was off when a copy was due, the app catches up a few minutes after it starts again. While background work is paused, the copy waits. Before a big change, such as a large import, press **Make a copy now**.

The app also keeps the last 3 copies made before a database update, whatever you choose here.

## Keep the copies on another drive

The copies are kept in the data folder, beside the library, so if that drive fails they go with it. Put them on another drive to be safe.

1. Under **Folder of the copies**, press **Choose the folder…**.
2. Choose a folder outside the data folder and outside your library folders.

New copies go there from now on. The ones already made stay where they are, and **Restore a copy…** lists both. In the folder you chose, the app only ever removes copies it made itself, so your own files there are safe. Uninstalling the app leaves the folder and its copies alone.

If the drive isn't connected when a copy is due, the settings page says so, and the app makes the copy once the drive is back. Press **Keep them in the data folder** to go back to how it was.

The app remembers the folder even if the library file is lost. If you lose the whole data folder, start the app, choose the same folder again here, and press **Restore a copy…**.

## Restore a copy

1. Press **Restore a copy…**.
2. Choose the copy you want to go back to. Each one shows when it was made, its kind and its size.
3. Press **Restart and restore**, or **Restore at the next start instead**.

![Restoring the library from a copy: the copies, newest first, and what's missing from the one chosen.](../img/en/library-copies.png)

At the next start, the app checks the copy and then uses it in place of your current library. The library as it was is kept beside it as **The library before a restore**, so you can undo a restore the same way.

> **Caution: what you did since is not in the copy**
> Tags, answers, collections and notes added after the copy was made aren't in it. Files added since then are found again by the next scan, but without their tags.

While a restore is waiting for the next start, the section tells you so and offers **Restart now** and **Cancel the restore**.

## When the copy cannot be used

If the copy fails its check at start-up, the library isn't changed. The start-up window offers **Open the library as it was** or **Choose another copy**.

If the library file itself turns out to be damaged, the start-up window says **The library file is damaged** and offers a way forward, such as **Use the copy**, **Add from an export** or **Start a new library**. Nothing is deleted; the damaged file stays in the data folder.

## Restore from the command line

If the app won't start at all, you can still use `smidja` to choose a copy for the next start. It works without the app running.

1. Open a Command Prompt or PowerShell.
2. Type `smidja restore --list` to see the copies, each with when it was made and its kind.
3. Type `smidja restore` followed by the copy's time, such as `smidja restore 2026-12-03T09:12`.
4. Start the app. The restore happens as it starts.

`smidja restore --cancel` cancels a waiting restore. If the app is running, `smidja restore` passes the request to it, and the app shows the restore straight away.

## Related

- [Undo and redo](undo.md)
- [Using smidja, the command line](command-line.md)
- [Export and import](export.md)
