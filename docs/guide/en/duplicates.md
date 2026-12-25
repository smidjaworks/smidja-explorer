---
id: guide.duplicates
title: Clearing out duplicates
chapter: Sorting out
lead: The app finds files in your library folders that are copies of one another. You choose which copy to keep. The others go to the recycle bin, and their tags and notes move to the one you keep.
version: 0.1.0
minutes: 5
screens: [boards 12, 50, 51, 107]
---

# Clearing out duplicates

The same picture often ends up in two or three folders because you saved it twice, downloaded it again or resized it for a post. Once the background work has read a file, the app compares it with every other file in your library folders and groups the copies of each picture together. This doesn't need a model. Nothing is moved until you say so.

## Find the copies

1. Press **Duplicates** under **To sort out** in the sidebar, or open **Tools** and choose **Duplicates**. You can also press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>U</kbd>.
2. Choose a group in the list on the left.

The list has two parts. **The same file** holds copies that are identical, byte for byte. **The same picture** holds copies that look the same but are different files, for example a different size, format or compression. Above the list, **Which duplicates** shows one part or both, **Find a file name** finds a group by the name of any of its copies, and **Folder** limits the list to one library folder. **Look again** compares the files again.

> **Note**
> Files are compared only after the background work has read them, so more groups may appear later. A group you've already answered isn't shown again.

## Keep the copy suggested

Each copy is a card showing its picture, folder, size, how long it has been on this disk, and its tags, note and source. One copy is marked to keep, with the reason under its picture, such as **The one kept · suggested: the largest file**. The app suggests the largest file first, then one with tags or a note, then the one that has been on this disk longest.

![Duplicates: the groups on the left, and the copies in the chosen group, one of them marked to keep.](../img/en/duplicates-group.png)

1. Look at the copies. Double-click one, or press <kbd>Enter</kbd>, to open it in the viewer.
2. Under the cards, check what the kept copy will get from the others: tags it doesn't have yet, their notes and their sources.
3. Press **Move the other 2 to the recycle bin**, then confirm with **Move 2 copies**.

The moved copies stay in the group, marked **In the recycle bin**, until you choose another group.

When **The same file** is shown, **Keep the suggested copy in all 12 exact groups…** does the same for every exact group at once, after a single question showing the totals. A toast then tells you how many copies moved and from how many groups. It also says how many stayed put, because the recycle bin refused them, they changed on disk, or the copy to keep was missing or had changed. **Undo** in the toast brings them all back.

## Choose another copy, or answer one at a time

To keep a different copy, press **Keep this one instead** on its card. It's then marked **The one kept · your choice**, and the tags from the others go to it.

Each card also has its own answers:

- **Don't remove** leaves that copy where it is, beside the one you keep.
- **To the recycle bin** moves only that copy, after asking you first.
- **Not a duplicate**, in a group of the same picture, takes the copy out of the group because it's a different picture after all.

To answer for several copies at once, select them as you would in a folder: click to pick one, <kbd>Ctrl</kbd>+click to add one, and <kbd>Shift</kbd>+click to pick a run. Once two are picked, a bar offers **Don't remove these 2**, **Keep only these 2**, **Move these 2 to the recycle bin** and **Not duplicates**. **Keep only these 2** keeps the picked copies and moves the rest.

```keys
Arrows: Choose a copy
Shift Arrows: Select a run
Space: Select or unselect
D: Don't remove the selected copies
Delete: Move the selected copies to the recycle bin
N: Not duplicates
M: Move the others to the recycle bin
Shift D: Keep all
J K: Next or previous group
Enter: Open the file
```

## Keep them all

If every copy has a good reason to be where it is, press **Keep all** or <kbd>Shift</kbd>+<kbd>D</kbd>. Nothing moves, and the group leaves the list.

> **Caution: your answers are remembered**
> After **Keep all**, **Don't remove** or **Not a duplicate**, those copies aren't offered again. Each answer is one step of undo, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes it back.

## What goes to the recycle bin

Copies only ever go to the Windows recycle bin, one at a time. They're never deleted for good. Before a copy goes, its tags, note and sources move to the copy you keep. If both have the same tag, the stronger state wins. Its place in a sequence and your answers about it move too.

- <kbd>Ctrl</kbd>+<kbd>Z</kbd>, or **Undo** in the toast, puts the copies back where they were, with their tags and notes.
- If you restore a copy from the recycle bin yourself, it comes back without them, because they stay on the kept copy.
- A copy that changed on disk after the list was made, or that Windows couldn't move, stays where it is. If the copy you keep is no longer on disk or has changed, nothing moves. After the move, a table shows what happened to each one.

Moving files to the recycle bin is off until you allow it. While it's off, a banner tells you so, and **Open Settings** takes you to **Settings** › **Files**, where **Allow deleting files** turns it on. **Don't remove**, **Keep all** and **Not a duplicate** work either way.

## Related

- [Look-alike groups](look-alikes.md): different pictures that look alike. These are never deleted.
- [Deleting and the recycle bin](deleting.md)
- [Undo and redo](undo.md)
