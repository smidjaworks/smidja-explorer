---
id: guide.search-colour
title: Searching by colour
chapter: Searching
lead: Find pictures where a colour takes up a good share, or pictures whose whole palette is like another picture's.
version: 0.1.0
minutes: 3
screens: [boards 78, 79, 80]
---

# Searching by colour

The app reads the main colours of every picture in your library folders, which together make up its palette. You can search by one colour or several, or find pictures with a palette like another picture's. Colour search only covers library folders.

## Pick colours from the swatches

1. Open a library folder.
2. Press **Search by colour**, the palette button after the search field.
3. Press a swatch. The search runs straight away; press the swatch again to remove it.

You can also move among the 24 swatches with the arrow keys and pick the highlighted one with <kbd>Space</kbd>. Each colour you pick becomes a chip in the search field, such as **Colour: #1f8f86**, and the pictures with the most of it come first. Under each tile is its palette, with the band of the matching colour marked.

![Search by colour: the swatches with a brown picked, above the pictures that contain it.](../img/en/colour-popover.png)

A colour counts if it covers at least 5% of the picture, and close shades count too. If you pick two colours, a picture must have both. **Clear the colours** removes them all.

> **Note**
> Colours are read in the background once a picture's thumbnail has been made. Until they've all been read, a banner says how many are done, and the rest don't show up in results yet.

## Type a hex code

1. In the same popover, type the code into **Hex code**, such as `#c03030`.
2. Press **Add**.

You can also type it straight into the search field as `color:#c03030` or `colour:c03030`. It can have three or six digits, and the `#` is optional. As you type `color:`, the list under the field offers your **Recent** colours and **Pick a colour…**. To ask for two colours at once, write `color:#c03030,#1f8f86`.

## Take a colour from a picture

1. Open a picture in the viewer.
2. In the panel, open **Colours**. It shows the picture's palette, with each band as wide as that colour's share.
3. Click a band to search by it, or right-click it and choose **Search by this colour**.

The right-click menu can also copy the colour's code.

## Pictures with a palette like this one

Right-click a picture and choose **Like this palette**, or press <kbd>Shift</kbd>+<kbd>C</kbd>. This works in the folder and in the viewer.

A tab opens, such as **Palette like knight_03.png**, with the closest palettes first. Each picture shows its palette under its name, and the tooltip says how close it is. Only pictures with a good share of the first picture's main colour are compared.

## Related

- [The viewer](viewer.md): the panel's Colours and its other parts.
- [Searching by words and tags](search.md)
- [Finding similar pictures](find-similar.md): pictures alike in what they show.
