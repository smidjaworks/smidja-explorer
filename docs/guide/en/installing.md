---
id: guide.installing
title: Installing the app
chapter: Getting started
lead: Download the installer or the portable zip, check that the file is the one published, and install the app for yourself, without an administrator.
version: 0.1.0
minutes: 4
screens: [board 121, board 145]
---

# Installing the app

The app runs on Windows 11, 64-bit. It comes two ways: an installer, which puts it in the Start menu and can update it later, and a portable zip, which runs from any folder. Both hold the same program. Neither changes your pictures, and neither needs an administrator.

## Download and check the file

1. Open the site's Download page.
2. Choose "Download the installer", or "Portable zip" for the zip.
3. Beside each file is its SHA-256 checksum. To check the file, open PowerShell in your Downloads folder and type `Get-FileHash` and the file's name.
4. Compare the long code it prints with the one on the page. They must be the same, letter for letter.

If they differ, the file was damaged or changed on the way. Delete it and download it again.

> **Note**
> A graphics card is not needed to install or browse. An NVIDIA card is needed only for the models: suggested tags, find similar, look-alike groups, search by meaning and descriptions. [Models and the GPU pack](models.md) says more.

## Get past SmartScreen

The installer is not signed yet, so the first time you run it Windows shows "Windows protected your PC".

1. Press "More info".
2. Check that the publisher is shown as unknown and the file's name is the one you downloaded.
3. Press "Run anyway".

Windows asks this only for a file it does not know. Checking the checksum first is what tells you the file is the published one.

## Choose the folder and the parts

The installer installs the app for you only. It asks three things.

1. The program folder. The default is `Programs\smidja explorer` in your own AppData folder. Your library is not kept here: it has a data folder of its own. Models you download later go into a `models` folder here, unless you choose another in the app.
2. The parts. "A shortcut in the Start menu" is always added: the uninstaller is found through it too. "A shortcut on the desktop" and "Start with Windows, in the tray" are off unless you tick them. "rl, the command line, on the PATH for you" is ticked; it is for `rl` and assistants.
3. The last page. "Start smidja explorer now" opens the app at once.

Starting with Windows can be changed later in **Settings** › **Window and tray**.

## Install over an older version

Run the new installer as before. It finds the version installed, replaces it in the same folder and keeps your choices. If the app is running, even only in the tray, the installer asks to close it: the app finishes what it is writing and quits. Your library is copied before the new version updates it, at its next start.

A version from before the app was named smidja explorer, called Reference library, is updated the same way. It stays in its folder, with your models, and its shortcuts and starting with Windows take the new name.

An installer older than the version you have stops and changes nothing.

## Run the portable zip instead

1. Unpack the zip into any folder you can write to, such as one on a USB drive.
2. Open `smidja-explorer.exe` in it.

The portable copy works as the installed one, with two differences. It has no Start menu shortcut and no uninstaller: to remove it, delete its folder. And it never changes its own files: when a new version is out, it opens the release page for you to download.

## Related

- [The first start](first-start.md)
- [Updating the app](updates.md)
- [Uninstalling](uninstalling.md)
