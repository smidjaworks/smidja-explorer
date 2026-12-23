---
id: guide.import-folder
title: Importing a folder with tags
chapter: Bringing in and taking out
lead: Copy a folder of pictures into a library folder, tagging every file with tags you choose and with tags made from the names of its subfolders. The folder you import from stays as it is.
version: 0.1.0
minutes: 4
screens: [boards 63, 90, 116, 219]
---

# Importing a folder with tags

A folder from an old drive or another program is often sorted already, for example `Characters\Mira\…` or `Poses\Sitting\…`. An import copies it into your library and turns those folder names into tags, so you keep the sorting. Nothing changes in the folder you import from.

## Start an import

1. Open the library folder you want the pictures to go into.
2. Choose **Import a folder…** in **More actions** on the toolbar, or press <kbd>Ctrl</kbd>+<kbd>I</kbd>. You'll also find **Import a folder here, with tags…** when you right-click a folder.
3. Under **From**, choose the folder to import. **Into** is the folder you started from, but you can choose another.
4. Under **Tags for every file**, add any tags that all the files should have. To give a tag a kind, write the kind before a colon, such as `artist:mori_k`.
5. Press **Look through the folder**.

You can also drag a folder from Explorer onto a library folder and choose to import it, or start from **Settings** › **Backup and transfer** with **Import a folder, with tags…**.

## Tags from subfolder names

In the same dialog, tick **Also tag each file with the names of its subfolders**. Each level of subfolders gets its own row, **Level 1**, **Level 2** and so on, where you set its **Kind**, such as character or series. Set a level to **Not a tag** if its names aren't worth tagging, such as `2023` or `misc`.

Once the app has looked through the folder, the dialog lists every name under **Tags from subfolder names** and shows what it **Becomes**: a tag the library already has, a new tag, or a tag found under another name. If a name is already used by a tag of a different kind, you need to decide. Open its menu to use that tag, make a new one, choose **Another tag…**, or make it **Not a tag**.

## What is copied and what is skipped

First the app reads every file to find the ones the library folder you import into already has. Nothing is copied at this point, so if you press **Stop**, nothing is left behind.

A file with the same content as one already in that library folder is skipped, because the first dialog is set to **Skip them**. Choose **Ask me** there if you want to see the list before anything is copied, and then pick **Skip them** or **Import them too**. Copies you import anyway show up in **Duplicates**. A copy in another library folder isn't looked for: the file is imported and shows up there too.

The last dialog sums everything up: how many files were found, how many will be skipped and copied, the tags, and the free space. Press the button to start, for example **Import 120 files**. Each file gets its tags as it arrives, and the pill next to **Tools** shows the progress. You can keep working in the meantime.

> **Note**
> The files are copied, never moved. Their subfolders come along too, so `Characters\Mira` is created inside the folder you import into.

## Tag the files already in your library folder

Sometimes every file of the folder is already in that library folder, for example after you sorted them by hand and only now want the folder names as tags. Then nothing needs copying, and the last dialog asks instead: **Tag the 212 files already in D:\Refs\Art?** It shows each tag with how many files would get it, and the first few files with the tags they would get. Press **Tag 212 files**. If subfolder names still wait for an answer, the button stays greyed and says why.

If the files already have every tag, the dialog says so and there is nothing to do. When some files are new and some already there, the import copies the new ones and, with **Also tag the 40 files already in D:\Refs\Art** ticked, tags the others in the same step.

Afterwards a message shows how many files were tagged, with **Show them**, which opens them on a tab, and **Undo**, which takes all the tags off again in one step.

## See the result again

When the import finishes, you see the pictures in the folder it created, the files copied and skipped, and the tags. **Show them** lists the skipped files, and **Add the tags to these too** tags them anyway.

To see the result later, press <kbd>Ctrl</kbd>+<kbd>H</kbd> to open **History**, choose the import and press **Show the result**. The whole import is a single step of undo. Undoing it moves the copies to the recycle bin and removes their tags. The folder you imported from is never changed.

## Related

- [Library folders and other folders](library-folders.md)
- [Adding tags yourself](tags-by-hand.md)
- [Undo and redo](undo.md)
