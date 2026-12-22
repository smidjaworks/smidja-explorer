---
id: guide.installing
title: Installing the app
chapter: Getting started
lead: Download the installer or the portable zip, check that the file is the one that was published, and install the app just for yourself, with no administrator needed.
version: 0.1.0
minutes: 4
screens: [board 121, board 145]
---

# Installing the app

The app runs on 64-bit Windows 11. It comes in two forms: an installer, which adds it to the Start menu and can update it later, and a portable zip, which runs from any folder. Both contain the same program. Neither one changes your pictures, and neither needs an administrator.

## See what will work on your computer

Not sure whether your graphics card is good enough? A small script checks before you install. It lists the app's features in a table, with what works on your computer, what doesn't and why. It only reads: it changes nothing, sends nothing and doesn't need an administrator.

1. Open [check-system.ps1](https://github.com/smidjaworks/smidja-explorer/blob/main/scripts/check-system.ps1) on GitHub and press "Download raw file".
2. Open PowerShell in your Downloads folder.
3. Type `powershell -ExecutionPolicy Bypass -File .\check-system.ps1` and press <kbd>Enter</kbd>.

The script is in English only. How much of the card's memory a model needs is an estimate, so for a small card it says "May not fit" and not a plain no.

## Download and check the file

1. Open the Download page on the site.
2. Choose "Download the installer", or "Portable zip" if you want the zip.
3. Next to each file is its SHA-256 checksum. To check your copy, open PowerShell in your Downloads folder and type `Get-FileHash` followed by the file's name.
4. Compare the long code it prints with the one on the page. They must match exactly, character for character.

If they don't match, the file was damaged or changed on the way. Delete it and download it again.

> **Note**
> You don't need a graphics card to install the app or browse your pictures. An NVIDIA card is needed only for the models: suggested tags, find similar by what pictures show, look-alike groups, faces, search by meaning and descriptions. See [Models and the GPU pack](models.md) for more.

## Get past SmartScreen

The installer isn't signed yet, so the first time you run it, Windows shows "Windows protected your PC".

1. Press "More info".
2. Check that the publisher is shown as unknown and that the file name is the one you downloaded.
3. Press "Run anyway".

Windows only asks this about files it doesn't recognise. It's the checksum you compared earlier that tells you the file is the published one.

## Choose the folder and the parts

The installer installs the app for your user account only, and asks you three things.

1. The program folder. By default it's `Programs\smidja explorer` in your own AppData folder. Your library isn't stored here; it has a data folder of its own. Models you download later go into a `models` folder here, unless you pick a different one in the app.
2. The parts. "A shortcut in the Start menu" is always added, because it also leads you to the uninstaller. "A shortcut on the desktop" and "Start with Windows, in the tray" are off unless you tick them. "smidja, the command line, on the PATH for you" is ticked; it's there for `smidja` and for assistants.
3. The last page. "Start smidja explorer now" opens the app straight away.

You can change whether the app starts with Windows later, in **Settings** › **Window and tray**.

## Install over an older version

Run the new installer just as before. It finds the installed version, replaces it in the same folder and keeps your choices. If the app is running, even if it's only in the tray, the installer asks to close it; the app finishes whatever it's writing and then quits. Your library is backed up before the new version updates it, the next time the app starts.

A version from before the app was called smidja explorer, when it was named Reference library, updates the same way. It stays in its folder with your models, and its shortcuts and its start-with-Windows entry take the new name.

If you run an installer that's older than the version you already have, it stops without changing anything.

## Run the portable zip instead

1. Unpack the zip into any folder you can write to, such as one on a USB drive.
2. Open `smidja-explorer.exe` inside it.

The portable copy works like the installed one, with two differences. It has no Start menu shortcut and no uninstaller, so to remove it you just delete its folder; your library stays in its data folder. And it never changes its own files: when a new version comes out, it opens the release page so you can download it yourself.

## Related

- [The first start](first-start.md)
- [Updating the app](updates.md)
- [Uninstalling](uninstalling.md)
