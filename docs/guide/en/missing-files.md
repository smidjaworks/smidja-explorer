---
id: guide.missing-files
title: Missing files
chapter: Sorting out
lead: When a file in a library folder is moved, renamed or deleted outside the app, the app keeps its tags and notes until you decide. A file that comes back finds them again.
version: 0.1.0
minutes: 3
screens: [boards 18, 36]
---

# Missing files

The app knows every file in your library folders, with its tags, note and sources. When you move, rename or delete a file in Explorer or another program, the app no longer finds it where it was. It does not forget it straight away: the file is listed as missing, and everything known about it is kept until you remove it.

## Why a file is missing

1. Press **Missing files** under **To sort out** in the sidebar. The row shows only while files are missing, with how many.
2. Read the list: each file's name, **Where it was**, **Last seen** and its size.

The list opens over the folder you were in. A line above it says how many files are no longer where they were. To go back to the folder, press the × on **Missing files** in the toolbar, **Show the folder again**. You can also open the list from **Tools**.

![Missing files: two files no longer where they were, under the folders they were in.](../img/en/missing-files.png)

A file is missing when it was moved, renamed or deleted outside the app. A library folder on a drive that is unplugged is another matter: its files are not marked missing, and they are there again when the drive is back.

> **Tip**
> Move and rename files inside the app when you can: then their tags simply go along, and nothing is ever missing.

## A file that came back or moved

When a missing file turns up again in a library folder, under its old name or a new one, the app knows it by its content and gives it back its tags, note and sources. You need not do anything.

Sometimes a file that turns up matches more than one missing file, such as two copies of one picture that both went missing. Then a banner above the list says so, and its tags stay where they are until you choose:

1. Press **Choose** in the banner.
2. Under **Which missing file is this?**, pick the missing file it is.
3. Press **It is the selected one**, or **None of these: keep it as a new file**.

To look for missing files that came back now, without waiting, press **Look again**.

## Remove the records

When you know a file is gone for good, remove what the library knows about it.

1. Pick the files in the list: a click picks one, <kbd>Ctrl</kbd> and a click adds one. **Select all 12** picks every missing file.
2. Press **Remove from the library**.
3. Confirm with **Remove from the library** in the question.

Only the records go: the files on disk, wherever they are, are not touched.

> **Caution: removing cannot be undone**
> The tags, notes and sources of the files removed go with them. If a file turns up again later, it comes back as a new file without them.

## Related

- [Library folders and other folders](library-folders.md)
- [Copying, moving and renaming](file-operations.md)
- [Sources, sites and batches](sources.md)
