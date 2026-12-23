---
id: guide.extensions
title: Adding an extension
chapter: Extensions
lead: An extension is a small program of yours that the app calls at set moments and whose panels it draws. You find one in Discover or add your own, choose what it may be given, and agree to the command that starts it.
version: 0.1.0
minutes: 6
screens: [boards 189, 190, 191, 201, 205, 206, 207, 225]
---

# Adding an extension

An extension is a tool of your own on this computer: a small program, a script or a container. The app calls it at the moments it's made for, such as when you pick one of its commands, and draws what it answers with its own buttons, lists and pictures. So its panels look and behave like the rest of the app. The extension never gets inside the app; it only answers when it's asked.

## What an extension can do

```props
A command: An entry under Extensions in the menu of a selection or a folder. While it works, it's a line in the Queue.
A panel: What it answers, such as a list of pictures with a button, drawn by the app in a dialog, in the viewer, in a tab of its own or in Settings.
Pictures: Thumbnails and previews of files in a format the app doesn't read.
Tags: Tags it adds or takes off, as one step you can undo.
Events: It can be told when files or tags change, to keep something of its own up to date.
```

Some things are never offered, whatever you allow: moving, copying, renaming or deleting your files, changing settings, and undoing for you.

## Find one in Discover

**Discover**, in the **Extensions** tab, lists the extensions that others have published. The lists come from sources, and the app reads none of them until you say so.

1. Open **Extensions** and choose **Discover**.
2. Switch on **Reach the marketplace**.
3. Open an extension to read what it does, what it asks for and who signed it.
4. Press **Install**. The app downloads the package, checks it and opens its review; nothing is installed before you agree there.

If the page says **Its ID is in use**, you already have an extension of another publisher with the same ID. Only one of them can be installed, so remove that one first.

**Sources**, in **Settings** › **Extensions**, shows each source and whether it can be read. To add one you trust, press **Add a source…**, enter its address and its publisher's public key, then press **Check the key**. Compare the key with the one on the publisher's own page before you press **Add the source**.

> **Note**
> Of the two built-in sources, smidja explorer extensions is open and smidja marketplace isn't yet. You can also add a source of your own, or an extension from a file, as below.

## Add your own

1. Open **Extensions**: from **Tools**, from the **Extensions** section of the sidebar, or with <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>X</kbd>. It opens as a tab of its own.
2. On **Installed**, press **Add** and choose how you got it; **Add from a file…** at the foot of the tab's column goes straight to a file.
3. Press **Choose…** to pick the file or folder in Windows' own dialog, or type or paste its whole path, or the address. Then press **Review**.
4. Read the review, then press **Install**.

```props
From a file…: A .smidja-extension file. The app checks it and unpacks it into the data folder.
From a folder…: A folder with extension.json in it, left where it is. Handy while you write one.
By address…: A tool you start yourself, in WSL, Docker or as a service, at an address on this computer: 127.0.0.1, ::1 or localhost, with a port.
```

Or drag a .smidja-extension file, or an extension's folder, from File Explorer onto the window, on any tab: the window says **Add extension**, and when you let go, the **Extensions** tab opens with its review. Over a folder of the library, the folder takes it as any other file. A double-click on a .smidja-extension file doesn't open it in the app.

Nothing runs while you read the review. It shows the extension's name, what it says it does, the services it says it contacts, the permissions it asks for and the command it would start. Tick **Switch on after installing** to have it on at once; press **Cancel** and nothing is added.

> **Caution: an extension runs as you**
> It's a program on your computer, like any other you install. Add only ones you trust. What it sends to the internet itself, the app can't see.

## Choose what it's given

Each permission the extension asks for is a tick in the review. Untick what you don't want to give: it then gets less, or its change is refused. You can change them later on its page, and a change counts from its next call.

```props
File facts: Name, place in the library folder, size, dates, width, height and tags. Always given.
MD5 and sources: The file's MD5, and where it came from: the site, the post and its address.
Metadata and place: EXIF, XMP and IPTC; where a photo was taken is a permission of its own, unticked.
Description and note: The description the local model wrote, and your note.
Thumbnail and preview: A picture of at most 512 pixels, or 2,048 for a preview.
Full path: Where the file is on the disk, so the extension reads the file itself. Unticked.
Add and remove tags: Tags the library already has, as one step you can undo.
Commands and panels: Its entries in the menus and the places its panels show.
```

Under **Which files**, choose every library folder or only some. A file outside them is never given or named. A change to the permissions or to **Which files** counts from the extension's next call.

## Agree to the command it starts

Most extensions are programs the app starts when they're first needed. The review shows the exact command, such as `Runs server.mjs with Node 20.11 (C:\Program Files\nodejs\node.exe)`, and nothing starts until you've pressed **Install**. The program runs without a window, with at most 1 GiB of memory and 16 processes. It stops after a few minutes without a call, and when you quit the app.

```facts
A program | Nothing to install | The extension brings its own .exe. The simplest to share.
Node | Node.js, as new as it asks | The app finds node and checks its version.
Python | Python, as new as it asks | The app finds py or python and checks its version.
Docker | Docker Desktop, running | The extension is a container the app starts and stops. Start Docker Desktop before you use the extension. The first start takes longer: Docker downloads the extension's image, and the Queue shows it.
A command | Whatever the command needs | Started as written, and shown to you whole.
```

If something is missing, the extension stays off and its line says what, such as **Node.js was not found**, with a link to where to get it. The app only checks: it never installs any of these itself. If the program or its files change later, the extension is switched off until you look at it again.

## Related

- [Using extensions](extensions-in-use.md)
- [Writing an extension](writing-extensions.md)
- [Privacy](privacy.md)
