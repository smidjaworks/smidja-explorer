---
id: guide.undo
title: Undo and redo
chapter: Keeping things safe
lead: Almost every change you make in the app can be undone, one step at a time or many at once, even after the app restarts. History lists every step.
version: 0.1.0
minutes: 4
screens: [boards 42, 184]
---

# Undo and redo

Tags, answers in Review, collections, saved views, renames, moves, copies and trips to the recycle bin are all kept as steps you can undo. The app remembers your last 50 steps for 30 days, even across restarts.

## Undo the last step

Right after you change something, a toast at the bottom says what was done.

1. Press **Undo** on the toast, or press <kbd>Ctrl</kbd>+<kbd>Z</kbd> anywhere in the app. The toast's **Undo** button shows the key.

The toast then says what was undone, such as **Undid: Added "knight" to 12 files**. You can also right-click a file or an empty part of a folder: the menu starts with the same step, such as **Undo: Added "knight" to 12 files**.

## Redo a step

1. Press **Redo** on the toast that says what was undone, or press <kbd>Ctrl</kbd>+<kbd>Y</kbd>.

<kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> does the same. You can redo a step you undid until you make a new change; after that, it's gone.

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

![History: each step with when it was done, what it did and how many files it touched.](../img/en/history.png)

The chosen step and every step above it are undone, newest first. If that's more than one step, the app asks first and tells you whether any files on disk will change, and afterwards the toast says how many steps were undone. Undone steps stay at the top, greyed out, and **Redo** brings back the oldest of them. Each step's menu also has **Show in the file log**, which lists exactly what it did to your files.

## What one step is

One thing you do is one step, however many files it touches: tagging 200 pictures, confirming a tag on every ticked file in Review, or moving a whole folder's worth of files. An import from a folder is one step too, and if you stop it partway, whatever was copied is kept as one step.

Steps are undone in order. When a newer step depends on an older one, the app says **Undo the newer steps first**.

## What cannot be undone

The app tells you before you make a change that can't be undone, and History marks it:

- Removing missing files from the library asks first and warns that it can't be undone. The files on disk aren't touched.
- A copy that replaced an existing file shows **Can't be undone: a file was replaced**.
- Undoing a copy sends the copy to the recycle bin, so **Allow deleting files** has to be on in **Settings**.

If something has changed since the step, the app won't overwrite it. A step whose tags have changed says **Couldn't undo: the tags changed since**. Files that changed on disk are left as they are, and History lists them with the reason, such as **Changed since**.

> **Note**
> A copy of the whole library is another way back, to an earlier day rather than an earlier step. See [Copies of the library](library-copies.md).

## Related

- [The file log](file-log.md)
- [Deleting and the recycle bin](deleting.md)
- [Copies of the library](library-copies.md)
