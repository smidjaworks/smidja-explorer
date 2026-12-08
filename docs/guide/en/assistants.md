---
id: guide.assistants
title: Letting an assistant use your library
chapter: For power users
lead: An assistant such as Claude Desktop or Claude Code can search your library, read its tags and descriptions, and tag files, as far as you allow. It never moves, renames, deletes or changes a file.
version: 0.1.0
minutes: 4
screens: [boards 105, 106]
---

# Letting an assistant use your library

An assistant is a program such as Claude that you talk to. Connected to the app, it can answer "find my armour references with a red cloak" or tag the pictures you point it to. It talks to the app over a connection on your computer, through `rl mcp`. Assistants are off until you turn them on, and you choose what each may do.

## Turn assistants on

1. Open **Settings** and choose **Assistants (MCP)**.
2. Under **Access**, choose **Read only** or **Read and tag**.

```props
Off: No program can connect. The default.
Read only: Search, and read files' tags, suggestions, descriptions, palettes, metadata and sources; find similar; see thumbnails.
Read and tag: Also add and take off tags, accept or reject suggestions, and ask for a description sooner. Each change is a step in Undo.
```

Beside **Access** the app says **Connected** and which program, or **Not connected**. If a program tried to connect while assistants were off, a note says which and when, with **Turn on read only**.

## Connect Claude Desktop or Claude Code

Under **Connect a program** are the lines to add, ready for your computer.

1. Press **Copy** beside **Claude Desktop: claude_desktop_config.json**, or beside **Claude Code**.
2. Add what you copied to that program's settings, as its own help describes.
3. Start the program again.

The program starts the app in the tray when it is not running. For any other program, **Other programs** names the program to start, `rl.exe`, and its argument, `mcp`.

## Choose each tool

Open **Tools** to see each thing an assistant may ask, under **Read** and **Tag**, each with a box. Untick one to refuse it, whatever the access. The tag tools are greyed while the access is **Read only**.

Some things are never offered, whatever is set: moving, copying, renaming or deleting files, writing to any file, changing settings, models or downloads.

## Keep folders and tags from assistants

Some pictures are nobody else's business. In **Settings**, **Privacy**, under **Never send**:

1. Press **Add a folder** and choose a folder, or type a tag in **Add a tag never to send**.
2. Read the count under them: that many files are now never sent.

Files under those folders, or carrying those tags, are not there for an assistant at all: never listed, counted, found or described, and the tags themselves are never named. A rule takes effect at the next call.

Beyond that, an assistant sees only files in library folders, thumbnails of at most 512 pixels and never the file itself, and paths from the library folder down, never the drive.

> **Caution: what is sent stays sent**
> What an assistant has read is in that program's hands, under its own privacy terms. A rule you add later does not take back what was sent before.

## See what was sent

Three places keep account:

- **Latest calls**, at the end of **Assistants (MCP)**: the last calls, with the program, the tool, how many files and the result, such as **Refused: read only**. **Show in Explorer** opens the log of every call, `logs\mcp.jsonl` in the data folder.
- **Sent to assistants** in the viewer's info panel: what of that picture was sent, to which program and when.
- **Sent list** in **Privacy**: how many files went to each program in the last days.

## Related

- [Privacy](privacy.md)
- [Using rl, the command line](rl.md)
- [Undo and redo](undo.md)
