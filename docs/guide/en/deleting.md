---
id: guide.deleting
title: Deleting and the recycle bin
chapter: Keeping things safe
lead: Once you allow it, the app can move files to the Windows recycle bin, and nowhere else. Undo brings them back with their tags and notes.
version: 0.1.0
minutes: 3
screens: [board 129]
---

# Deleting and the recycle bin

Your files are yours. Until you switch deleting on, the app can't remove any file. Even then, a file only ever goes to the Windows recycle bin, and only after the app asks you.

## Allow deleting

1. Open **Settings** and choose **Files**.
2. Turn on **Allow deleting files**.

While it's off, pressing <kbd>Delete</kbd> doesn't touch your files. A toast tells you so, and its **Open Settings** button takes you straight to the switch.

## Move files to the recycle bin

1. Pick the files in a folder. <kbd>Ctrl</kbd>+click adds one file, and <kbd>Shift</kbd>+click adds a run.
2. Press <kbd>Delete</kbd>, or right-click one of them and choose **Move to the recycle bin**.
3. Read the question, then press **Move 3 files**, or **Cancel**.

![The question the app asks before a file goes to the recycle bin.](../img/en/delete-question.png)

A toast confirms it with **Moved 3 files to the recycle bin**. If a file changed on disk while the question was open, the app leaves it where it is and the toast tells you. In a collection, <kbd>Delete</kbd> only takes the file out of the collection; the file itself stays put.

## Put files back

1. Press **Undo** on the toast, or <kbd>Ctrl</kbd>+<kbd>Z</kbd>.

The files return to their folders with their tags and notes. You can also undo later from **History**, as long as the files are still in the recycle bin.

You can restore a file from the Windows recycle bin yourself, too. The app remembers what it knew about a deleted file for 30 days, so if you put it back into a library folder within that time, it gets its tags and note back.

> **Caution: duplicates move their tags**
> When **Duplicates** sends a copy to the recycle bin, its tags and note move to the copy you kept. Undo brings the file back with them, but if you restore it from the recycle bin by hand, it comes back without them.

## What the app never does

- It never deletes a file permanently, and it never empties the recycle bin.
- It never deletes a folder. **Remove from library…** only stops the app tagging and searching that folder; the folder and its files stay on disk.
- Removing missing files from the library only clears what the app stored about them. Nothing on disk is touched.

Every file sent to the recycle bin, and every file put back, is recorded in the [file log](file-log.md).

## Related

- [Undo and redo](undo.md)
- [Clearing out duplicates](duplicates.md)
- [The file log](file-log.md)
