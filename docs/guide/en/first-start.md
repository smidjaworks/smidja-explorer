---
id: guide.first-start
title: The first start
chapter: Getting started
lead: Where the app keeps your library, how to add your first library folder, and what the app does in the background and at start-up while it gets to know your pictures.
version: 0.1.0
minutes: 4
screens: [boards 14, 16, 44, 177]
---

# The first start

The first time the app opens, it shows your Pictures folder. You can browse any folder straight away, thumbnails included. To tag and search your references, though, you need to tell the app which folders hold them. Those become your library folders.

## Where your library is kept

Your tags, notes, answers and thumbnails are kept in the app's own data folder, separate from your pictures. At first it's a folder called `reflib` in your AppData folder. Your pictures are never moved into it.

To keep it somewhere else, such as on a faster or larger drive:

1. Open **Settings**, then **Storage**.
2. Under **Data folder**, press **Move**.
3. Choose an empty folder.
4. Press **Move and restart**.

The app restarts and copies everything to the new folder. The old folder is left as it is; the app never deletes it.

> **Tip**
> An SSD is the best place for the data folder, because thumbnails then show up faster as you scroll.

## Add your first library folder

Until you have a library folder, the open folder shows a card, **Start with a library folder**. It explains what a library folder is and where the app keeps what it learns about your pictures.

- Press **Make Pictures a library folder** to turn the open folder into one. If you open another folder first, the button says **Make this folder a library folder**.
- Or press **Add another folder…** and choose the folder that holds your references.
- If you want the data folder somewhere else, press **Change…** next to its current location now, before adding the first folder. Moving it later means copying everything.

![A folder outside the library at the first start, with a card offering to make it a library folder.](../img/en/first-start.png)

The folder appears under **Library folders**, and a note says **Folder added to the library. Its thumbnails are made in the background**. Everything inside it is part of the library, subfolders included. The card goes away once you have a library folder.

To add more later, press the menu button next to **Library folders** in the sidebar and choose **Add a library folder…**. Or just open the folder: a folder outside the library says **This folder is not in the library. It shows thumbnails only: no tags and no search by content.** Press **Add to library** next to that message.

## What happens in the background first

The app goes through the new folder and makes a thumbnail of every picture. In a large library this takes a while, so it happens in the background, in the Queue. Whatever is on screen is always done first, so the folder you're looking at fills in right away.

The pill in the tab strip, next to **Tools**, shows the progress, such as **Thumbnails 1,200 of 8,400**. Press **Pause** on it to stop the work for a while, and **Resume** to carry on. The work also waits on its own while a full-screen program, such as a game, is in front.

Suggested tags, find similar and search by meaning need models, which you download only if you want them. Everything else works without them.

## What the start-up window says

Usually the app opens straight into your folders. Sometimes a small window shows first:

- **Checking the library**: after an update, or if the app didn't close properly last time, it checks the library's file before opening it. Nothing is changed.
- **Updating the library**: a new version is bringing the library up to date. A copy of it is saved first.
- **The data folder cannot be reached**: the drive with the data folder may be unplugged. Plug it in and press **Try again**, or choose **Choose another data folder**.

> **Note**
> If the data folder is missing, the app waits for it rather than starting an empty library. Your tags and notes live in that folder.

If the check finds the library's file damaged, the window tells you and offers ways forward: the newest copy of the library that passes its check, or a new library, filled from your last export if you have one. **Open it anyway** opens the damaged file as it is; that isn't advised, because some tags or notes may read wrong or be lost. It isn't offered when the file is too damaged to open, or when this version would have to update it first. Nothing is deleted; the damaged file stays in the data folder.

## Related

- [Library folders and other folders](library-folders.md)
- [Finding your way around](window.md)
- [Background work and the Queue](queue.md)
