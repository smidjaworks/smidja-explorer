---
id: guide.library-folders
title: Library folders and other folders
chapter: Getting started
lead: The app browses any folder, but only library folders are tagged and searched. Add the folders that hold your references, leave parts of them out, and take one off the list without losing your tags.
version: 0.1.0
minutes: 4
screens: [boards 1, 2, 19, 160]
---

# Library folders and other folders

You can open any folder on your computer and see its pictures as thumbnails. The folders you tell the app about, your library folders, get much more: tags, suggestions, search by words, meaning and colour, duplicates, look-alikes and sequences. Everything under a library folder is part of the library, its subfolders too.

## What a library folder gets

A folder outside the library says so at the top: **This folder is not in the library. It shows thumbnails only: no tags and no search by content.** The cross at its end, **Hide for this folder**, puts it away for that folder only; **Settings › Folders** lists the folders it is hidden for under **Hidden notes**, each with **Show again**.

In a library folder, the app also:

- keeps each file's tags, notes and answers, even when you move or rename it in the app;
- finds the file by its name, tags and text, and by meaning or colour once the models are on;
- watches the folder, so a file you add or change in Explorer shows up by itself.

## Add a library folder

1. In the sidebar, press the menu button beside **Library folders** and choose **Add a library folder…**.
2. Choose the folder.

Or open the folder and press **Add to library** at its top. You can also add one in **Settings** › **Folders**, with **Add a folder**, where the table says how many files each holds and its state, such as **Watching**.

![Settings › Folders: the library folders, with how many files each holds, and the folders left out.](../img/en/library-folders.png)

A folder in or under the app's data folder or models folder cannot be a library folder. The app says so and adds nothing.

## Leave folders out

Some folders inside a library folder do not belong there, such as a folder of exports or temporary files.

1. Right-click the folder in the sidebar's tree.
2. Choose **Exclude from the library**.

The folder is no longer tagged or searched. You can still browse it, with thumbnails. **Settings** › **Folders** lists every folder left out under **Excluded from the library**; **Include again** takes it back. There, **Add a name or pattern** leaves out every folder or file of that name anywhere in the library, such as `*.tmp`. A star stands for any text.

> **Tip**
> A folder that holds a file named `.ignore` is left out too. Removing that file includes it again.

## Remove a library folder

1. Right-click the library folder in the sidebar.
2. Choose **Remove from library**.

Nothing on disk changes: your files stay where they are. The folder becomes an ordinary folder you can still browse. Its tags and notes are kept; the rest, such as its thumbnails, is kept for 30 days in case you add the folder back. **Settings** › **Folders** has the same **Remove from library**.

## The data and models folders stay apart

The app keeps its own files in two folders: the data folder, with your tags and thumbnails, and the models folder. Neither may be inside a library folder, nor hold one, so the app never takes its own files for your pictures.

If they overlap, **Settings** shows **Folders overlap** and says which. Press **Move the data folder** or **Move the models folder** to move the app's folder out of the way. Your pictures are never moved.

## Related

- [The first start](first-start.md)
- [Missing files](missing-files.md)
- [A tour of Settings](settings.md)
