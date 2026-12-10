---
id: guide.rl
title: Using rl, the command line
chapter: For power users
lead: With rl you can list, find and tag the pictures in your library from a terminal or a script. If the app won't start, rl can also pick a copy of the library to restore.
version: 0.1.0
minutes: 4
screens: []
---

# Using rl, the command line

`rl.exe` sits next to the app. It passes what you type to the running app, so it sees the same library, tags and search as the window. If the app isn't running, `rl` starts it in the tray first. The commands are yours to use: the **Assistants (MCP)** switches in Settings don't apply to them, only to `rl mcp`.

## Put rl on the PATH

The installer offers to put rl, the command line, on the PATH as one of its components. Leave it ticked, and any new terminal will find `rl`.

If you use the portable zip, or left that component out, you can either type the full path to `rl.exe` in the app's folder, or add that folder to your PATH in the Windows environment variable settings.

1. Open a new terminal, such as Windows Terminal or PowerShell.
2. Type `rl help`.

You'll see every command with a one-line description.

## List and find files

`rl ls` lists a library folder the way the browser shows it without a filter: subfolders first, then files in the folder's order. Add `-r` to include the subfolders' contents.

`rl find` takes a search in the same syntax as the search bar: words, `"a phrase"`, `arm*`, `tag:knight`, `site:`, `batch:`, `kind:`, and a minus to leave something out. `--folder` limits the search to one folder.

```
rl ls D:\Refs\Armor -r
rl find tag:knight -tag:sketch
rl find "red cloak" --folder D:\Refs
rl find armor --sort modified
```

The first command lists every file under Armor. The second finds files tagged knight but not sketch. The third looks for a phrase in one folder, and the last puts the most recently changed files first. Each line of output is one full path, so you can pass it on to another program. `--tags` adds each file's tags, and `--long` adds its size and dates.

## Read a file, the tags and similar pictures

```props
rl info <file>: A file's details, tags, suggestions, description, palette, metadata, sources and note
rl tags: Every tag with its kind and how many files have it
rl tags knight: That tag, and the files that have it
rl similar <file>: The 50 files most like it; -n sets how many
rl similar <file> --by palette: The files with the most similar colours
rl status: The library's folders and the background work: what's running, what's paused and why
```

`rl similar` by look needs an image model, just like **Find similar** in the app. Wherever a command takes a file, you can also give the file's number, the `ref` that `--json` prints: `rl info 4211`. A file in the current folder whose name is only digits is written `./42`; while such a file is there, `rl` refuses `42` alone, since it could mean either, so give the number from another folder.

## Add and take off tags

```props
rl tag add knight <file>...: Adds the tag knight to the files
rl tag rm knight <file>...: Takes it off the files; the tag itself stays
```

The tag must already exist in the library, because `rl` never creates new ones. Put a minus in place of the files and `rl` reads them from standard input, one per line. That way you can tag everything `rl find` returns in one go:

```
rl find armor --folder D:\Refs\Armor | rl tag add knight -
```

Each command is one step of undo in the app, as if you had tagged the files there.

## Read the answer as JSON

Every command except `rl help` accepts `--json`. It then prints the app's full answer in one stable format, for scripts to read.

`rl` ends with an exit code that a script can check:

```props
0: Done
1: Failed: the app couldn't be reached, or it failed
2: Wrong use: the message says what's wrong
3: Assistants are off in Settings (rl mcp only)
4: A file, folder or tag that isn't in the library
5: Not available yet: no image model for similar, or a palette not read yet
```

## Switch extensions on and off

Extensions are tools you added in **Settings › Extensions**. `rl` lists them and switches them, the same switches as there:

```props
rl extensions list: Each extension with its ID, whether it's on, whether its tool answers, its version, name and place
rl extensions off <id>: Switches that extension off
rl extensions on <id>: Switches it on again
rl extensions off: Switches every extension off at once; rl extensions on turns them back on
```

An extension's tool may use `rl` itself while the app is waiting for its answer. What it changes then is recorded as the extension's, not yours, and it can't switch extensions on.

## Restore a copy of the library

If the library is damaged or a change went wrong, `rl restore` picks one of the copies the app made of it, to be used the next time the app starts. It works even when the app won't start, because then it reads the data folder directly and never starts the app.

1. Type `rl restore --list`. It lists the copies, newest first, with when each was made, its kind and its size.
2. Type `rl restore` followed by the copy's time as the list shows it, such as `rl restore 2026-12-01T03:00:00`.
3. Start the app.

The app uses the copy when it starts. If you change your mind before then, type `rl restore --cancel`.

> **Note**
> The current library is copied before a restore, so you can undo a restore with the same command.

## Related

- [Letting an assistant use your library](assistants.md)
- [Searching by words and tags](search.md)
- [Copies of the library](library-copies.md)
