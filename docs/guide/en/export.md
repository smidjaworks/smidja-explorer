---
id: guide.export
title: Export and import
chapter: Bringing in and taking out
lead: Save your tags, notes, descriptions, collections, views and pins to one file, then add them to the library on another computer. Pictures are matched by their contents, so their folders can be anywhere there.
version: 0.1.0
minutes: 4
screens: [board 43]
---

# Export and import

The work you put into your library is kept in the data folder: the tags you added and answered, your notes, the descriptions you wrote, your collections, saved views and pins, the pictures you gave tags, and what you said about sequences. An export writes all of that to one file, so you can take it to another computer or keep it somewhere safe. The pictures themselves aren't included; copy them the way you normally would.

## Export the library

1. Open **Settings** and choose **Backup and transfer**.
2. Under **Export the library**, press **Export…**.
3. Check what will go in, then choose where to save the file and what to call it.
4. Press **Export**.

The dialog lists what's **In it**: confirmed and rejected tags with their kinds and other names, notes, the descriptions you wrote yourself, turns, collections and favourites, saved views, pins, batch labels, sources, the pictures you gave to tags, and your answers about duplicates, look-alikes and sequences. **Not in it** are suggestions, thumbnails and model results, including descriptions written by a model, because the app can make them again from the pictures. Your settings stay on this computer. What you said about faces isn't in it either; a copy of the library has that too.

You can keep working while the export is written; the pill next to **Tools** shows how far along it is. To export just one collection, right-click it in the sidebar and choose **Export this collection**.

> **Tip**
> Make an export now and then, and keep it on another drive. The settings page shows when you last made one. Until you [choose another folder for the copies of the library](library-copies.md), an export is the only copy of your work outside the data folder.

## Add it on another computer

1. Copy the pictures to the other computer, into any folders you like.
2. In the app there, open **Settings** › **Backup and transfer**, and under **Add from an export** press **Add tags from an export…**.
3. Choose the export file.
4. In **Where the folders are**, choose where each folder from the export is now, or **Leave it out**.
5. Press **Add**.

Files are matched by their contents, so a folder can be on a different drive or path. A folder that isn't in the library yet is added to it. Adding from an export only ever adds: nothing already in this library is removed or overwritten. If a picture here already has a note or a description of yours, yours stays, even if the one in the export is newer, and the result tells you how many were kept. The whole import is one step of undo, and its toast has **Undo**.

Pins from the export go after the ones you have in the sidebar. A pin to a folder that isn't on this computer is added too and shown as not found, so you can point it at another folder or remove it. Pins in a folder you left out are left out with it. Undo doesn't remove pins; take them off in the sidebar.

## The files that did not match

When it's done, the app tells you how many files were **Matched**, and how many were **Not found**, **Changed** or had **Several copies**. **Collections left out** counts collections that weren't added because their name was already taken here, and **Sequences left out** counts sequences the app couldn't make here. Press **Show the files not found** to list them, along with what each one carried, such as tags, a note or a description.

This list is kept with the library. After you close the result, you can open it again with **Show the files not found** under **Add from an export** in **Settings** › **Backup and transfer**. Copy the missing pictures over, then press **Look again** in the list to match the ones that have arrived. **Save the list as a text file** writes out the whole list so you can go through it.

## Related

- [Copies of the library](library-copies.md)
- [Metadata files beside the pictures](metadata-files.md)
- [Undo and redo](undo.md)
