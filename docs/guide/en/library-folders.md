---
id: guide.library-folders
title: Library folders and other folders
chapter: Getting started
lead: The app can browse any folder, but only library folders are tagged and searched. Add the folders that hold your references, leave out the parts you don't need, and take a folder off the list without losing its tags.
version: 0.1.0
minutes: 4
screens: [boards 1, 2, 19, 160]
---

# Library folders and other folders

You can open any folder on your computer and see its pictures as thumbnails. The folders you add to the library get much more: tags, suggestions, search by words, meaning and colour, duplicates, look-alikes and sequences. Everything inside a library folder is part of the library, including its subfolders.

## What a library folder gets

A folder outside the library tells you so at the top: **This folder is not in the library. It shows thumbnails only: no tags and no search by content.** The cross at the end of that line, **Hide for this folder**, hides the message for that folder only. **Settings › Folders** lists the folders you've hidden it for under **Hidden notes**, each with **Show again**.

In a library folder, the app also:

- keeps each file's tags, notes and answers, even when you move or rename the file in the app;
- finds the file by its name, tags, text and colours, and by meaning once the models are installed;
- watches the folder, so a file you add or change in Explorer shows up on its own.

## Add a library folder

1. In the sidebar, press the menu button next to **Library folders** and choose **Add a library folder…**.
2. Choose the folder.

You can also open the folder and press **Add to library** at the top. Or use **Add a folder** in **Settings** › **Folders**, where the table shows how many files each folder holds and its state, such as **Watching**.

![Settings › Folders: the library folders with how many files each holds, and the folders left out.](../img/en/library-folders.png)

A library folder has to be on a drive inside this computer. A folder on a network drive or a removable one, such as a USB stick, can be browsed but not added, and neither can one inside the app's data folder or models folder. If you try, the app tells you why and adds nothing.

## Leave folders out

Some folders inside a library folder don't belong in it, such as a folder of exports or temporary files.

1. Right-click the folder in the sidebar's tree.
2. Choose **Exclude from the library…**.
3. Read the question and press **Exclude**.

The folder is no longer tagged or searched, but you can still browse it as thumbnails. **Settings** › **Folders** lists every excluded folder under **Excluded from the library**, and **Include again** brings one back. An excluded folder stays excluded when you rename or move it in the app, unless it's merged into a folder that's already there. There, **Add a name or pattern** leaves out every folder or file with that name anywhere in the library, such as `*.tmp`. A star stands for any text.

> **Tip**
> A folder containing a file named `.ignore` is left out too. Delete that file to include the folder again.

## Remove a library folder

1. Right-click the library folder in the sidebar.
2. Choose **Remove from library…**.
3. Read the question and press **Remove from library**.

Nothing on disk changes, and your files stay where they are. The folder becomes an ordinary folder that you can still browse. Its tags, notes and your other answers, such as sequences you confirmed and groups you made, are kept. Everything else, such as its thumbnails, is kept for 30 days in case you add the folder back. **Settings** › **Folders** has the same **Remove from library…** option.

## The data and models folders stay apart

The app keeps its own files in two folders: the data folder, which holds your tags and thumbnails, and the models folder. Neither may be inside a library folder or contain one. That way the app never mistakes its own files for your pictures.

If they overlap, **Settings** shows **Folders overlap** and tells you which ones. Press **Move the data folder** or **Move the models folder** to move the app's folder out of the way. Your pictures are never moved.

## Related

- [The first start](first-start.md)
- [Missing files](missing-files.md)
- [A tour of Settings](settings.md)
