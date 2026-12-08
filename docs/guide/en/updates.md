---
id: guide.updates
title: Updating the app
chapter: The app itself
lead: The app looks for a newer version when you ask, or once a day if you choose, and installs it only after you agree twice. Your library stays as it is.
version: 0.1.0
minutes: 3
screens: [board 120]
---

# Updating the app

New versions of the app are published on GitHub. The app asks GitHub only for the releases of this app; nothing about your library is sent. Each check is listed in **Settings**, **Privacy**, under **Requests to the internet**.

## Check for an update

1. Open **Settings** and choose **About and diagnostics**.
2. Under **Updates**, press **Check for updates**.

The line beside the version says what it found, such as **Version 0.2.0 is available.**, or that this is the newest version.

To have the app look by itself, set **Look for updates** to **Once a day**. The default is **When I ask**. When a newer version is found, the status bar at the bottom says so; press it to see the version.

## Read what is new

The window of a new version shows its number, when it was released and the size of the download, then **What's new**: the release's own notes.

Not now? Press **Later**, and the status bar keeps offering it. **Skip this version** stops offering that version; a newer one is offered again. **Open the release page** shows the release on GitHub in your browser.

After an update, the app says **Updated to 0.2.0**; press **What's new** there to read that version's notes.

## Install it

1. Press **Install**. The app downloads the installer in the background and checks it against the release's signed list.
2. When it is ready, a second window asks again. Press **Restart and install**.

The app closes, installs the new version and starts again, in about a minute. Before the new version first opens the library, it copies it. Background work goes on after the restart.

If you would rather not stop now, press **Not now**, or **Install when the app quits** to have it installed the next time you quit. While an export, an import, a copy or move, or a copy of the library runs, **Restart and install** waits until it ends.

> **Note**
> A copy run from the portable zip is not installed: the window offers **Open the release page**, where the new zip is, and you replace the folder by hand.

## If an update fails

Nothing of yours is lost when an update does not go in: the old version stays, and the library is as it was.

- The download stopped or did not pass its check: under **Updates**, press **Try again** or **Resume**. A download that did not pass its check is never installed.
- The installer did not finish: the app starts as before and says why, such as when another program held its files. Press **Install** again later.
- GitHub could not be reached: check the connection, or try again later.

The log in the data folder says what was started.

## Related

- [Installing the app](installing.md)
- [Copies of the library](library-copies.md)
- [What is new](whats-new.md)
