---
id: guide.file-log
title: The file log
chapter: Keeping things safe
lead: The app writes down every change it makes to your files, before and after it happens. The File log tab lets you look them up by day, by file and by how each change ended.
version: 0.1.0
minutes: 4
screens: [boards 56, 62]
---

# The file log

Every copy, move, rename, new folder and trip to the recycle bin goes into the file log, with the time, what asked for it and how it ended. If the app can't write to the log, it doesn't make the change: copying, moving, renaming and deleting wait, but you can still browse. The log also records changes other programs made in your library folders.

## Read every change to your files

1. Open **Tools** and choose **File log**.
2. Choose an entry in the list. <kbd>Up</kbd> and <kbd>Down</kbd> move through it.

The newest entries are at the top, with the columns **Time**, **What was done**, **File**, **By**, **Result** and **Took**. On the right is everything the log knows about the selected entry, with **Show the file in Explorer** and **Show its step in History**. It works the other way round too: a step's menu in **History** has **Show in the file log**, which lists only that step's entries.

![The file log: the day's entries, and on the right everything the log says about the selected one, a file moved outside the app.](../img/en/file-log.png)

Above the list, a summary counts the day's entries by what was done and how they ended. Press a result, such as **3 failed**, to show only those entries.

## Find a change by day

1. Press **Day** and choose a day or a span: **The last 7 days**, **The last 30 days** or **All the log keeps**.
2. To pick the days yourself, choose **Choose days…**, fill in **From** and **To**, and press **Show**.

The arrows next to **Day** go to the previous or next day.

## Find a change by file or by who made it

1. Type into **Part of a path**, such as a folder's name or `knight`.
2. Narrow it down with **What**, **Result** and **By**. **What** can show **Every change outside the app**, meaning changes other programs made in your library folders.
3. Press **Clear the filters** to see everything again.

**By** tells you whether you asked for the change, such as **You: rename**, or a part of the app did, such as **Copy and move** or **Import from a folder**.

## How long it is kept, and reads

1. Press **Settings** at the top of the tab, or open **Settings** › **Files**.
2. Under **File log**, choose what **Reads** records.

```props
Off: Only changes are recorded. This is the default.
Counted: Also, once a minute, how many files each part of the app looked at and read.
Every read: A line for every file looked at or read. Meant for tracking down a fault, and it fills the log quickly.
```

The log stays on this computer. It holds paths and sizes, never the contents of your files. The app only ever adds to it: after 10 MB it starts a new file, and it keeps ten files, dropping the oldest. Next to **Open the file log**, **Show in Explorer** shows you the files, which any text editor can open.

> **Tip**
> Turn **Every read** off again once you've found the fault. A full pass through the library writes about one line per picture, so in a large library the oldest entries disappear much sooner.

## Related

- [Undo and redo](undo.md)
- [Deleting and the recycle bin](deleting.md)
- [Privacy](privacy.md)
