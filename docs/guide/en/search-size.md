---
id: guide.search-size
title: Searching by size
chapter: Searching
lead: Find the pictures big enough for what you need, or only the portrait, landscape or square ones.
version: 0.1.0
minutes: 3
screens: [board 114]
---

# Searching by size

When you need a reference large enough to print or zoom into, or only tall pictures for a full-length figure, search by size. Sizes are as you see the picture, after you turned it. Sizes are searched in library folders only.

## Pictures at least so big

1. Open a library folder.
2. Press **Search by picture size**, the button after the colour search.
3. Under **Pixels**, type a number in **At least** or **At most** for the **Width**, the **Height** or the **Longer side**.

The search runs as you type, and each value is a chip in the search field, such as **Width at least 1,920**. Under each tile is its size, such as `2,560 × 1,440`. **Clear the sizes** takes them all out.

The **Longer side** is the width or the height, whichever is larger: `long:>=2000` finds pictures with at least 2,000 pixels on their long side, standing or lying.

> **Note**
> The sizes of new files are read in the background. A file whose size is not known yet is left out of a size search; the strip says how many, and a banner says how many are still to read.

## Portrait, landscape, square

1. In the same popover, choose **Portrait**, **Landscape** or **Square** under **Orientation**. **Any** takes it out.
2. To ask for a shape more exactly, choose one under **Ratio**, such as `16:9`, or **Another ratio…** to type your own.

![Search by picture size with Portrait chosen; under each tile is its size.](../img/en/size-popover.png)

A square is a picture whose sides are within 1% of each other.

## Type it in the search field

Every choice of the popover can be typed in the field too, and mixed with words and tags:

```props
Exactly so wide: width:1920
At least so tall: height:>=1080
Under so many: width:<1000
Between two: width:1000..2000
The longer side: long:>=3840
A ratio: ratio:16:9
A shape: orientation:portrait
```

While you type `width:`, the list under the field offers common values, and **Pick a size…** opens the popover. A ratio can be written `16:9`, `16/9` or `1.78`. A minus before a size leaves it out: `-orientation:square`.

When nothing is that size, the empty page says how many files the rest of the search allows, and offers **Clear the sizes**.

## Related

- [Searching by words and tags](search.md)
- [Views, sorting and tile size](views.md): sort by size to see the largest first.
- [The viewer](viewer.md)
