---
id: guide.metadata-files
title: Metadata files beside the pictures
chapter: Bringing in and taking out
lead: Write a picture's tags, source, description and sequence into a small file beside it, so other programs and your own scripts can read them. The picture itself is never changed.
version: 0.1.0
minutes: 3
screens: [board 118]
---

# Metadata files beside the pictures

Your tags live in the app's own data folder. When another program should see them too, such as digiKam or darktable, or a script of yours, the app writes them into files beside the pictures. It never writes into a picture.

## Write metadata files

1. Pick the pictures, right-click one of them and choose **Write metadata files…**. For a whole folder, right-click it in the folder tree; for a sequence, use the same button in the viewer's **Sequence** part.
2. Under **Files**, tick the kinds of file to write.
3. Under **What goes in them**, tick what to put in: **Confirmed tags, with their kinds**, **Where it came from**, **Your description**, **Note**, **The sequence and the step**.
4. Press the button that says how many, such as **Write 24 files**.

For a folder, tick **With its subfolders** to take them too. The dialog says how many files are **To write**, how many are **Already there** and how many **Cannot be written**, such as in a read-only folder. You can keep working while they are written; **Stop** keeps the files written so far.

## What other programs read

- **A file beside each picture, for this app and scripts (picture.png.reflib.json)**: plain JSON with every fact you ticked.
- **An XMP file beside each picture, for digiKam, darktable and exiftool (picture.png.xmp)**: tags go in as keywords, with their kinds as a hierarchy, and the description as the picture's description.
- A file for each sequence, `name.sequence.reflib.json`: its steps in their order, with their roles. It is offered when the pictures are steps of a confirmed sequence.

A picture already with an XMP file from another program keeps everything of theirs if you tick **Add to XMP files another program wrote, keeping everything of theirs**. Their file goes to the recycle bin, and the merged one takes its place, so this needs deleting allowed in **Settings**.

## Write again, and undo

Under **A file of that name already there**, **Skip it** leaves every file alone. **Write it again** replaces only a file this app wrote and nobody changed since; a file another program wrote, or one you edited, is always skipped.

The whole writing is one step of undo. Undoing it moves the new files to the recycle bin, so it needs deleting allowed too; a file of the app's that was written again gets back what it held. Every file written is in the file log, too: the toast's **Show in the file log** opens it.

> **Note**
> The files stay beside the pictures. Anyone you give the folder to gets your tags, sources and notes with it.

## Related

- [Finding sequences](finding-sequences.md)
- [Export and import](export.md)
- [The file log](file-log.md)
