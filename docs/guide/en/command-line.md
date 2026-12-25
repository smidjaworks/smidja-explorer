---
id: guide.command-line
title: Using smidja, the command line
chapter: For power users
lead: With smidja you can list, find and tag the pictures in your library from a terminal or a script. If the app won't start, smidja can also pick a copy of the library to restore.
version: 0.1.0
minutes: 4
screens: []
---

# Using smidja, the command line

`smidja.exe` sits next to the app. It passes what you type to the running app, so it sees the same library, tags and search as the window. If the app isn't running, `smidja` starts it in the tray first. The commands are yours to use: the **Assistants (MCP)** switches in Settings don't apply to them, only to `smidja mcp`.

## Put smidja on the PATH

The installer offers to put smidja, the command line, on the PATH as one of its components. Leave it ticked, and any new terminal will find `smidja`.

If you use the portable zip, or left that component out, you can either type the full path to `smidja.exe` in the app's folder, or add that folder to your PATH in the Windows environment variable settings.

1. Open a new terminal, such as Windows Terminal or PowerShell.
2. Type `smidja help`.

You'll see every command with a one-line description.

## List and find files

`smidja ls` lists a library folder the way the browser shows it without a filter: subfolders first, then files in the folder's order. Add `-r` to include the subfolders' contents.

`smidja find` takes a search in the same syntax as the search bar: words, `"a phrase"`, `arm*`, `tag:knight`, `site:`, `batch:` and `kind:`. A minus leaves out a word, a phrase or a tag; `site:`, `batch:` and `kind:` take none. `--folder` limits the search to one folder and `--collection` to one collection. `-n` sets how many files it lists and `--offset` how many it skips first, for a page at a time.

```
smidja ls D:\Refs\Armor -r
smidja find tag:knight -tag:sketch
smidja find "red cloak" --folder D:\Refs
smidja find armor --sort modified
```

The first command lists every file under Armor. The second finds files tagged knight but not sketch. If a search finds nothing because of something the library doesn't have, such as a tag, a site or a sequence, or a term it can't read, such as `kind:picture` or `-site:pixiv`, `smidja` says which on its error output. The third looks for a phrase in one folder, and the last puts the most recently changed files first. Put quotes around a phrase, and around a name with a space, as in `tag:"rim light"`. Each line of output is one full path, so you can pass it on to another program. `--tags` adds each file's tags, and `--long` adds its kind, its size and when it was last changed.

## Read a file, the tags and similar pictures

```props
smidja info <file>: A file's details, tags, suggestions, description, palette, metadata, sources, note and sequence
smidja tags: Every tag with its kind and how many files have it
smidja tags knight: That tag, and the files that have it
smidja tags --kind artist: Only the tags of one kind
smidja similar <file>: The 50 files most like it; -n sets how many
smidja similar <file> --by palette: The files with the most similar colours
smidja similar <file> --by layout: The files whose lines and edges lie in the same places, so a sketch finds the finished picture
smidja status: The library's folders and the background work: what's running, what's paused and why
```

`smidja similar` by look needs an image model, just like **Find similar** in the app. Wherever a command takes a file, you can also give the file's number, the `ref` that `--json` prints: `smidja info 4211`. A file in the current folder whose name is only digits is written `./42`; while such a file is there, `smidja` refuses `42` alone, since it could mean either, so give the number from another folder.

## Add and take off tags

```props
smidja tag add knight <file>...: Adds the tag knight to the files
smidja tag add knight,sketch <file>...: Adds both tags; put commas between them
smidja tag rm knight <file>...: Takes it off the files; the tag itself stays
```

The tag must already exist in the library, because `smidja` never creates new ones. Put a minus in place of the files and `smidja` reads them from standard input, one per line, passing over the folders `smidja ls` lists. That way you can tag everything `smidja find` returns in one go:

```
smidja find armor --folder D:\Refs\Armor | smidja tag add knight -
```

Each command is one step of undo in the app, as if you had tagged the files there.

## Suggestions, descriptions and collections

```props
smidja answer knight <file>...: Accepts the suggested tag knight on the files
smidja answer knight <file>... --reject: Rejects it
smidja describe <file>...: Puts the files first in the line of the description model
smidja collections: Your collections, Favourites first, with how many files each holds
smidja collections Coats: The files of the collection Coats
smidja collection add Coats <file>...: Puts the files in Coats
```

Like `tag add`, these take a minus in place of the files and read them from standard input, and each answer or addition to a collection is one step of undo. `smidja` never makes a collection; make it in the app first. `smidja describe` needs a description model in use.

## Read the answer as JSON

Every command that asks the app something accepts `--json`. It then prints the app's full answer in one stable format, for scripts to read.

`smidja` ends with an exit code that a script can check, the same with `--json` and without:

```props
0: Done
1: Failed: the app couldn't be reached, or it failed
2: Wrong use: the message says what's wrong
3: Assistants are off in Settings (smidja mcp only)
4: A file, folder or tag that isn't in the library
5: Not available yet: no image model for similar, or a palette not read yet
```

## Switch extensions on and off

Extensions are tools you added in the **Extensions** tab. `smidja` lists them and switches them, the same switches as there, even when the window is closed:

```props
smidja extensions list: Each extension with its ID, whether it's on, whether its tool answers, its version, name and place
smidja extensions off <id>: Switches that extension off
smidja extensions on <id>: Switches it on again
smidja extensions off: Switches every extension off at once; smidja extensions on turns them back on
```

An extension's tool may use `smidja` itself while the app is waiting for its answer. What it changes then is recorded as the extension's, not yours, and it can't switch extensions on.

## Restore a copy of the library

If the library is damaged or a change went wrong, `smidja restore` picks one of the copies the app made of it, to be used the next time the app starts. It works even when the app won't start, because then it reads the data folder directly and never starts the app.

1. Type `smidja restore --list`. It lists the copies, newest first, with when each was made, its kind and its size.
2. Type `smidja restore` followed by the copy's time as the list shows it, such as `smidja restore 2026-12-01T03:00:00`.
3. Start the app.

The app uses the copy when it starts. If you change your mind before then, type `smidja restore --cancel`.

> **Note**
> The current library is copied before a restore, so you can undo a restore with the same command.

## Related

- [Letting an assistant use your library](assistants.md)
- [Searching by words and tags](search.md)
- [Copies of the library](library-copies.md)
