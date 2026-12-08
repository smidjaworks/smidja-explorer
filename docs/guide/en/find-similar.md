---
id: guide.find-similar
title: Finding similar pictures
chapter: Searching
lead: From any picture, or one you drop or paste from outside, the app finds the pictures in your library that look most like it.
version: 0.1.0
minutes: 4
screens: [boards 25, 71, 72, 112]
---

# Finding similar pictures

Find similar looks for pictures alike in what they show: the same pose, the same kind of armour, the same light. It works on your computer, with the image similarity model, which reads your pictures in the background once it is downloaded.

## From a picture or a tile

1. Right-click a picture in a folder and choose **Find similar**, or press <kbd>Shift</kbd>+<kbd>S</kbd>. In the viewer the same key works.
2. A tab opens, such as **Similar to knight_03.png**, with the most alike first. Each tile says how alike it is.
3. To look somewhere else, open **In** above the pictures and choose **The whole library**, the folder, or the folder and every folder below it.

With several pictures selected, the menu says **Find images like these**: the tab finds pictures alike to all of them together, not to any one. When nothing alike is found in a folder, **Look in the whole library** widens the search.

> **Note**
> Until the image similarity model has read a picture, Find similar cannot start from it; the menu line is greyed out and says why. Get the model under **Finding pictures** in Models.

## From a picture outside the library

1. Press **Search with an image**, the button after the search field.
2. Drop a picture on it from Explorer or a browser, paste one, or press **Choose a file…**.

You can also drop a picture straight on the button or the search field, or press <kbd>Ctrl</kbd>+<kbd>V</kbd> in a folder with a picture on the clipboard, such as a screenshot. Up to 20 pictures can be searched with together. The tab is the same as above, with the picture you searched with at its head.

To keep a picture you pasted, press **Save it to a folder…** in its tab.

## Tag the pictures you pick in the results

1. Pick pictures in the tab: <kbd>Ctrl</kbd> and a click picks one, <kbd>Space</kbd> the one under the cursor, <kbd>Ctrl</kbd>+<kbd>A</kbd> all of them.
2. In the bar at the bottom, press **Tags**, or <kbd>T</kbd>, and add or take off tags for all the pictures picked.

The same bar adds them to favourites or a collection.

```keys
Enter: Open the picture
Space: Pick or unpick
Ctrl+A: Pick all
Shift+S: Find similar again, from the pictures picked
Shift+C: Like this palette
T: Tags
S: Add to favourites
```

## What is never sent

Nothing of a search leaves your computer: the model runs on it, and your pictures and the ones you search with are never sent anywhere. A picture from outside is not added to the library, and nothing of it is kept once its tab is closed, unless you save it.

## Related

- [Look-alike groups](look-alikes.md): pictures alike, gathered across your library.
- [Searching by colour](search-colour.md): pictures with a palette like another's.
- [Models and the GPU pack](models.md)
