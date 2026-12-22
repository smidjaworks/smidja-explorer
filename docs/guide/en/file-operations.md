---
id: guide.file-operations
title: Copying, moving and renaming
chapter: Browsing
lead: Copy and move files and folders with the keys or by dragging, and decide what happens when a name is already taken. Rename files, gather files up from subfolders, and bring files in from Explorer.
version: 0.1.0
minutes: 5
screens: [boards 15, 23, 55, 104, 169, 257]
---

# Copying, moving and renaming

The app copies, moves and renames files the way Explorer does, and files in your library keep their tags and answers when they move. Every change is written to the file log, and each one is a single step of undo.

## Copy and move

1. Select the files and folders.
2. Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to copy them, or <kbd>Ctrl</kbd>+<kbd>X</kbd> to move them. Cut items stay dimmed until you paste them. Press <kbd>Esc</kbd> to cancel the cut.
3. Open the folder you want them in and press <kbd>Ctrl</kbd>+<kbd>V</kbd>. To paste into a folder without opening it, right-click it and choose **Paste into this folder**.

Or press **Copy to…** or **Move to…** in the bar at the bottom and choose the folder.

You can also drag the selection onto a folder, either among the files or in the sidebar. Dragging moves the files; hold <kbd>Ctrl</kbd> to copy them instead. The label next to the pointer tells you which it will do, and where.

While a copy or move is running, a window shows its progress. **Stop** stops it and keeps whatever has already been copied or moved. **Hide** tucks the window away as a small pill at the top, next to **Tools**, and the pill's **Show** brings it back. If some files couldn't be copied or moved, the app lists them with the reason, and you can choose **Show them**, **Try these again** or **Copy the list**.

> **Note**
> Cut, copy and paste use the Windows clipboard, just as Explorer does. Files you copy or cut here can be pasted in Explorer, and files copied or cut in Explorer can be pasted here with <kbd>Ctrl</kbd>+<kbd>V</kbd>. A toast tells you how many items were copied. If the clipboard holds no files, <kbd>Ctrl</kbd>+<kbd>V</kbd> searches with the picture on it, or tells you there's nothing to paste. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> copies the paths of the selected items as text.

## Answer when a name is already there

If the folder already has a file with the same name, the app asks what to do and shows the size and date of both:

- **Skip** leaves the file in the folder alone and doesn't copy the new one.
- **Keep both** gives the incoming file a new name, which the question shows you.
- **Replace** sends the file in the folder to the Windows recycle bin and puts the new one in its place. You only get this choice while deleting is allowed in Settings.

When there's more than one clash, **Do the same for the other 4 clashes** is ticked, so one answer covers them all. Untick it to answer each one separately. <kbd>Esc</kbd> skips just this file, and **Stop copying** or **Stop moving** stops the rest.

## Rename a file or a folder

1. Select it and press <kbd>F2</kbd>, or right-click it and choose **Rename**.
2. Type the new name and press <kbd>Enter</kbd>. Press <kbd>Esc</kbd> to cancel.

The name is checked as you type. If the name is already used in the folder, or has a character Windows doesn't allow, you'll see a message under the field. If you change the ending, say from `.png` to `.jpg`, the app asks first, because this doesn't convert the file. Choose **Change it** or keep the old ending. You can rename only one file or folder at a time.

To make a new folder, press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>N</kbd>, type its name and press <kbd>Enter</kbd>.

## Files that belong together

A video and its subtitles show as one tile, and so do a picture and its metadata files, such as `sea.jpg.xmp` or the `sea.jpg.json` a downloader saved beside `sea.jpg`. The number on the tile says how many files the group holds. The files go together when you move, copy, rename or delete the one you see, and one Undo brings them all back.

- Press the number to see the files. **Show in Explorer** shows them on disk, and **Ungroup** gives each its own tile again.
- To group files yourself, select them in one library folder, right-click and choose **Group as one file**. Then pick the file to show.
- A file that has the name of the one shown, such as `film.en.srt` beside `film.mp4`, gets the new name in a rename. Others keep their own.
- A picture's or a video's metadata files, such as `sea.jpg.xmp` and `sea.jpg.json`, go with it even when they are not grouped, and get its new name: `wave.jpg.json`. The question before a delete counts them.

Choose what is grouped by name in **Settings**, under **Files**. Camera raws with their JPEG are off at first. To see every file on its own, turn off **Groups as one tile** in **View options** on the toolbar.

## Copy files up from subfolders

If a folder's pictures are spread across many subfolders, you can gather copies of them into the folder itself.

1. Right-click the folder and choose **Copy files from subfolders here…**.
2. Wait while the app looks through the subfolders. Nothing is copied yet.
3. Read what it found: **Found**, **Skipped** (files with the same content that are already in the folder) and **Names taken**.
4. Choose what happens **When a name is taken**: **Ask me**, **Keep both** or **Skip**.
5. Press **Copy 12 files**.

The subfolders and their files stay as they are. Excluded subfolders are left out.

## Bring files in from Explorer

Drag files or folders from Explorer onto the open folder, onto a folder among the files or in the sidebar, or onto a tab. Files from Explorer are copied; hold <kbd>Shift</kbd> to move them instead. You can also copy them in Explorer and press <kbd>Ctrl</kbd>+<kbd>V</kbd> in the folder. Files you cut in Explorer are moved.

- If you drop a folder from outside the library onto a library folder, the import with tags opens. You choose the tags first, and then its files are copied.
- A picture dragged in from a web browser is saved into the folder as a new file. If a file with that name is already there, the app asks first.

You can't drag files out of the app into Explorer or another program. To use a file somewhere else, copy it with <kbd>Ctrl</kbd>+<kbd>C</kbd> and paste it there, or press <kbd>Ctrl</kbd>+<kbd>E</kbd> to show it in Explorer.

## Related

- [Importing a folder with tags](import-folder.md)
- [Undo and redo](undo.md)
- [The file log](file-log.md)
