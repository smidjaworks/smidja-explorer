---
id: guide.uninstalling
title: Uninstalling
chapter: The app itself
lead: Uninstalling removes the program and never touches your pictures. You decide whether the library and the downloaded models go too, or stay for the next time you install.
version: 0.1.0
minutes: 2
screens: [board 121]
---

# Uninstalling

The app keeps three things separate: the program, the data folder with your library, and the models folder. Uninstalling always removes the program. The library and the models stay unless you tick them, and your pictures are never touched.

## Uninstall the app

1. Open Windows Settings, then Apps, Installed apps.
2. Find smidja explorer, open its menu and choose Uninstall. You can get there from the Start menu too: right-click the app and choose Uninstall.
3. If the app is running, even if only in the tray, the uninstaller asks it to close. The app finishes what it's writing and quits.

If the app hasn't closed within a minute, quit it from the tray and run the uninstaller again.

If another program still uses the app's files, such as an assistant that runs smidja, the uninstaller says so and removes nothing. Close that program and press Retry.

A copy you run from the portable zip isn't installed. Just quit it and delete its folder. Models kept in that folder go with it. Your library stays in its data folder; **Settings** › **Storage** shows where that is.

## Keep or remove the library and the models

The uninstaller shows two boxes, each with the folder and its size:

- Also remove the library: the data folder, with its tags, answers, thumbnails, search data and logs.
- Also remove the downloaded models and the GPU pack: the models folder. You can download them again later.

Leave a box clear to keep that folder. If you install again later, the app finds your library just as you left it, and the models without downloading them again.

> **Caution: removing the library is for good**
> Its tags, your answers to suggestions, collections and notes can't be recovered unless you have an export, or a copy of the library in a folder of its own. The library's files are deleted, not sent to the recycle bin. The uninstaller asks once more before it does this.

Only the app's own files are removed from those folders, picked out by name. Anything else you've put there stays.

## What else goes

The uninstaller also takes smidja off the PATH and removes the app from the programs that start with Windows, and tells you so at the end. The shortcuts in the Start menu and on the desktop go along with the program.

## Related

- [Installing the app](installing.md)
- [Export and import](export.md)
- [Privacy](privacy.md)
