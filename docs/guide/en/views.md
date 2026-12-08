---
id: guide.views
title: Views, sorting and tile size
chapter: Browsing
lead: Show a folder as a grid, cards, a list or details, sort it by up to three keys, group it by date and pick one tile size for every grid. Narrow it to a kind of file or a medium.
version: 0.1.0
minutes: 4
screens: [boards 22, 26, 30, 58, 66, 115]
---

# Views, sorting and tile size

The toolbar over the files sets how the open folder looks: what kind of view, in what order, and how big the pictures are. Each folder keeps the order you give it, and its view while the app runs; a folder you have not opened yet takes the view you chose last.

## Choose a view

Under **View**, choose one of four:

- **Grid**: the pictures alone, as tiles.
- **Cards**: a larger tile with the name, size and dates beside it.
- **List**: one line per file.
- **Details**: a table with a column per fact; click a column's heading to sort by it.

![The Cards view: each tile with the file's name, size and date.](../img/en/cards-view.png)

```keys
Ctrl 1: Grid
Ctrl 2: List
Ctrl 3: Details
Ctrl 4: Cards
```

## Sort by one key or several

1. Under **Sort by**, press **Added**, **Changed**, **Name** or **Size**. Press the same key again to turn the order round; the arrow beside it says which way.
2. For more keys, press **More**. Each row has a key under **First** or **Then** and a **Direction**.
3. Press **Add a key** for a second or a third key, or **Take this key out** to drop one.

**More** also offers **Kind**, **File type** and **Pixels**. In **Details**, <kbd>Shift</kbd> and a click on a column's heading adds it as the next key. **Back to one key** keeps only the first.

![Sort by, opened with More: first Added, then Changed, each newest first.](../img/en/sort-more.png)

## Keep a folder's own order

Every folder follows the **Default order** until you sort it. The order you pick in a folder stays with that folder, and the next time you open it, it is the same.

1. To change the order every other folder follows, open **Settings** at **Files** and set **Default order**.
2. To make a folder follow the default again, press **More** and choose **Use the default order**.

## Group by date

While the first key is **Added** or **Changed**, **Group by date** can be turned on in **View options** on the toolbar. Turn it on, and the files are put under headings such as Today, Last week, each month of this year and each year before. <kbd>Ctrl</kbd>+<kbd>Up</kbd> and <kbd>Ctrl</kbd>+<kbd>Down</kbd> jump to the first file of the group before or after.

## One tile size for every grid

In **Grid** and **Cards**, drag **Tile size** to one of its six sizes, or press <kbd>Ctrl</kbd>+<kbd>+</kbd> and <kbd>Ctrl</kbd>+<kbd>-</kbd>. The size is the same in every grid of pictures in the app, Review and Find similar too, and it is kept between starts.

## Show only some files

- **Filter** on the toolbar, the kind of file: **All**, **Media** (images and video), **Images**, **Video** or **Other**.
- **Medium**, in the sidebar while a library folder is open: **Photo**, **Art**, **AI-generated** or **Screenshot**. Click one to show only those; <kbd>Ctrl</kbd> and a click adds a second.

> **Note**
> A medium is suggested by the image model as the background work reads each file. Until then the **Medium** section stays, with its counts at 0.

## Related

- [Folders, tabs and the sidebar](browsing.md)
- [Selecting several](selecting.md)
- [Searching by words and tags](search.md)
