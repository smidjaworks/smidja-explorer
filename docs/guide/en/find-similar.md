---
id: guide.find-similar
title: Finding similar pictures
chapter: Searching
lead: Start from any picture, or one you drop or paste in from outside, and the app finds the pictures in your library that look most like it.
version: 0.1.0
minutes: 4
screens: [boards 25, 71, 72, 112, 221]
---

# Finding similar pictures

Find similar looks for pictures that show the same kind of thing: the same pose, the same kind of armour, the same light. It runs on your computer using the image similarity model. Once you've downloaded the model, it reads your pictures in the background.

## From a picture or a tile

1. Right-click a picture in a folder and choose **Find similar**, or press <kbd>Shift</kbd>+<kbd>S</kbd>. The same key works in the viewer.
2. A tab opens, such as **Similar to knight_03.png**, with the closest matches first. Each tile shows how alike it is.
3. To search somewhere else, open **In** above the pictures and choose **The whole library**, the folder, or the folder and all the folders inside it.

If you've selected several pictures, the menu says **Find images like these** instead. The tab then finds pictures that are like all of them together, not like any one of them. If nothing similar turns up in a folder, **Look in the whole library** widens the search.

## Alike by content or by layout

Beside **In**, **Alike by** chooses what counts as alike:

- **Content**, by the image similarity model: what is in the picture, its subject and style.
- **Layout**: where the lines and edges are, whatever the colours. A sketch finds its render, a flat version its shaded one, a crop of the same pose. It needs no model and no graphics card. Each tile says how alike it is, such as **Layout 91%**.

With Layout chosen, press <kbd>I</kbd> on a picture to see **Why it is here**: the two layouts side by side, darker where there is more edge, with the places where they differ most outlined.

> **Note**
> Content needs the image similarity model to have read the picture. Until then, or on a computer without a supported graphics card, Find similar opens on **Layout**, with Content greyed out and the reason beside it. You can get the model under **Finding pictures** in Models. The layouts of pictures added before are read in the background, on the **Layouts** line of the Queue.

## From a picture outside the library

1. Press **Search with an image**, the button just after the search field.
2. Drop a picture on it from Explorer, paste one you copied, such as from a web browser, or press **Choose a file…**.

You can also drop a picture straight onto the button or the search field. Or, with a picture on the clipboard such as a screenshot, press <kbd>Ctrl</kbd>+<kbd>V</kbd> in a folder. You can search with up to 20 pictures at once. The tab works like the one above, with the picture you searched with shown at the top, but it goes by content only: it needs the image similarity model and a supported graphics card.

A picture from outside the library can be a JPEG, PNG, WebP, GIF, AVIF or TIFF. Other formats, such as BMP, Photoshop, camera raw, Clip Studio Paint, PureRef or Krita, can't be searched with from outside. Save the picture in one of those formats first, or add its folder to the library: in the library, every picture with a thumbnail is searched with in the same way.

To keep a picture you pasted, press **Save it to a folder…** in its tab.

## Tag the pictures you pick in the results

1. Pick pictures in the tab: <kbd>Ctrl</kbd> and a click picks one, <kbd>Space</kbd> picks the one under the cursor, and <kbd>Ctrl</kbd>+<kbd>A</kbd> picks them all.
2. In the bar at the bottom, press **Tags**, or <kbd>T</kbd>, and add or remove tags on all the picked pictures at once.

The same bar can add them to favourites or to a collection.

```keys
Enter: Open the picture
Space: Pick or unpick
Ctrl A: Pick all
Shift S: Find similar again, starting from the picked pictures
Shift C: Like this palette
I: Why it is here, by layout
T: Tags
S: Add to favourites
```

## What is never sent

No part of a search leaves your computer. The model runs locally, and neither your pictures nor the ones you search with are sent anywhere. A picture from outside isn't added to the library, and nothing of it is kept after you close its tab, unless you save it.

## Related

- [Look-alike groups](look-alikes.md): similar pictures gathered from across your library.
- [Searching by colour](search-colour.md): pictures with a palette like another picture's.
- [Models and the GPU pack](models.md)
