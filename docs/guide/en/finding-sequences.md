---
id: guide.finding-sequences
title: Finding sequences
chapter: Sorting out
lead: The app finds pictures that are the steps of one drawing, like a sketch, the lines and the finished piece. You confirm the real ones and then step through them in the viewer.
version: 0.1.0
minutes: 4
screens: [boards 117, 124, 125, 126, 127, 128]
---

# Finding sequences

Many references are the steps of one drawing: a sketch, the lines, flat colour, the shading and the final piece. Artists often post them together as one post with several pages, or you save them as `knight_01.png` to `knight_05.png`. The app looks for these in your library folders and suggests them, but nothing becomes a sequence until you say so.

## Where the suggestions are

When the app has found some, **This might be a sequence** appears under **To sort out** in the sidebar, with a count. Press it to open the **Sequences** tab.

![The Sequences tab, with the suggestions on the left and the chosen one on the right.](../img/en/sequences-tab.png)

1. The suggestions, surest first. Each row shows the sequence's name, its folder, how many steps it has and how sure the app is.
2. The steps of the chosen suggestion in order, each with its role, such as Sketch or Final.
3. Your answers.

The app only suggests pictures it's fairly sure about. **Almost sure** and **Likely** tell you how sure, and both are worth a look.

> **Note**
> The app only looks in library folders, and only among the pictures in one folder. When a folder changes, it looks again.

## Answer a suggestion

1. Choose a sequence in the list. <kbd>Up</kbd> and <kbd>Down</kbd> move through the list.
2. Look at its steps on the right. <kbd>Left</kbd> and <kbd>Right</kbd> choose a step.
3. If a picture doesn't belong, press the × in its corner, or press <kbd>N</kbd> on the chosen step.
4. Press **Confirm sequence**, or <kbd>A</kbd>. If the pictures aren't steps of one drawing at all, press **Not a sequence**, or <kbd>R</kbd>.

The app then moves on to the next suggestion, so you can work through the whole list from the keyboard.

> **Caution: your answers are remembered**
> After **Not a sequence**, those pictures are never suggested together again. If you answered by mistake, press <kbd>Ctrl</kbd>+<kbd>Z</kbd> right away. Every answer is one step of undo.

## Look at it as a film

To see the steps one at a time at full size, press **Open as film**, or <kbd>Enter</kbd>. Use <kbd>Left</kbd> and <kbd>Right</kbd> to go through them. You can answer from the film too, and **Add a picture…** adds another picture from the same folder at the end. <kbd>Esc</kbd> takes you back to the Sequences tab.

## Step through a sequence in the viewer

Once you confirm a sequence, its steps appear as a strip above the folder's strip whenever you open one of its pictures.

```keys
Up Down: The step before or after, in this sequence
Left Right: The picture before or after, in the folder
```

In the browse grid, each step shows its place in a corner, such as **2 / 5**. If you want to see suggested steps there too, turn on **Show suggested sequences** in **View options** on the toolbar. **Sequences as one tile** there shows each confirmed sequence as a single tile.

> **Tip**
> To change the order, open the viewer's panel at **Sequence** and drag the steps, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Up</kbd> and <kbd>Down</kbd>. Each step's menu sets its role.

## Make one yourself

1. In a folder, pick two or more pictures. <kbd>Ctrl</kbd>+click adds one picture, and <kbd>Shift</kbd>+click adds a run.
2. Right-click one of them and choose **Make a sequence of 4**, or use the same button in the bar at the bottom.

A sequence you make yourself is confirmed straight away, in the order of the grid. If the file names mention the roles, the steps get them from there.

If a sequence is there already and only misses a picture, select the picture and choose **Add to a sequence…**. When the app didn't suggest pictures you expected, two things help:

- Right-click a library folder and choose **Look for sequences here**. The app looks harder in that folder and may suggest some it's less sure of.
- Select the pictures and choose **Why isn't this a sequence?** to see the clues the app went by.

## Related

- [Look-alike groups](look-alikes.md): pictures that look alike across all your folders.
- [Metadata files beside the pictures](metadata-files.md): write a sequence into a file other programs can read.
- [Undo and redo](undo.md)
