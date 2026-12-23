---
id: guide.views
title: Views, sorting and tile size
chapter: Browsing
lead: Show a folder as a grid, cards, a list or details, sort it by up to three keys, group it by date, and pick one tile size for every grid. You can also narrow it to one kind of file or medium.
version: 0.1.0
minutes: 4
screens: [boards 22, 26, 30, 58, 66, 115]
---

# Views, sorting and tile size

The toolbar above the files sets how the open folder looks: the kind of view, the order, and how big the pictures are. Each folder keeps the order you give it, and keeps its view while the app is running. A folder you haven't opened yet uses the view you chose last.

## Choose a view

Under **View**, choose one of four:

- **Grid**: just the pictures, as tiles.
- **Cards**: a bigger tile with the name, size and date under the picture.
- **List**: one line per file.
- **Details**: a table with a column for each fact. Click a column heading to sort by it.

![The Cards view: each tile with the file's name, size and date.](../img/en/cards-view.png)

```keys
Ctrl 1: Grid
Ctrl 2: List
Ctrl 3: Details
Ctrl 4: Cards
```

## Sort by one key or several

1. Under **Sort by**, press **Added**, **Changed**, **Name** or **Size**. Press it again to reverse the order; the arrow next to it shows which way it goes.
2. To sort by more than one key, press **More**. Each row has a key under **First** or **Then**, and a **Direction**.
3. Press **Add a key** for a second or third key, or **Take this key out** to remove one.

**More** also offers **Kind**, **File type** and **Pixels**. In **Details**, hold <kbd>Shift</kbd> and click a column heading to add it as the next key. **Back to one key** keeps only the first.

![Sort by, opened with More: first Added, then Changed, both newest first.](../img/en/sort-more.png)

## Keep a folder's own order

Every folder follows the **Default order** until you sort it. Once you pick an order in a folder, it stays with that folder, and it's the same the next time you open it.

1. To change the order that all other folders follow, open **Settings** at **Browsing** and set **Default order**.
2. To make a folder follow the default again, press **More** and choose **Use the default order**.

## Group by date

When the first key is **Added** or **Changed**, you can turn on **Group by date** in **View options** on the toolbar. The files are then grouped under headings such as Today and Last week, one for each month of this year, and one for each earlier year. <kbd>Ctrl</kbd>+<kbd>Up</kbd> and <kbd>Ctrl</kbd>+<kbd>Down</kbd> jump to the first file of the previous or next group.

## One tile size for every grid

In **Grid** and **Cards**, drag **Tile size** to one of its six sizes, or press <kbd>Ctrl</kbd>+<kbd>+</kbd> and <kbd>Ctrl</kbd>+<kbd>-</kbd>. The size applies to every grid of pictures in the app, including Review and Find similar, and it's kept between starts.

## Show only some files

- **Filter** on the toolbar picks the kind of file: **All**, **Media** (images and video), **Images**, **Video** or **Other**.
- **Medium**, in the sidebar while a library folder is open, offers **Photo**, **Art**, **AI-generated**, **Screenshot** and **Video**. Click one to show only those, or <kbd>Ctrl</kbd> and click to add a second.

> **Note**
> The image model suggests each picture's medium as it reads the files in the background. Until then, the **Medium** section is still there, with those counts at 0. **Video** needs no model: the file itself says it is one, so a video takes no other medium.

## Related

- [Folders, tabs and the sidebar](browsing.md)
- [Selecting several](selecting.md)
- [Searching by words and tags](search.md)
