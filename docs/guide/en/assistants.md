---
id: guide.assistants
title: Letting an assistant use your library
chapter: For power users
lead: An assistant such as Claude Desktop or Claude Code can search your library, read its tags and descriptions, and tag files, as far as you allow it. It never moves, renames, deletes or changes a file.
version: 0.1.0
minutes: 4
screens: [boards 105, 106]
---

# Letting an assistant use your library

An assistant is a program you talk to, such as Claude. Once it's connected to the app, you can ask it to "find my armour references with a red cloak", or to tag the pictures you point it to. It talks to the app over a connection on your own computer, through `smidja mcp`. Assistants are off until you turn them on, and you decide what each one may do.

## Turn assistants on

1. Open **Settings** and choose **Assistants (MCP)**.
2. Under **Access**, choose **Read only** or **Read and tag**.

```props
Off: No program can connect. This is the default.
Read only: Search, and read files' tags, suggestions, descriptions, palettes, metadata and sources. Find similar pictures, see thumbnails, read your collections and see what the app is working on.
Read and tag: Everything above, plus adding and removing tags, accepting or rejecting suggestions, asking for a description sooner, and putting files in your collections. Each change to tags and collections is a step you can undo.
```

Next to **Access**, the app shows **Connected** with the program's name, or **Not connected**. If a program tried to connect while assistants were off, a note tells you which one and when, with a **Turn on read only** button.

## Connect Claude Desktop or Claude Code

Under **Connect a program** you'll find the lines to add, already filled in for your computer.

1. Press **Copy** next to **Claude Desktop: claude_desktop_config.json**, or next to **Claude Code**.
2. Add what you copied to that program's settings, as its own help describes.
3. Restart the program.

If the app isn't running, the program starts it in the tray. For any other program, **Other programs** gives the program to start, `smidja.exe`, and its argument, `mcp`.

## Choose each tool

Open **Tools** to see everything an assistant may ask for, grouped under **Read** and **Tag**, each with a checkbox. Untick one to refuse it, whatever the access level. The tag tools are greyed out while access is **Read only**. A connected program is shown only the tools you allow, and hears about it when you change them.

Some things are never offered, whatever you set: moving, copying, renaming or deleting files, writing to any file, and changing settings, models or downloads.

## Keep folders and tags from assistants

Some pictures are nobody else's business. In **Settings**, **Privacy**, under **Never send**:

1. Press **Add a folder** and choose a folder, or type a tag in **Add a tag never to send**.
2. Check the count below: that's how many files will now never be sent.

To an assistant, the files in those folders or with those tags don't exist. They're never listed, counted, found or described, and the tags themselves are never named. A new rule applies from the next call. When you merge a tag on the list into another, the tag that stays is put on the list too, and undoing the merge leaves it there. The same goes for another name of such a tag that you make a tag of its own. [NSFW](nsfw.md) is on the list from the start, for marked files and for files in marked folders.

Beyond that, an assistant only sees files in library folders. It gets thumbnails of at most 512 pixels, never the file itself, and paths that start at the library folder, never the drive.

> **Caution: what is sent stays sent**
> Once an assistant has read something, it's in that program's hands, under its own privacy terms. A rule you add later can't take back what was already sent.

## See what was sent

Three places keep track:

- **Latest calls**, at the bottom of **Assistants (MCP)**, lists the most recent calls: the program, the tool, how many files and the result, such as **Refused: read only**. **Show in Explorer** opens the log of every call, `logs\mcp.jsonl` in the data folder.
- **Sent**, in the viewer's info panel, shows what was sent about that picture, to which program and when.
- **Sent list**, in **Privacy**, shows how many files went to each program over the last 90 days.

## Related

- [Privacy](privacy.md)
- [Using smidja, the command line](command-line.md)
- [Undo and redo](undo.md)
