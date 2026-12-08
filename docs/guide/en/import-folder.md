---
id: guide.import-folder
title: Importing a folder with tags
chapter: Bringing in and taking out
lead: Copy a folder of pictures into a library folder, with tags you choose for every file and tags made from the names of its subfolders. The folder you import from stays as it is.
version: 0.1.0
minutes: 4
screens: [boards 63, 90, 116]
---

# Importing a folder with tags

A folder from an old drive or another program is often sorted already: `Characters\Mira\…`, `Poses\Sitting\…`. An import copies it into your library and turns those folder names into tags, so the sorting comes with it. Nothing is changed in the folder you import from.

## Start an import

1. Open the library folder the pictures should go into.
2. Choose **Import a folder…** in **More actions** on the toolbar, or <kbd>Ctrl</kbd>+<kbd>I</kbd>. Right-clicking a folder offers **Import a folder here, with tags…** too.
3. Under **From**, choose the folder to import. **Into** is the folder you started from; you can choose another.
4. Under **Tags for every file**, add any tags all the files should have. A kind before a colon sets the kind, such as `artist:mori_k`.
5. Press **Look through the folder**.

You can also drag a folder from Explorer onto a library folder and choose to import it, or start from **Settings** › **Data and thumbnails** with **Import a folder, with tags…**.

## Tags from subfolder names

In the same dialog, tick **Also tag each file with the names of its subfolders**. Each level of subfolders gets a row, **Level 1**, **Level 2** and so on, with its **Kind**, such as character or series. Leave a level as **Not a tag** when its names are not worth a tag, such as `2023` or `misc`.

After the look, the dialog lists every name under **Tags from subfolder names**, with what it **Becomes**: a tag the library has, a new tag, or a tag found by its other name. A name that is already a tag of another kind needs your answer: open its menu to use that tag, make a new one, choose **Another tag…**, or make it **Not a tag**.

## What is copied and what is skipped

The look reads every file first, to find the ones your library already has. Nothing is copied yet; **Stop** leaves nothing behind.

A file with the same size and MD5 as one already in the library is skipped: the first dialog says **Skip them** for those. Choose **Ask me** there to see the list before anything is copied, and then **Skip them** or **Import them too**. A copy imported too shows in **Duplicates**.

The last dialog sums it up: how many files are found, skipped and copied, the tags and the free space. Press **Import 120 files**, for example, to start. Each file gets its tags as it lands, and the pill in the status bar shows how far it is. You can keep working.

> **Note**
> The files are copied, never moved. Their subfolders come along, so `Characters\Mira` is made inside the folder you import into.

## See the result again

When the import ends, the result shows the pictures of the folder it made, the files copied and skipped, and the tags. **Show them** lists the files skipped, and **Add the tags to these too** tags them anyway.

To see the result later, press <kbd>Ctrl</kbd>+<kbd>H</kbd> to open **History**, choose the import and press **Show the result**. The whole import is one step of undo: undoing it moves the copies to the recycle bin and takes their tags off. The folder you imported from was never changed.

## Related

- [Library folders and other folders](library-folders.md)
- [Adding tags yourself](tags-by-hand.md)
- [Undo and redo](undo.md)
