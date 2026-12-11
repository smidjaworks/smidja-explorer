---
id: guide.extensions-in-use
title: Using extensions
chapter: Extensions
lead: Run an extension's command, using the dead-link checker as the example. Switch one or all of them off, see what happens when one fails, and check what each was sent.
version: 0.1.0
minutes: 5
screens: [boards 189, 191, 193, 195]
---

# Using extensions

Once an extension is added and on, its commands are in your menus and its work shows in the Queue. The dead-link checker is the example here: it finds pictures whose page has gone, so you can look for another copy while you still can.

## Check a folder's links

> **Note**
> Extensions' commands in your menus are the part being built next, and the dead-link checker comes with them. This section says how it works once they're in.

The dead-link checker looks at the addresses your pictures were saved from and asks each site whether the page is still there. It asks for the files' facts and sources, to add tags, and for a command. It runs in Docker, so start Docker Desktop first.

1. Right-click a folder, or select some pictures and right-click one of them.
2. Choose **Extensions › Dead link checker › Check links**.
3. When it's done, a toast says how many pictures it tagged **dead link**.

While it works, the Queue shows how many links it has checked. A list of the dead links, each with its picture, so you choose which to tag, comes after the command itself. The tags are one step, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes them all off again. A site that's down or slow isn't counted as dead, only one that says the page is gone.

## Switch one off, or all of them

In the **Extensions** tab, **Installed** lists each one with its switch, where it shows and when it was last used. Its switch turns it off: its program is ended, and its commands and panels go. What it found stays. Its page, opened with **Open**, has the same switch at the top.

**Extensions on**, in **Settings** › **Extensions** (or **Extension settings** at the foot of the tab's column), switches every extension off at once. Switched on again, it brings back those that were on.

To take one away for good, press **Remove…** on its page. It asks whether to keep what the extension found.

## When an extension fails

The extension's line in the list says what's wrong, and its page says more:

```props
Not reachable: The program was started but doesn't answer. Its panels say so, with Try again; work in the background tries again later.
Switched off after 3 failures: Three failed calls within a minute switch it off, with a notice. Open shows its page and its latest calls; Switch on again when you've had a look.
Changed on disk: Its program or files aren't the ones you agreed to. It stays off until you review it again.
Asks for more: A new version wants a permission you haven't given. It runs with what you gave until you review it.
Needs something: A program it runs on is missing; the line says which and where to get it.
```

If the app closed while it was waiting for an extension, a notice at the next start names that extension and asks whether to switch extensions off to be safe: press **Switch extensions off** or **Keep them on**.

Each extension's page also has **Check**: it calls the extension as the app would, with made-up files only, and lists each check with whether it passed. Nothing it answers is written to your library.

## See what was sent

The app talks to extensions only on this computer, and checks that the address is local on every call. It records what it gave:

- The extension's page lists its latest 20 calls under **Activity**. Every call is a line of `logs\extensions.jsonl` in the data folder, and what its program writes is in `logs\extensions\<id>.log`.
- **Sent list**, in **Privacy**, is to show how many files went to each extension once their commands are in.

> **Caution: what an extension does online is its own**
> An extension may use the internet itself, as the dead-link checker asks each site about its page. The app can't see that. The services it names in the review are as the extension says.

## From the command line

`smidja` switches extensions too, even when the window is closed or won't start:

```props
smidja extensions list: Each extension with its ID, whether it's on, whether its tool answers, its version, name and place
smidja extensions off <id>: Switches that extension off
smidja extensions on <id>: Switches it on again
smidja extensions off: Switches every extension off at once; smidja extensions on turns them back on
```

## Related

- [Adding an extension](extensions.md)
- [Using smidja, the command line](command-line.md)
- [Background work and the Queue](queue.md)
