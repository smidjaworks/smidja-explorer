---
id: guide.selecting
title: Selecting several
chapter: Browsing
lead: Select several files with the mouse or the keyboard, then act on all of them at once from the bar at the bottom. In Review, ticks work the same way.
version: 0.1.0
minutes: 3
screens: [boards 109, 112, 113, 169]
---

# Selecting several

Every grid and list of files in the app selects the same way Explorer does. What you can do with the selection is in the bar at the bottom, with the same buttons in the same order on every screen.

## Select with the mouse and the keys

- A click selects just that file.
- <kbd>Ctrl</kbd> and a click adds a file to the selection, or takes it out.
- <kbd>Shift</kbd> and a click selects everything from the last file you picked to this one.
- <kbd>Ctrl</kbd>+<kbd>A</kbd> selects every file, and <kbd>Esc</kbd> clears the selection.

In a grid of files, the arrow keys move only the cursor, so you can look around without losing your selection.

```keys
Arrows: Move the cursor
Shift Arrows: Select a run of files
Space: Select or unselect the file under the cursor
Ctrl A: Select all
Esc: Select none
```

> **Tip**
> If you've cut files with <kbd>Ctrl</kbd>+<kbd>X</kbd>, the first <kbd>Esc</kbd> cancels the cut and the second one clears the selection.

## Use the bar at the bottom

As soon as a file is selected, a bar appears at the bottom of the grid showing how many are selected out of how many, such as **3 of 120 selected**. Its buttons act on every selected file:

![The bar at the bottom, with one file of 18 selected.](../img/en/selection-bar.png)

- **Copy to…**, **Move to…** and **Move to the recycle bin**, in a folder or a collection. In a collection too, the last one is about the file itself; to only take files out of the collection, press <kbd>Delete</kbd> or right-click them.
- **Tags** and, in a folder, **Compare** for two to four files.
- **Find similar**, or **Find images like these** for several.
- **Add to favourites** and **Add to a collection**.
- **Make a sequence of 3**, **Add to a sequence…** and **Why isn't this a sequence?**, in a folder.
- **Group as one file**, or **Ungroup** for files that are a group already, in a folder.
- **Mark as NSFW**.
- **Suggest tags** and **Describe now**, when the models for them are in use.
- **Write metadata files…** and **Copy path**.
- **Show in Explorer**, when one file is selected.

When the window is narrow, the buttons that don't fit move under **More**. **Clear**, at the end, clears the selection. Right-click the selection for the same actions and a few more, such as **Cut**, **Copy** and **Rename**.

## Tick a run in Review

In Review and in Images for a tag, files have ticks instead. A tick is an answer you're putting together, and some files start out ticked. The keys are the same, except that a run takes the state of the file you ticked or unticked last.

```keys
Space: Tick or untick
Shift Click: Tick or untick a run
Shift Arrows: Tick a run with the arrow keys
Ctrl A: Tick all
```

Answers such as Confirm and Reject apply to every ticked file. <kbd>Esc</kbd> never clears ticks in Review, so a stray key press won't lose your work.

## Related

- [Answering suggested tags in Review](review.md)
- [Copying, moving and renaming](file-operations.md)
- [Pins, favourites and collections](collections.md)
