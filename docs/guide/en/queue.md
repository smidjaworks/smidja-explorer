---
id: guide.queue
title: Background work and the Queue
chapter: Models and descriptions
lead: The app makes thumbnails, reads sources and runs its models in the background, stepping aside when you need the computer. The Queue shows what it is doing, why it waits, and the files it could not process.
version: 0.1.0
minutes: 5
screens: [boards 61, 94, 95, 108, 184]
---

# Background work and the Queue

Everything the app learns about your pictures is worked out in the background: thumbnails, colour palettes, where files came from, and what the models find in them. New and changed files are read as the scans find them, and what is on screen always comes first. The work holds itself when a game is in front, on battery, or when another program needs the graphics card.

## Read the Queue

1. Press the pill at the right of the tabs, which says what the work is doing now, such as **Thumbnails 380 of 900**. <kbd>Ctrl</kbd>+<kbd>J</kbd> opens the Queue too, and so does **Queue** in **Tools**.
2. Read the summary at the top: a sentence about the work, with the one thing to do about it, and four facts: **Light work**, **Models**, **Paused by you** and **Your override**.
3. Read **Background work** below it: one card per kind of work, in groups.

![The Queue: the summary at the top, and a card for each kind of work.](../img/en/queue.png)

```props
New and changed files: Folder scans, thumbnails, sources, colour palettes: in this order for each file
Models: On the graphics card, one batch of 16 at a time
From what the models found: Tags from your examples, suggestions for review, look-alike groups and sequences
Upkeep: Light work on its own schedule, such as the search index and the copy of the library
Started elsewhere: Exports, imports, copying and moving, started from their own screen
```

Each card says its state, such as **Working**, **Waiting** or **Up to date**, how far it has got, and when it last finished. **Now** shows the files each process has in hand this second. **Recent activity** lists the last passes that ended, and **Processed files** the files read since the app started.

> **Tip**
> Tick **Only what needs you** at the left to see only what failed, is held or paused, or waits for an answer. The list at the left jumps to each part of the page.

## Pause and resume

- To pause everything, press **Pause all** in the summary and choose **For an hour** or **Until I resume**.
- To pause one kind, press **Pause** on its card. The models have one pause for all of them: **Pause the models** on their group.
- To go on, press **Resume** on the card, **Resume all** in the summary, or the button on the pill.

A pause by you stays until you resume; **For an hour** ends by itself. The pill says what is paused, such as **1 kind paused by you**.

## Why work is held

Work that is held waits by itself and goes on by itself. The summary and the pill say why:

- **a full-screen program is in front**: a game or a film. Work goes on a while after it closes: 2 minutes, unless you change **Quiet period, seconds** in **Settings** › **Background work** › **Limits**.
- **the computer is on battery**: work goes on when the power is back.
- **another program is using the graphics card**, or a program on your list is running: only the models wait.
- **outside the set hours, until 08:00**: the models work only at the hours you set.

To run the models now anyway, press **Run now**. They then ignore the graphics card, your program list and the hours until the queue is empty, for up to the run-now limit; **Stop** ends it sooner. On battery or with a full-screen program in front, the app asks first.

When only the models are held, the pill and the summary say so, such as **Models held: a full-screen program is in front**, while the light work goes on.

What holds the work is set in **Settings** › **Background work**: **Pause while a full-screen program is in front**, **Pause on battery**, **Pause while another program is using the graphics card**, **Also pause while these programs run**, and **When to work on the graphics card**: **Automatic**, **Only at set hours** or **Only when I say**. **Settings** in the summary goes there.

## When model work rests

If the image engine stops three times in a few minutes while it runs the models, it goes on without them for a while. Thumbnails and the rest of the light work go on; model work rests for 15 minutes. Each rest after that is twice as long, up to 4 hours, and then the models load again by themselves. Nothing is lost.

The status bar says it on every tab, beside **Image engine**, such as **model work rests until 14:35**. The Queue says it at the top, and the image engine's facts say until when and how long the next rest would be; each model's card says **Waiting**.

1. Press **Image engine** in the status bar, which opens the Queue there.
2. Press **Start again** in the banner at the top to load the models now.

**Start again** also sets the next rest back to 15 minutes. A model that stopped the image engine three times on its own is set aside on its own instead: **Try again** on its row in **Settings** › **Models** brings it back.

## Files that could not be processed

When a file cannot be read, it is listed under **Could not be processed**, with its folder, the step that failed, the reason and how many tries. A damaged or unsupported file is listed at once; any other is tried three times first. A file whose drive cannot be reached is tried again when it is back.

1. Pick the files to try again: a click picks one, <kbd>Ctrl</kbd> or <kbd>Shift</kbd> and a click pick several.
2. Press **Try these 3 again** in the bar, or the same button above the list for every file of the step shown.

A damaged or unsupported file fails the same way each time. **Don't try these again** above the list sets such files aside: they leave the list, and the pill no longer counts them as failed. A line under the list says how many are set aside; **Try them again** puts them back in the queue.

A double click, or <kbd>Enter</kbd>, opens the file. **Show in the browser** shows the files picked in a tab of their own.

```keys
Ctrl J: Open the Queue
Ctrl Up: Previous section of the Queue
Ctrl Down: Next section of the Queue
F6: Between the list of sections and the page
```

## Related

- [Models and the GPU pack](models.md)
- [A tour of Settings](settings.md)
- [Descriptions](descriptions.md)
