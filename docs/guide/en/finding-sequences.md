---
id: guide.finding-sequences
title: Finding sequences
chapter: Sorting out
lead: The app finds pictures that are the steps of one drawing, like a sketch, the lines and the finished piece. You confirm the ones that are, and step through them in the viewer.
version: 0.1.0
minutes: 4
screens: [boards 117, 124, 125]
---

# Finding sequences

Many references are the steps of one drawing: a sketch, the lines, flat colour, the shading and the final piece. Artists post them as one post with several pages, or save them as `knight_01.png` to `knight_05.png`. The app looks for these in your library folders and suggests them. Nothing becomes a sequence until you say so.

## Where the suggestions are

When the app has found some, **This might be a sequence** shows under **To sort out** in the sidebar, with how many there are. Press it to open the **Sequences** tab.

![The Sequences tab: the suggestions at the left, the one chosen at the right.](../img/en/sequences-tab.png)

1. The suggestions, the surest first. Each row says the sequence's name, its folder, how many steps and how sure the app is.
2. The steps of the one chosen, in their order, each with its role, such as Sketch or Final.
3. Your answers.

The app only suggests pictures it is almost sure about. **Almost sure** and **Likely** say how sure; both are worth a look.

> **Note**
> Sequences are found only in library folders, and only among the pictures of one folder. The app looks again when a folder changes.

## Answer a suggestion

1. Choose a sequence in the list. <kbd>Up</kbd> and <kbd>Down</kbd> move through the list.
2. Look at its steps on the right. <kbd>Left</kbd> and <kbd>Right</kbd> choose a step.
3. If one picture does not belong, press the × in its corner, or <kbd>N</kbd> on the chosen step.
4. Press **Confirm sequence**, or <kbd>A</kbd>. If the pictures are not steps of one drawing at all, press **Not a sequence**, or <kbd>R</kbd>.

The next suggestion is chosen for you, so you can go through the list with the keys alone.

> **Caution: your answers are remembered**
> After **Not a sequence**, those pictures are never suggested together again. If you answered by mistake, press <kbd>Ctrl</kbd>+<kbd>Z</kbd> straight away: every answer is one step of undo.

## Look at it as a film

To see the steps one at a time at full size, press **Open as film**, or <kbd>Enter</kbd>. <kbd>Left</kbd> and <kbd>Right</kbd> go through the steps. You can answer from the film too, and **Add a picture…** adds another picture of the same folder at the end. <kbd>Esc</kbd> takes you back to the Sequences tab.

## Step through a sequence in the viewer

Once a sequence is confirmed, its steps show as a strip above the folder's strip whenever you open one of its pictures.

```keys
Up Down: The step before or after, in this sequence
Left Right: The picture before or after, in the folder
```

In the browse grid each step shows its place in a corner, such as **2 / 5**. To see suggested steps there too, turn on **Show suggested sequences** in **View options** on the toolbar.

> **Tip**
> To change the order, open the viewer's panel at **Sequence** and drag the steps, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Up</kbd> and <kbd>Down</kbd>. Each step's menu sets its role.

## Make one yourself

1. In a folder, pick two or more pictures: <kbd>Ctrl</kbd> and a click adds one, <kbd>Shift</kbd> and a click a run.
2. Right-click one of them and choose **Make a sequence of 4**, or use the same button in the bar at the bottom.

A sequence you make is confirmed at once, in the order of the grid. Its roles come from the names, where the names say them.

## Related

- [Look-alike groups](look-alikes.md): pictures that look alike across all your folders.
- [Metadata files beside the pictures](metadata-files.md): write a sequence into a file other programs can read.
- [Undo and redo](undo.md)
