---
id: guide.settings
title: A tour of Settings
chapter: Settings
lead: What each section of Settings holds, in the order the list shows them. Every choice is saved as soon as you make it.
version: 0.1.0
minutes: 6
screens: [boards 7, 70, 98, 162, 176, 184, 227]
---

# A tour of Settings

Settings opens in a tab of its own. Open **Tools** and choose **Settings**, or press <kbd>Ctrl</kbd>+<kbd>,</kbd>. The sections are listed on the left in four groups: **Library**, **Models and work**, **Data** and **App**. To find a setting by name, type in **Search settings** above the list, or press <kbd>Ctrl</kbd>+<kbd>F</kbd>. There's no Save button, because each choice is kept straight away. Press <kbd>Esc</kbd> to close the tab.

![Settings, with its sections on the left, open at Folders.](../img/en/settings.png)

## Folders

**Library folders** lists the folders whose files are tagged and searched. For each one you see how many files it holds and whether it's being scanned or watched. **Add a folder** adds a new one. **Remove from library…** stops tagging and searching a folder but leaves its files on disk. The switches below show hidden and system files, files you marked NSFW, and the app's own metadata files. Further down, **Excluded from the library** lists the folders and names that are left out, such as `*.tmp`. **Hidden notes** lists the folders where you closed the note saying they aren't in the library, each with **Show again**. See [Library folders and other folders](library-folders.md).

## Files

**Allow deleting files** lets <kbd>Delete</kbd> move files to the recycle bin. While it's off, the app can't remove any file. **File log** sets how much of the app's file reading is written down, and **Open the file log** shows it.

**Files grouped by their names** keeps files that belong together on one tile, and they go together when you move, copy, rename or delete them: **Subtitles with their video**, **Metadata files with their picture** and **Camera raw with its JPEG**, which is off at first.

## Tags

**Which tags show, kind by kind** lets you decide, for each kind, whether its tags appear among the most used in the sidebar, on the tiles and in the viewer. Below that are the tags **Shown first**, the tags **Left out of the most used**, and **The kinds in order**. **Back to the defaults** resets what you chose for each kind and leaves these lists as they are. See [Choosing which tags show where](tag-display.md).

## Browsing

How a folder opens. **Default order** is the sort order every folder uses unless you've sorted it yourself. **Group by date** puts a folder's files under headings by date, and **Tile size** sets how large the tiles are in every grid.

## Sidebar

**The sidebar's sections** lists the sections in the order they appear, each set to **Open** or **Folded**. Tick a hidden section to show it again. **Inside the sections** sets the order of the rows in each one: **By name**, **By count** or **Your order**.

## Viewer

**The panel's parts** lists the parts of the viewer's panel in order. You can set each one to **Open at first** or **Folded at first**, and choose which to hide. **Show the navigator while the picture is larger than the stage** puts a small map of the picture in a corner while you zoom in. See [The viewer](viewer.md).

## Models

This section covers the graphics card, the GPU pack, the models folder and a model server, and lists each model by what it's for. You can download a model, choose which one is active, and check for new ones. **Descriptions** can describe the whole library in the background. See [Models and the GPU pack](models.md).

## Background work

Here you choose when background work steps aside: **Pause while a full-screen program is in front** and **Pause on battery**. **The graphics card** has the switch for when another program is using the card, the list of programs to pause for, and **When to work on the graphics card**: **Automatic**, **Only at set hours** or **Only when I say**. **Limits** are the numbers that decide when the work steps aside. **Sequences** says whether the app looks for sequences by what your answers taught it or by the rules it started with, and **Go back to the starting rules** returns to those. See [Background work and the Queue](queue.md).

## Backup and transfer

**Copies of the library** sets up the copies made in the background, and restores the library from one. **Export the library** writes your tags, notes and collections to one file, to bring the library to another computer, and **Add from an export** adds what such a file holds. **Import a folder, with tags** copies a folder of pictures into the library, with tags you choose. **Check the library** runs a full check of the library's file. See [Copies of the library](library-copies.md), [Export and import](export.md) and [Importing a folder with tags](import-folder.md).

## Thumbnails

Here you set the **Thumbnail size** and **Thumbnail quality**, turn **Play animations in the grid** and **Play videos in the grid** on or off, and choose when to **Clean up thumbnails**. Changing the size or the quality remakes the thumbnails in the background.

**Video support** shows the ffmpeg the app reads videos with. With it, a video has one of its frames as its picture, its length on the tile, and a short silent preview when you point at it. Without it, videos keep a plain tile. If ffmpeg is already installed on your computer, the app uses it by itself. If not, **Download…** gets it, about 78 MB, and you can remove it again with **Remove…**. When an update of the app brings a newer ffmpeg, **Update…** gets it; the one you have is used until the new one is ready.

## Storage

The **Data folder** is where your tags, notes and thumbnails are kept, with **Open** and **Move** buttons. The rest of the section shows what the library takes up on disk, all in one place: **Free space** on each drive, **The app's own files**, **Your pictures** by folder and by format, and **What can be won back**. It's measured in the background, and **Measure again** measures it afresh.

## Window and tray

**When the window is closed** sets whether the app should **Keep running in the tray** or **Quit**. **Start with Windows, in the tray** stays off until you turn it on.

## Appearance

The **Theme** can be **Paper**, **Graphite** or **Same as Windows**. **Spacing in the grids** can be **Comfortable** or **Compact**: Compact puts the pictures closer together, with one line under each, and changes nothing else.

## Language

**Language of the app** can be **Same as Windows**, **English** or **Čeština**. The change takes effect at once. See [Choosing the language](language.md).

## Privacy

This section sets what must never be sent to an assistant, by folder and by tag. It also has the **Sent list**: how many files were sent to each assistant and given to each extension. Below it, **Requests to the internet** lists the requests the app made in the last 90 days. See [Privacy](privacy.md).

## Assistants (MCP)

This section decides whether an assistant such as Claude may use your library, what it's allowed to do, and which of its tools it may use. It also explains how to connect a program and shows the **Latest calls**. While assistants are on, the list shows **On** beside the section. See [Letting an assistant use your library](assistants.md).

## Extensions

This section holds the switches over all extensions: **Extensions on**, **Reach the marketplace**, **The least level to install** and **Look for extension updates once a day**, which stays off until you turn it on. **Sources** lists where extensions are found. Finding, adding and managing extensions happens in the Extensions tab, which **Open Extensions** takes you to. See [Using extensions](extensions-in-use.md).

## Keyboard

This lists every key the app responds to, with a field to search for one. Press <kbd>?</kbd> to see the same list over any screen. See [Keyboard shortcuts](keyboard.md).

## Updates

This shows the version you have and when the app last looked for a new one. **Check for updates** asks GitHub now, and **Look for updates** sets whether it asks **When I ask** or **Once a day**. Nothing about your library is sent. See [Updating the app](updates.md).

## About and diagnostics

This shows the version, what the library takes up on disk and the **Recent problems**, which is everything a bug report needs. **Copy details** copies the page to the clipboard as text. Nothing is sent anywhere.

## Related

- [Library folders and other folders](library-folders.md)
- [Background work and the Queue](queue.md)
- [Privacy](privacy.md)
