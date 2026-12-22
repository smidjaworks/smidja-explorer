---
id: guide.sources
title: Sources, sites and batches
chapter: Bringing in and taking out
lead: The app works out where each picture in your library came from, such as the site, the post and the artist, and groups files that arrived together into batches you can label and open again.
version: 0.1.0
minutes: 3
screens: [boards 36, 52]
---

# Sources, sites and batches

A reference is more useful when you know where it came from. The app works this out from what's already on your computer: the record Windows keeps of a download, the file's name, and any text file saved next to it. It never looks anything up on the internet.

## Where a file came from

1. Open a picture in the viewer.
2. In the panel, open **Source**.

It shows the **Site**, the **Post** and the **Artist** where they're known, **How sure** the app is, and what it was **Found from**:

- **Download record**: Windows noted the address when the file was downloaded.
- **File name**: the name follows a pattern that a site uses for its files.
- **Sidecar file**: a `.txt`, `.json` or `.yaml` file with the same name sits next to it.

Sources are read in the background, and only in library folders. Until a file has been read, this part says **Not read yet**.

## Find the files of a site

While a library folder is open, the sidebar lists **Sites**, each with the number of files that came from it. Outside the library, this section just asks you to open a library folder. Press a site to see its files from across the whole library. A chip above the grid shows what the view is filtered by; press its × to go back to the folder.

> **Tip**
> Typing `site:` in the search field does the same thing, and you can combine it with words and tags.

## Batches and their labels

Files that arrive in a library folder close together, from one download or one copy, form a batch. A gap of more than 10 minutes starts a new one. **Batches** in the sidebar lists the newest. **All batches** opens the **Batches** tab with all of them, which you can narrow down by **Site** and **When**.

To give a batch a name you'll recognise:

1. Right-click it and choose **Rename the label**.
2. Type a label, such as `armor references`, and press **Save label**.

Press a batch to see its files. **Open in a new tab** in its menu opens it alongside the folder you're in, and **Clear the label** removes the label.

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
