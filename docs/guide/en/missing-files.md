---
id: guide.missing-files
title: Missing files
chapter: Sorting out
lead: If a file in a library folder is moved, renamed or deleted outside the app, the app keeps its tags and notes until you decide what to do. If the file comes back, it gets them back.
version: 0.1.0
minutes: 3
screens: [boards 18, 36]
---

# Missing files

The app knows every file in your library folders, along with its tags, note and sources. If you move, rename or delete a file in Explorer or another program, the app can no longer find it where it was. It doesn't forget the file straight away, though. The file is listed as missing, and everything the app knows about it is kept until you remove it.

## Why a file is missing

1. Press **Missing files** under **To sort out** in the sidebar. This row only appears while files are missing, and it shows how many.
2. Read the list. It shows each file's name, **Where it was**, **Last seen** and its size.

The list opens on top of the folder you were in, with a line above it saying how many files are no longer where they were. To get back to the folder, press the × on **Missing files** in the toolbar (**Show the folder again**). You can also open the list from **Tools**.

![Missing files: two files that are no longer where they were, listed under the folders they were in.](../img/en/missing-files.png)

A file counts as missing when it was moved, renamed or deleted outside the app. A library folder on an unplugged drive is different. Its files aren't marked missing, and they're back as soon as you plug the drive in again.

> **Tip**
> Move and rename files inside the app when you can. Their tags then simply go with them, and nothing goes missing.

## A file that came back or moved

When a missing file turns up again in a library folder, under its old name or a new one, the app recognises it by its content and gives it back its tags, note and sources. You don't need to do anything.

Sometimes a file that turns up matches more than one missing file, for example when two copies of the same picture both went missing. A banner above the list then tells you so, and the tags stay where they are until you choose:

1. Press **Choose** in the banner.
2. Under **Which missing file is this?**, pick the missing file it matches.
3. Press **It is the selected one**, or **None of these: keep it as a new file**.

To check for returned files right away instead of waiting, press **Look again**.

## Remove the records

Once you know a file is gone for good, you can remove what the library knows about it.

1. Pick the files in the list. Click to pick one, or <kbd>Ctrl</kbd>+click to add one. **Select all 12** picks every missing file.
2. Press **Remove from the library**.
3. Confirm with the button in the question, such as **Remove 12 from library**.

Only the records are removed. The files on disk, wherever they are, aren't touched.

> **Caution: removing cannot be undone**
> The tags, notes and sources of the removed files go with them. If a file turns up again later, it comes back as a new file without them.

## Related

- [Library folders and other folders](library-folders.md)
- [Copying, moving and renaming](file-operations.md)
- [Sources, sites and batches](sources.md)
