---
id: guide.duplicates
title: Clearing out duplicates
chapter: Sorting out
lead: The app finds files that are copies of one another in your library folders. You choose the copy to keep; the others go to the recycle bin, and their tags and notes move to the one kept.
version: 0.1.0
minutes: 5
screens: [boards 12, 50, 51, 107]
---

# Clearing out duplicates

The same picture often ends up in two or three folders: saved twice, downloaded again, or resized for a post. The app compares every file in your library folders once the background work has read it, and puts the copies of one picture together. No model is needed. Nothing goes anywhere until you say so.

## Find the copies

1. Press **Duplicates** under **To sort out** in the sidebar, or open **Tools** and choose **Duplicates**. <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>U</kbd> opens it too.
2. Choose a group in the list at the left.

The list has two parts. **The same file** holds copies that are identical, byte for byte. **The same picture** holds copies that look the same but differ as files: another size, format or compression. Above the list, **Which duplicates** shows one part or both, **Find a file name** finds a group by the name of any of its copies, and **Folder** keeps the groups of one library folder. **Look again** compares the files again.

> **Note**
> Files are compared once the background work has read them, so more groups may show later. A group you answered is not shown again.

## Keep the copy suggested

Each copy is a card with its picture, its folder, size, since when it is on this disk, its tags, note and source. One copy is marked to keep, with the reason under its picture, such as **The one kept · suggested: the largest file**. The app suggests the largest file; then one with tags or a note; then the one longest on this disk.

![Duplicates: the groups at the left, and the copies of the one chosen, one of them marked to keep.](../img/en/duplicates-group.png)

1. Look at the copies. A double click, or <kbd>Enter</kbd>, opens one in the viewer.
2. Check what the copy kept gets from the others, under the cards: the tags it lacks, their notes and their sources.
3. Press **Move the other 2 to the recycle bin**, and confirm with **Move 2 copies**.

The copies moved stay in the group as **In the recycle bin** until you choose another group.

With **The same file** shown, **Keep the suggested copy in all 12 exact groups…** does this for every exact group at once, after one question with the totals. A toast says how many copies moved and from how many groups, and how many stayed where they were because the recycle bin refused them or they changed on disk. **Undo** in it brings them all back.

## Choose another copy, or answer one at a time

To keep another copy, press **Keep this one instead** on its card. It is then **The one kept · your choice**, and the tags of the others go to it.

Each card also has its own answers:

- **Don't remove** keeps that copy where it is, beside the one kept.
- **To the recycle bin** moves that copy alone, after a question.
- **Not a duplicate**, in a group of the same picture, takes a copy out of the group: it is a different picture after all.

To answer several at once, pick them as in a folder: a click picks one, <kbd>Ctrl</kbd> and a click adds one, <kbd>Shift</kbd> and a click a run. From two picked, a bar offers **Don't remove these 2**, **Keep only these 2**, **Move these 2 to the recycle bin** and **Not duplicates**. **Keep only these 2** keeps the copies picked and moves the rest.

```keys
Arrows: Choose a copy
Shift Arrows: Select a run
Space: Select or unselect
D: Don't remove the selected
Del: Move the selected to the recycle bin
N: Not duplicates
M: Move the others to the recycle bin
Shift D: Keep all
J K: Next or previous group
Enter: Open the file
```

## Keep them all

When every copy has a reason to be where it is, press **Keep all**, or <kbd>Shift</kbd>+<kbd>D</kbd>. Nothing moves, and the group leaves the list.

> **Caution: your answers are remembered**
> After **Keep all**, **Don't remove** or **Not a duplicate**, those copies are not offered again. Each answer is one step of undo, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes it back.

## What goes to the recycle bin

Copies go only to the Windows recycle bin, one at a time, never deleted for good. Before any copy goes, its tags, note and sources move to the copy kept; a tag on both keeps the stronger state.

- <kbd>Ctrl</kbd>+<kbd>Z</kbd>, or **Undo** in the toast, brings the copies back where they were, with their tags and notes.
- A copy put back from the recycle bin by hand comes back without them: they stay on the copy kept.
- A copy that changed on disk since the list was made, or that Windows could not move, stays where it was. A table after the move says what became of each.

Moving files to the recycle bin is off until you allow it. While it is off, a banner says so and **Open Settings** goes to **Settings** › **Files**, where **Allow deleting files** turns it on. **Don't remove**, **Keep all** and **Not a duplicate** work either way.

## Related

- [Look-alike groups](look-alikes.md): different pictures that look alike, which are never deleted.
- [Deleting and the recycle bin](deleting.md)
- [Undo and redo](undo.md)
