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

The dead-link checker looks at the addresses your pictures were saved from and asks each site whether the page is still there. It asks for the files' facts and sources, to add tags, and for a command. It runs in Docker, so start Docker Desktop first.

1. Right-click a folder, or select some pictures and right-click one of them.
2. Choose **Extensions › Dead link checker › Check links**.
3. When it's done, read the list of dead links, each with its picture.
4. Press **Tag them "dead link"** to tag those pictures, or **Close**.

While it works, the Queue shows **Links checked: 40 of 120**. The tags are one step, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes them all off again. A site that's down or slow isn't counted as dead, only one that says the page is gone.

## Switch one off, or all of them

In **Settings**, **Extensions**, open an extension's page. Its switch at the top turns it off: its program is ended, and its commands and panels go. What it found stays.

**Extensions on**, at the top of the list, switches every extension off at once. Switched on again, it brings back those that were on.

To take one away for good, press **Remove…** on its page. It asks whether to keep what the extension found.

## When an extension fails

The extension's line in the list says what's wrong, and its page says more:

```props
Not reachable: The program was started but doesn't answer. Its panels say so, with Try again; work in the background tries again later.
Switched off after 3 failures: Three failed calls within a minute switch it off, with a notice. Open log shows what went wrong; Switch on again when you've had a look.
Changed on disk: Its program or files aren't the ones you agreed to. It stays off until you review it again.
Asks for more: A new version wants a permission you haven't given. It runs with what you gave until you review it.
Needs something: A program it runs on is missing; the line says which and where to get it.
```

If the app closed while it was waiting for an extension, the next start offers to keep extensions off, and names the one it was waiting for.

## See what was sent

The app talks to extensions only on this computer, and checks that the address is local on every call. It records what it gave:

- **Sent list**, in **Privacy**, shows how many files went to each extension.
- The extension's page lists its latest calls. Every call is a line of `logs\extensions.jsonl` in the data folder, and what its program writes is in `logs\extensions\<id>.log`.

> **Caution: what an extension does online is its own**
> An extension may use the internet itself, as the dead-link checker asks each site about its page. The app can't see that. The services it names in the review are as the extension says.

## From the command line

`rl` switches extensions too, even when the window is closed or won't start:

```props
rl extensions list: Each extension with its ID, whether it's on, whether its tool answers, its version, name and place
rl extensions off <id>: Switches that extension off
rl extensions on <id>: Switches it on again
rl extensions off: Switches every extension off at once; rl extensions on turns them back on
```

## Related

- [Adding an extension](extensions.md)
- [Using rl, the command line](rl.md)
- [Background work and the Queue](queue.md)
