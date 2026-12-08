---
id: guide.search-colour
title: Searching by colour
chapter: Searching
lead: Find the pictures where a colour has a good share, or pictures whose whole palette is like one you have.
version: 0.1.0
minutes: 3
screens: [boards 78, 79, 80]
---

# Searching by colour

The app reads the main colours of every picture in your library folders, its palette. You can search by one colour or a few, or find pictures with a palette like another's. Colours are searched in library folders only.

## Pick colours from the swatches

1. Open a library folder.
2. Press **Search by colour**, the palette button after the search field.
3. Press a swatch. The search runs at once; press it again to take it out.

The arrow keys move among the 24 swatches, and <kbd>Space</kbd> picks the one chosen. Each colour picked is a chip in the search field, such as **Colour: #1f8f86**, and the pictures with the most of it come first. Under each tile is its palette, the band of the colour found marked.

![Search by colour: the swatches, with a brown picked, over the pictures that have it.](../img/en/colour-popover.png)

A colour counts where it covers at least 5% of the picture, and near shades count too. With two colours, a picture must have both. **Clear the colours** takes them all out.

> **Note**
> The colours are read in the background, once a picture's thumbnail is made. Until all of them are, a banner says how many are read; the others are not in the results yet.

## Type a hex code

1. In the same popover, type the code in **Hex code**, such as `#c03030`.
2. Press **Add**.

You can also type it in the search field: `color:#c03030`, or `colour:c03030`, three or six digits, the `#` optional. While you type `color:`, the list under the field offers your **Recent** colours and **Pick a colour…**. `color:#c03030,#1f8f86` asks for both.

## Take a colour from a picture

1. Open a picture in the viewer.
2. In the panel, open **Colours**. It shows the picture's palette, each band as wide as its share.
3. Click a band to search by it, or right-click it and choose **Search by this colour**.

The right-click menu also copies the colour's code.

## Pictures with a palette like this one

Right-click a picture and choose **Like this palette**, or press <kbd>Shift</kbd>+<kbd>C</kbd>, in the folder or in the viewer.

A tab opens, such as **Palette like knight_03.png**, with the pictures whose colours are most alike first. Each shows its palette under its name; its tooltip says how close it is. Only pictures with a good share of the first picture's main colour are compared.

## Related

- [The viewer](viewer.md): the panel's Colours and the other parts.
- [Searching by words and tags](search.md)
- [Finding similar pictures](find-similar.md): pictures alike in what they show.
