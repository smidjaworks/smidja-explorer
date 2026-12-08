---
id: guide.search-meaning
title: Searching by meaning
chapter: Searching
lead: Type a sentence, such as a knight in the rain, and the app finds the pictures that show it, though no name or tag says so.
version: 0.1.0
minutes: 3
screens: [boards 73, 86, 96]
---

# Searching by meaning

A search by words finds what a file's name, tags or text say. A search by meaning finds what a picture shows. The app compares your sentence with the pictures themselves, on your computer, with the image similarity model.

## Type a sentence

1. Open a library folder and click the search field.
2. Type what you are looking for, such as `a knight in the rain`.
3. In the list under the field, choose **Search by what the pictures show: "a knight in the rain"**, its last line. Or press <kbd>Shift</kbd>+<kbd>Enter</kbd> in the field: it searches the whole text by meaning at once, wherever the list is scrolled.

The sentence becomes a chip, **Looks like: a knight in the rain**, and the pictures that fit best come first, sorted by **Best match**. The strip under the toolbar says how many images were compared, and **This folder**, **With subfolders** and **Whole library** at the search field's end choose where, as for words. Typing `like:"a knight in the rain"` does the same.

Words and tags in the same search narrow it, and the sentence orders what is left: `tag:armor like:"in the rain"` finds armour pictures, the rainiest first.

> **Note**
> The model reads about the first 40 words of a sentence. A short one that says what is in the picture works best.

## When the model is not there yet

Searching by meaning needs the image similarity model. Without it, the line in the list is greyed out and says why, <kbd>Shift</kbd>+<kbd>Enter</kbd> does nothing, and a banner above the files offers **Open Models**. Download it under **Finding pictures** in Models.

Once it is in, the model reads your pictures in the background. Until it has read them all, a banner says how many it has; the others are not in the results yet.

## By the picture and by the description

When pictures are described, the app searches their descriptions too, and joins both into one order. This needs two more models: the description model writes a few sentences about each picture, and the text model reads them. Both are under Models, in **Describing pictures** and **Search by meaning**.

In **Details**, each of them has its own column:

```props
Best match: The two put together
By the picture: How well the picture fits, from the image similarity model
By the description: How well its description fits
From the description: The sentence of the description that fits, its words marked
```

In the grid, a small mark on a tile says which of them found it, and how sure it is. A banner says when only one of them could search, or how many pictures are not described yet.

## Search in the descriptions

The **Descriptions** tab lists what the description model wrote of each picture. While you type in the search field, the list under it offers **Search in the descriptions**: it opens the tab with your words, to search the descriptions' text by its words or a sentence by its meaning.

## Related

- [Searching by words and tags](search.md)
- [Descriptions](descriptions.md)
- [Models and the GPU pack](models.md)
