---
id: guide.rl
title: Using rl, the command line
chapter: For power users
lead: rl lists, finds and tags the pictures of your library from a terminal or a script, and picks a copy of the library to restore when the app does not start.
version: 0.1.0
minutes: 4
screens: []
---

# Using rl, the command line

`rl.exe` sits beside the app. It asks the running app for what you type, so it sees the same library, tags and search as the window. When the app is not running, `rl` starts it in the tray first. The commands are yours: the switches of **Assistants (MCP)** in Settings do not govern them, only `rl mcp`.

## Put rl on the PATH

The installer offers rl, the command line, on the PATH for you as one of its components. Leave it ticked, and any new terminal finds `rl`.

If you run the portable zip, or left it out, either type the whole path to `rl.exe` in the app's folder, or add that folder to your PATH in Windows' settings for environment variables.

1. Open a new terminal, such as Windows Terminal or PowerShell.
2. Type `rl help`.

It lists every command with a line about it.

## List and find files

`rl ls` lists a library folder as the browser shows it with no filter: its subfolders, then its files in the folder's order. `-r` goes into the subfolders too.

`rl find` takes a search line in the same syntax as the search bar: words, `"a phrase"`, `arm*`, `tag:knight`, `site:`, `batch:`, `kind:` and a minus to leave out. `--folder` keeps the search to one folder.

```
rl ls D:\Refs\Armor -r
rl find tag:knight -tag:sketch
rl find "red cloak" --folder D:\Refs
rl find armor --sort modified
```

The first lists every file under Armor; the second finds the files tagged knight and not sketch; the third a phrase in one folder; the last puts the newest changes first. Each line of the answer is one full path, so you can hand it to another program. `--tags` adds each file's tags, `--long` its size and dates.

## Read a file, the tags and similar pictures

```props
rl info <file>: A file's facts, tags, suggestions, description, palette, metadata, sources and note
rl tags: Every tag with its kind and how many files carry it
rl tags knight: That tag, and the files carrying it
rl similar <file>: The 50 files most like it; -n sets how many
rl similar <file> --by palette: The files with the most alike colours
rl status: The library's folders and the background work: what runs, what is paused and why
```

`rl similar` by look needs an image model, as **Find similar** does in the app.

## Add and take off tags

```props
rl tag add knight <file>...: Puts the tag knight on the files
rl tag rm knight <file>...: Takes it off; the tag itself stays
```

The tag must already be in the library: `rl` never makes a new one. A minus in place of the files reads them from standard input, one a line, so the answer of `rl find` can be tagged in one go:

```
rl find armor --folder D:\Refs\Armor | rl tag add knight -
```

Each command is one step of undo in the app, as if you had tagged the files there.

## Read the answer as JSON

Every command but `rl help` takes `--json`. It prints the app's whole answer in one stable shape, for scripts that read it.

`rl` ends with an exit code a script can test:

```props
0: Done
1: Failed: the app could not be reached, or failed
2: Wrong use: the message says what
3: Assistants are off in Settings (rl mcp only)
4: A file, folder or tag that is not in the library
5: Not available yet: no image model for similar, a palette not read
```

## Restore a copy of the library

When the library is damaged or a change went wrong, `rl restore` picks one of the copies the app made of it, to be used at the next start. It works even when the app does not start: it then reads the data folder itself and never starts the app.

1. Type `rl restore --list`. It lists the copies, newest first, with when each was made, its kind and its size.
2. Type `rl restore` and the copy's time as the list shows it, such as `rl restore 2026-12-01T03:00:00`.
3. Start the app.

The copy is used at that start. To change your mind before then, type `rl restore --cancel`.

> **Note**
> The current library is copied before a restore, so a restore can be undone with the same command.

## Related

- [Letting an assistant use your library](assistants.md)
- [Searching by words and tags](search.md)
- [Copies of the library](library-copies.md)
