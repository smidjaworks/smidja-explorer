---
id: guide.search-size
title: Searching by size
chapter: Searching
lead: Find pictures that are big enough for what you need, or only the portrait, landscape or square ones.
version: 0.1.0
minutes: 3
screens: [board 114]
---

# Searching by size

Search by size when you need a reference big enough to print or zoom into, or only tall pictures for a full-length figure. Sizes are measured the way you see the picture, after any turn you've given it. Size search works in library folders only.

## Pictures at least so big

1. Open a library folder.
2. Press **Search by picture size**, the button after the colour search.
3. Under **Pixels**, type a number in **At least** or **At most** for the **Width**, the **Height** or the **Longer side**.

The search runs as you type, and each value becomes a chip in the search field, such as **Width at least 1,920**. Each tile shows its size underneath, such as `2,560 × 1,440`. **Clear the sizes** removes them all.

The **Longer side** is whichever is bigger, the width or the height. So `long:>=2000` finds pictures with at least 2,000 pixels on their long side, whether they're upright or on their side.

> **Note**
> The sizes of new files are read in the background. A file whose size isn't known yet is left out of a size search. The strip says how many were left out, and a banner says how many are still to be read.

## Portrait, landscape, square

1. In the same popover, choose **Portrait**, **Landscape** or **Square** under **Orientation**. **Any** removes it again.
2. For a more exact shape, choose one under **Ratio**, such as `16:9`, or choose **Another ratio…** to type your own.

![Search by picture size with Portrait chosen; each tile shows its size underneath.](../img/en/size-popover.png)

A picture counts as square when its sides are within 1% of each other.

## Type it in the search field

Everything in the popover can also be typed in the search field, and mixed with words and tags:

```props
Exactly this wide: `width:1920`
At least this tall: `height:>=1080`
Under a size: `width:<1000`
Between two sizes: `width:1000..2000`
The longer side: `long:>=3840`
A ratio: `ratio:16:9`
A shape: `orientation:portrait`
```

As you type `width:`, the list under the field suggests common values, and **Pick a size…** opens the popover. You can write a ratio as `16:9`, `16/9` or `1.78`. Put a minus in front of a size to exclude it: `-orientation:square`.

If nothing matches the size, the empty page says how many files the rest of your search would show, and offers **Clear the sizes**.

## Related

- [Searching by words and tags](search.md)
- [Views, sorting and tile size](views.md): sort by size to see the biggest first.
- [The viewer](viewer.md)
