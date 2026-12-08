---
id: guide.sources
title: Sources, sites and batches
chapter: Bringing in and taking out
lead: The app reads where each picture in your library came from, the site, the post and the artist, and puts files that arrived together into batches you can label and open again.
version: 0.1.0
minutes: 3
screens: [boards 36, 52]
---

# Sources, sites and batches

A reference is worth more when you know where it came from. The app reads that from what is already on your computer: the record Windows keeps of a download, the file's name, and a text file saved beside it. It never looks anything up on the internet.

## Where a file came from

1. Open a picture in the viewer.
2. In the panel, open **Source**.

It shows the **Site**, the **Post** and the **Artist** where they are known, **How sure** the app is, and what it was **Found from**:

- **Download record**: Windows noted the address when the file was downloaded.
- **File name**: the name follows a pattern a site gives its files.
- **Sidecar file**: a `.txt`, `.json` or `.yaml` file of the same name lies beside it.

Sources are read in the background, in library folders only. Until a file is read, the part says **Not read yet**.

## Find the files of a site

While a library folder is open, the sidebar lists **Sites**, each with how many files came from it. Outside the library the section only says to open a library folder. Press a site to show its files from the whole library. A chip above the grid says what the view is filtered by; press its × to see the folder again.

> **Tip**
> In the search line, `site:` does the same and can be joined with words and tags.

## Batches and their labels

Files that come into a library folder close together, from one download or one copy, make a batch; a pause of 10 minutes or more starts the next. **Batches** in the sidebar lists the newest ones; **All batches** opens the **Batches** tab with every one, which you can narrow by **Site** and **When**.

To give a batch a name you will recognise:

1. Right-click it and choose **Rename the label**.
2. Type a label, such as `armor references`, and press **Save label**.

Press a batch to show its files. **Open in a new tab** in its menu opens it beside the folder you are in. **Clear the label** takes the label off again.

```keys
Up Down: Choose a batch
Enter: Open it
Ctrl Enter: Open it in a new tab
Ctrl K: Find
```

## Related

- [Searching by words and tags](search.md)
- [Clearing out duplicates](duplicates.md)
- [Export and import](export.md)
