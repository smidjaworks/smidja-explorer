---
id: guide.extensions-in-use
title: Using extensions
chapter: Extensions
lead: Run an extension's command, using the dead-link checker as the example. Switch one or all of them off, keep them up to date, see what happens when one fails, and check what each was sent.
version: 0.1.0
minutes: 5
screens: [boards 189, 191, 193, 195, 210, 226]
---

# Using extensions

Once an extension is added and on, its commands are in your menus and its work shows in the Queue. The dead-link checker is the example here: it finds pictures whose page has gone, so you can look for another copy while you still can.

## Check a folder's links

> **Note**
> The dead-link checker isn't out yet. This section says how it will work; the commands of any other extension you add are in the same place in your menus.

The dead-link checker looks at the addresses your pictures were saved from and asks each site whether the page is still there. It asks for the files' facts and sources, to add tags, and for a command. It runs in Docker, so start Docker Desktop first.

1. Right-click a folder, or select some pictures and right-click one of them.
2. Choose **Extensions**, then Dead link checker, then Check links.
3. When it's done, a toast says how many pictures it tagged “dead link”.

While it works, the Queue shows how many links it has checked. The tags are one step, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes them all off again. A site that's down or slow isn't counted as dead, only one that says the page is gone.

## Switch one off, or all of them

In the **Extensions** tab, **Installed** lists each one with its switch, where it shows and when it was last used. Its switch turns it off: its program is ended, and its commands and panels go. What it found stays. Its page, opened with **Open**, has the same switch at the top.

**Extensions on**, in **Settings** › **Extensions** (or **Extension settings** at the foot of the tab's column), switches every extension off at once. Switched on again, it brings back those that were on.

To take one away for good, press **Remove…** on its page. It asks whether to keep what the extension found.

## Keep them up to date

An extension you installed from a source gets its updates from that source, and nothing updates until you agree.

1. In the **Extensions** tab, choose **Updates** and press **Check now**.
2. Press **What changed** to read the release notes, where a version has them.
3. Press **Review…** to see only what is new, such as a permission it didn't ask for before, then agree. **Review all…** does this for all of them at once.

To have the app look by itself, turn on **Look for extension updates once a day** in **Settings** › **Extensions**. To update one you added from a file, add the newer file the same way.

If a source withdraws a version because something is wrong with it, the app switches that extension off and marks it **Revoked**, with the reason the source gives.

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
- In the viewer's info panel, **Sent** shows what an extension was given of that picture, and when.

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
