---
id: guide.file-log
title: The file log
chapter: Keeping things safe
lead: Every change the app makes to your files is written down before and after it happens. The File log tab lets you read it by day, by file and by how each change ended.
version: 0.1.0
minutes: 4
screens: [boards 56, 62]
---

# The file log

Each copy, move, rename, new folder and trip to the recycle bin is written in the file log, with when, what asked for it and how it ended. If the app cannot write the log, it does not make the change: copying, moving, renaming and deleting wait, while browsing still works. The log also notes what other programs changed in your library folders.

## Read every change to your files

1. Open **Tools** and choose **File log**.
2. Choose an entry in the list. <kbd>Up</kbd> and <kbd>Down</kbd> move through it.

The newest entries are at the top, with **Time**, **What was done**, **File**, **By**, **Result** and **Took**. At the right is everything the log says of the entry chosen, with **Show the file in Explorer** and **Show its step in History**. From the other side, a step's menu in **History** has **Show in the file log**, which lists only that step's entries.

![The file log: the day's entries, and at the right all the log says of the one chosen, a file moved outside the app.](../img/en/file-log.png)

Above the list, a summary counts the day's entries by what was done and by how they ended. Press one of the results, such as **3 failed**, to show only those.

## Find a change by day

1. Press **Day** and choose a day or a span: **The last 7 days**, **The last 30 days** or **All the log keeps**.
2. To pick the days yourself, choose **Choose days…**, fill in **From** and **To**, and press **Show**.

The arrows beside **Day** go to the day before or after.

## Find a change by file or by who made it

1. Type into **Part of a path**, such as a folder's name or `knight`.
2. Narrow it with **What**, **Result** and **By**. **What** can show **Every change outside the app**, the changes other programs made in your library folders.
3. Press **Clear the filters** to see everything again.

**By** says whether you asked for it, such as **You: rename**, or a part of the app did, such as **Copy and move** or **Import from a folder**.

## How long it is kept, and reads

1. Press **Settings** at the top of the tab, or open **Settings** › **Files**.
2. Under **File log**, choose what **Reads** writes down.

```props
Off: Only changes are written. The default.
Counted: Also, once a minute, how many files each part of the app looked at and read.
Every read: A line for every file looked at or read. For finding a fault; it fills the log fast.
```

The log stays on this computer and holds paths and sizes, never what is in your files. The app only adds to it: past 10 MB a new file starts, and of ten the oldest goes. Beside **Open the file log**, **Show in Explorer** shows the files; any text editor opens them.

> **Tip**
> Turn **Every read** off again once you have found the fault. A full look through the library writes about one line per picture, so in a large library the oldest entries go much sooner.

## Related

- [Undo and redo](undo.md)
- [Deleting and the recycle bin](deleting.md)
- [Privacy](privacy.md)
