---
id: guide.queue
title: Background work and the Queue
chapter: Models and descriptions
lead: The app makes thumbnails, reads sources and runs its models in the background, and steps aside when you need the computer. The Queue shows what it's doing, why it's waiting, and which files it couldn't process.
version: 0.1.0
minutes: 5
screens: [boards 61, 94, 95, 108, 184]
---

# Background work and the Queue

Everything the app learns about your pictures is worked out in the background: thumbnails, colour palettes, where files came from, and what the models find in them. New and changed files are read as the folder scans find them, and whatever is on screen always comes first. The work pauses itself when a game is in front, when the computer is on battery, or when another program needs the graphics card.

## Read the Queue

1. Press the pill to the right of the tabs. It shows what the work is doing now, such as **Thumbnails 380 of 900**. You can also open the Queue with <kbd>Ctrl</kbd>+<kbd>J</kbd>, or with **Queue** in **Tools**.
2. Read the summary at the top. It's one sentence about the work, with the one thing you might do about it, plus four facts: **Light work**, **Models**, **Paused by you** and **Your override**.
3. Look through **Background work** below it, which has one card for each kind of work, in groups.

![The Queue: the summary at the top, and a card for each kind of work.](../img/en/queue.png)

```props
New and changed files: Folder scans, thumbnails, sources and colour palettes, in that order for each file
Models: On the graphics card, in batches of 16
From what the models found: Tags from your examples, suggestions for review, look-alike groups and sequences
Upkeep: Light work on its own schedule, such as the search index and the copy of the library
Started elsewhere: Exports, imports, copying and moving, started from their own screens
```

Each card shows its state, such as **Working**, **Waiting** or **Up to date**, how far it has got, and when it last finished. **Now** shows the files each process is handling at this moment. **Recent activity** lists the last passes that finished, and **Processed files** lists the files read since the app started.

> **Tip**
> Tick **Only what needs you** on the left to see only what failed, is held or paused, or is waiting for your answer. The list on the left jumps to each part of the page.

## Pause and resume

- To pause everything, press **Pause** in the summary and choose **Pause for an hour** or **Pause until I resume**.
- To pause one kind of work, press **Pause** on its card. The models share one pause: **Run models only when I say** on their group, the same choice as in the summary's **Pause** menu.
- To carry on, press **Resume** on the card, **Resume all** in the summary, or the button on the pill.

A pause you set lasts until you resume, except **Pause for an hour**, which ends by itself. The pill tells you what's paused, such as **2 kinds paused by you**.

## Why work is held

Held work waits and resumes by itself. The summary and the pill tell you why:

- **a full-screen program is in front**: a game or a film. Work resumes a little while after it closes, 2 minutes unless you change **Quiet period, seconds** in **Settings** › **Background work** › **Limits**.
- **the computer is on battery**: work resumes when the power is back.
- **another program is using the graphics card**, or a program on your list is running: only the models wait.
- **outside the set hours, until 08:00**: the models only work during the hours you set.

To run the models right away anyway, press **Run now**. They then ignore the graphics card, your program list and the hours until the queue is empty, up to the run-now limit. **Stop** ends it sooner. If the computer is on battery or a full-screen program is in front, the app asks first.

When only the models are held, the pill and the summary say so, such as **Models held: a full-screen program is in front**, and the light work carries on.

You choose what holds the work in **Settings** › **Background work**: **Pause while a full-screen program is in front**, **Pause on battery**, **Pause while another program is using the graphics card**, **Also pause while these programs run**, and **When to work on the graphics card**, which can be **Automatic**, **Only at set hours** or **Only when I say**. The **Settings** button in the summary takes you there.

## When model work rests

If the image engine stops three times within a few minutes while running the models, it carries on without them for a while. Thumbnails and the rest of the light work continue, but model work rests for 15 minutes. Each rest after that is twice as long, up to 4 hours, and then the models load again by themselves. Nothing is lost.

The status bar shows this on every tab, next to **Image engine**, such as **model work rests until 14:35**. The Queue shows it at the top, the image engine's facts say until when and how long the next rest would be, and each model's card says **Waiting**.

1. Press **Image engine** in the status bar to open the Queue at that part.
2. Press **Start again** in the banner at the top to load the models now.

**Start again** also resets the next rest to 15 minutes. If one particular model stopped the image engine three times, only that model is set aside instead. **Try again** on its row in **Settings** › **Models** brings it back.

## Files that could not be processed

When a file can't be read, it's listed under **Could not be processed**, with its folder, the step that failed, the reason and how many tries were made. A damaged or unsupported file is listed straight away; any other file is tried three times first. A file on a drive that can't be reached is tried again when the drive is back.

1. Select the files to try again. A click selects one, and <kbd>Ctrl</kbd> or <kbd>Shift</kbd> with a click selects several.
2. Press **Try these 3 again** in the bar, or the same button above the list to retry every file for the step shown.

A damaged or unsupported file fails the same way every time. **Don't try these again** above the list sets such files aside: they leave the list, and the pill stops counting them as failed. A line under the list says how many are set aside, and **Try them again** puts them back in the queue.

Double-click a file, or press <kbd>Enter</kbd>, to open it. **Show in the browser** shows the selected files in a tab of their own.

```keys
Ctrl J: Open the Queue
Ctrl Up: Previous section of the Queue
Ctrl Down: Next section of the Queue
F6: Switch between the list of sections and the page
```

## Related

- [Models and the GPU pack](models.md)
- [A tour of Settings](settings.md)
- [Descriptions](descriptions.md)
