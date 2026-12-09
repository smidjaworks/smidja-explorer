---
id: guide.updates
title: Updating the app
chapter: The app itself
lead: The app looks for a newer version when you ask, or once a day if you'd like, and installs it only after you've agreed twice. Your library stays as it is.
version: 0.1.0
minutes: 3
screens: [board 120]
---

# Updating the app

New versions of the app are published on GitHub. The app asks GitHub only about this app's releases, and nothing about your library is sent. Every check is listed in **Settings**, **Privacy**, under **Requests to the internet**.

## Check for an update

1. Open **Settings** and choose **About and diagnostics**.
2. Under **Updates**, press **Check for updates**.

The line next to the version number tells you what it found, such as **Version 0.2.0 is available.**, or that you already have the newest version.

To have the app check on its own, set **Look for updates** to **Once a day**. The default is **When I ask**. When a newer version turns up, the status bar at the bottom tells you; press it to see the new version.

## Read what is new

The window for a new version shows its number, when it was released and how big the download is, followed by **What's new** with the release's own notes.

Not a good moment? Press **Later**, and the status bar will keep offering it. **Skip this version** stops offering that version, though a newer one will be offered again. **Open the release page** opens the release on GitHub in your browser.

After an update, the app says **Updated to 0.2.0**. Press **What's new** there to read that version's notes.

## Install it

1. Press **Install**. The app downloads the installer in the background and checks it against the release's signed list.
2. When it's ready, a second window asks you again. Press **Restart and install**.

The app closes, installs the new version and starts again, which takes about a minute. Before the new version opens your library for the first time, it makes a copy of it. Background work picks up again after the restart.

If you'd rather not stop now, press **Not now**, or press **Install when the app quits** to install it the next time you quit. While an export, an import, a copy or move, or a copy of the library is running, **Restart and install** waits until it's done.

> **Note**
> If you run the app from the portable zip, it isn't installed. Instead, the window offers **Open the release page**, where you'll find the new zip, and you replace the folder yourself.

## If an update fails

If an update doesn't go through, you don't lose anything. The old version stays, and your library is just as it was.

- If the download stopped or failed its check, press **Try again** or **Resume** under **Updates**. A download that fails its check is never installed.
- If the installer didn't finish, the app starts as before and tells you why, for example that another program was holding its files. Press **Install** again later.
- If GitHub couldn't be reached, check your connection or try again later.

The log in the data folder records what was started.

## Related

- [Installing the app](installing.md)
- [Copies of the library](library-copies.md)
- [What is new](whats-new.md)
