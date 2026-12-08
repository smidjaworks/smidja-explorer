---
id: guide.file-operations
title: Copying, moving and renaming
chapter: Browsing
lead: Copy and move files and folders with the keys or by dragging, and decide what happens when a name is already there. Rename a file, gather files up from subfolders, and bring files in from Explorer.
version: 0.1.0
minutes: 5
screens: [boards 15, 23, 55, 104]
---

# Copying, moving and renaming

The app copies, moves and renames files as Explorer does, and the files in your library follow along: their tags and answers go with them. Every change is written in the file log, and each is one step of undo.

## Copy and move

1. Select the files and folders.
2. Press <kbd>Ctrl</kbd>+<kbd>C</kbd> to copy them, or <kbd>Ctrl</kbd>+<kbd>X</kbd> to move them. What you cut is dimmed until you paste it; <kbd>Esc</kbd> calls it off.
3. Open the folder they go to and press <kbd>Ctrl</kbd>+<kbd>V</kbd>. To paste into a folder without opening it, right-click it and choose **Paste into this folder**.

You can also drag the selection onto a folder, in the files or in the sidebar. A drag moves; hold <kbd>Ctrl</kbd> to copy instead. The label by the pointer says which it will do, and where.

While a copy or a move runs, a window says how far it is: **Stop** stops it, keeping what is already copied or moved, **Hide** puts it away as a small pill at the bottom, and the pill's **Show** brings it back. If some files could not be copied or moved, the app lists them with the reason: **Show them**, **Try these again** or **Copy the list**.

> **Note**
> Cut, copy and paste use the Windows clipboard, as Explorer does: files you copy or cut here paste in Explorer, and files copied or cut in Explorer paste here with <kbd>Ctrl</kbd>+<kbd>V</kbd>. A toast says how many items were copied. When the clipboard holds no files, <kbd>Ctrl</kbd>+<kbd>V</kbd> searches with a picture on it, or says that there is nothing to paste. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>C</kbd> copies the paths of what is selected, as text.

## Answer when a name is already there

When a file of the same name is already in the folder, the app asks, saying the size and date of both:

- **Skip** leaves the one in the folder and does not copy this one.
- **Keep both** gives the one arriving a new name, which the question shows.
- **Replace** sends the one in the folder to the Windows recycle bin and puts the new one in its place. It is offered only while deleting is allowed in Settings.

With more than one clash, **Do the same for the other 4 clashes** is ticked, so one answer does for all; untick it to answer each. <kbd>Esc</kbd> skips this file only, and **Stop copying** or **Stop moving** stops the rest.

## Rename a file or a folder

1. Select it and press <kbd>F2</kbd>, or right-click it and choose **Rename**.
2. Type the new name and press <kbd>Enter</kbd>. <kbd>Esc</kbd> cancels.

The name is checked as you type: a name already in the folder, or a character Windows does not allow, is said under the field. If you change the ending, such as `.png` to `.jpg`, the app asks first, because the file itself is not converted: **Change it**, or keep the old ending. One file or folder is renamed at a time.

To make a folder, press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>N</kbd>, type its name and press <kbd>Enter</kbd>.

## Copy files up from subfolders

When a folder's pictures are spread over many subfolders, you can gather copies of them in the folder itself.

1. Right-click the folder and choose **Copy files from subfolders here…**.
2. Wait while the app looks through the subfolders. Nothing is copied yet.
3. Read what it found: **Found**, **Skipped** (files already in the folder, with the same content) and **Names taken**.
4. Choose what happens **When a name is taken**: **Ask me**, **Keep both** or **Skip**.
5. Press **Copy 12 files**.

The subfolders and their files stay as they are. Excluded subfolders are left out.

## Bring files in from Explorer

Drag files or folders from Explorer onto the open folder, a folder in the files or the sidebar, or a tab. Files from Explorer are copied; hold <kbd>Shift</kbd> to move them instead. Or copy them in Explorer and press <kbd>Ctrl</kbd>+<kbd>V</kbd> in the folder: files cut in Explorer are moved.

- A folder from outside the library dropped on a library folder opens the import with tags: you choose the tags first, then its files are copied.
- A picture dragged from a web browser is saved into the folder as a new file. If its name is already there, the app asks first.

Dragging from the app out to Explorer or another program is not possible. To use a file elsewhere, copy it with <kbd>Ctrl</kbd>+<kbd>C</kbd> and paste it there, or press <kbd>Ctrl</kbd>+<kbd>E</kbd> to show it in Explorer.

## Related

- [Importing a folder with tags](import-folder.md)
- [Undo and redo](undo.md)
- [The file log](file-log.md)
