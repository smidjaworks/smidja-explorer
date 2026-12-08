---
id: guide.deleting
title: Deleting and the recycle bin
chapter: Keeping things safe
lead: The app can move files to the Windows recycle bin once you allow it, and only there. Undo brings them back with their tags and notes.
version: 0.1.0
minutes: 3
screens: [board 129]
---

# Deleting and the recycle bin

Your files are yours. Until you switch deleting on, the app cannot remove any file, and even then a file only ever goes to the Windows recycle bin, after the app asks you.

## Allow deleting

1. Open **Settings** and choose **Files**.
2. Turn on **Allow deleting files**.

While it is off, <kbd>Del</kbd> does nothing to your files: a toast says so, and its **Open Settings** takes you to the switch.

## Move files to the recycle bin

1. Pick the files in a folder: <kbd>Ctrl</kbd> and a click adds one, <kbd>Shift</kbd> and a click a run.
2. Press <kbd>Del</kbd>, or right-click one of them and choose **Move to the recycle bin**.
3. Read the question and press **Move 3 files**, or **Cancel**.

![The question before a file goes to the recycle bin.](../img/en/delete-question.png)

The toast says **Moved 3 files to the recycle bin**. If a file changed on disk while you were asked, it is left where it is, and the toast says so. In a collection, <kbd>Del</kbd> takes the file out of the collection only; the file stays where it is.

## Put files back

1. Press **Undo** on the toast, or <kbd>Ctrl</kbd>+<kbd>Z</kbd>.

The files come back to their folders with their tags and notes. Undo works later too, from **History**, as long as the files are still in the recycle bin.

You can also put a file back from the Windows recycle bin yourself. For 30 days the app keeps what it knew of a file moved to the recycle bin, so a file put back into a library folder in that time finds its tags and note again.

> **Caution: duplicates move their tags**
> When **Duplicates** sends a copy to the recycle bin, its tags and note move to the copy kept. Undo brings the file back with them; put back from the recycle bin by hand, it comes back without them.

## What the app never does

- It never deletes a file for good, and never empties the recycle bin.
- It never deletes a folder. **Remove from library** only stops tagging and searching a folder; the folder and its files stay on disk.
- Removing missing files from the library removes only what the app stored for them; nothing on disk is touched.

Every trip to the recycle bin, and every file put back, is in the [file log](file-log.md).

## Related

- [Undo and redo](undo.md)
- [Clearing out duplicates](duplicates.md)
- [The file log](file-log.md)
