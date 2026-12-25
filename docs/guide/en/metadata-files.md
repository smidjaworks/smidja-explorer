---
id: guide.metadata-files
title: Metadata files beside the pictures
chapter: Bringing in and taking out
lead: Write a picture's tags, source, description and sequence into a small file next to it, so other programs and your own scripts can read them. The picture itself is never changed.
version: 0.1.0
minutes: 3
screens: [board 118]
---

# Metadata files beside the pictures

Your tags live in the app's own data folder. When another program needs to see them too, such as digiKam, darktable or a script of your own, the app can write them into files next to the pictures. It never writes into a picture.

## Write metadata files

1. Select the pictures, right-click one of them and choose **Write metadata files…**. For a whole folder, right-click it in the folder tree. For a sequence, use the same button in the viewer's **Sequence** part.
2. Under **Files**, tick the kinds of file you want.
3. Under **What goes in them**, tick what to include: **Confirmed tags, with their kinds**, **Where it came from**, **Your description**, **The model's description, where you wrote none**, **Note**, **The sequence and the step**.
4. Press the button with the count, such as **Write 24 files**.

For a folder, tick **With its subfolders** to include them as well. The dialog shows how many files are **To write**, how many are **Already there** and how many **Cannot be written**, for example because they're in a read-only folder. You can keep working while the files are written. **Stop** keeps the files written so far.

## What other programs read

- **A file beside each picture, for this app and scripts (picture.png.reflib.json)**: plain JSON with everything you ticked.
- **An XMP file beside each picture, for digiKam, darktable and exiftool (picture.png.xmp)**: tags go in as keywords, with their kinds as a hierarchy, and the description becomes the picture's description.
- A file for each sequence, `name.sequence.reflib.json`, with its steps in order and their roles. This is offered when the pictures are steps of a confirmed sequence.

If a picture already has an XMP file from another program, tick **Add to XMP files another program wrote, keeping everything of theirs** to keep all of its contents. The old file goes to the recycle bin and the merged one takes its place, so deleting has to be allowed in **Settings**.

## Write again, and undo

Under **A file of that name already there**, **Skip it** leaves existing files alone. **Write it again** replaces a file only if this app wrote it and nobody has changed it since. A file from another program, or one you've edited, is always skipped.

The whole write is a single undo step. Undoing it moves the new files to the recycle bin, so that also needs deleting allowed. A file that was written again, or an XMP file from another program that was added to, gets its previous contents back. Every file written is also in the file log: **Show in the file log** in the notification opens it.

> **Note**
> The files stay next to the pictures. Anyone you give the folder to gets your tags, sources and notes along with it.

## Related

- [Finding sequences](finding-sequences.md)
- [Export and import](export.md)
- [The file log](file-log.md)
