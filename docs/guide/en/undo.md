---
id: guide.undo
title: Undo and redo
chapter: Keeping things safe
lead: Almost everything you change in the app can be taken back, a step at a time or many at once, even after the app restarts. History lists every step.
version: 0.1.0
minutes: 4
screens: [boards 42, 184]
---

# Undo and redo

Tags, answers in Review, collections, saved views, renames, moves, copies and trips to the recycle bin are all kept as steps you can undo. The app remembers the last 50 steps for 30 days, also after it restarts.

## Undo the last step

Right after a change, a toast at the bottom says what was done.

1. Press **Undo** on the toast, or press <kbd>Ctrl</kbd>+<kbd>Z</kbd> anywhere in the app. The toast's **Undo** shows the key inside it.

The toast then says what was undone, such as **Undid: Added "knight" to 12 files**. You can also right-click a file or an empty part of a folder: the menu starts with the same step, such as **Undo: Added "knight" to 12 files**.

## Redo a step

1. Press **Redo** on the toast that says what was undone, or press <kbd>Ctrl</kbd>+<kbd>Y</kbd>.

<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> does the same. A step you undid can be done again until you make a new change; the new change drops it.

```keys
Ctrl Z: Undo the last step
Ctrl Y: Do it again
Ctrl Shift Z: Do it again
Ctrl H: History
```

## Go back several steps in History

1. Open **Tools** and choose **History**, or press <kbd>Ctrl</kbd>+<kbd>H</kbd>.
2. Choose a step in the list. The newest is at the top.
3. Press **Undo to here**.

![History: each step with when it was done, what it did and on how many files.](../img/en/history.png)

Every step above the one chosen is undone with it, the newest first. When that is more than one step, the app asks first and says whether files on disk change; the toast then says how many were undone. Undone steps stay greyed at the top, and **Redo** does the oldest of them again. A step's menu also has **Show in the file log**, which lists exactly what it did to your files.

## What one step is

One thing you did is one step, however many files it touched: tagging 200 pictures, confirming a tag on every ticked file in Review, or moving a folder's worth of files. An import from a folder is one step too, and stopping it keeps what was copied as one step.

Steps are undone in order. When a newer step depends on an older one, the app says **Undo the newer steps first**.

## What cannot be undone

Some changes are said to be final before you make them, and History marks them:

- Removing missing files from the library asks first, and says it cannot be undone. The files on disk are not touched.
- A copy that wrote over a file shows **Can't be undone: a file was replaced**.
- Undoing a copy sends the copy to the recycle bin, so it needs **Allow deleting files** on in **Settings**.

If something changed since the step, the app does not overwrite it. A step whose tags changed says **Couldn't undo: the tags changed since**. Files changed on disk since are left as they are, and History lists them with the reason, such as **Changed since**.

> **Note**
> A copy of the whole library is another way back, to a day rather than a step. See [Copies of the library](library-copies.md).

## Related

- [The file log](file-log.md)
- [Deleting and the recycle bin](deleting.md)
- [Copies of the library](library-copies.md)
