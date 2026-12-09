---
id: guide.search-meaning
title: Searching by meaning
chapter: Searching
lead: Type a sentence, such as a knight in the rain, and the app finds pictures that show it, even if no file name or tag says so.
version: 0.1.0
minutes: 3
screens: [boards 73, 86, 96]
---

# Searching by meaning

A search by words finds what a file's name, tags or text say. A search by meaning finds what a picture actually shows. The app compares your sentence with the pictures themselves, on your own computer, using the image similarity model.

## Type a sentence

1. Open a library folder and click the search field.
2. Type what you're looking for, such as `a knight in the rain`.
3. In the list under the field, choose the last line, **Search by what the pictures show: "a knight in the rain"**. Or press <kbd>Shift</kbd>+<kbd>Enter</kbd> in the field, which searches the whole text by meaning straight away, however far the list is scrolled.

The sentence turns into a chip, **Looks like: a knight in the rain**, and the pictures that fit best come first, sorted by **Best match**. The strip under the toolbar shows how many images were compared. As with words, **This folder**, **With subfolders** and **Whole library** at the end of the search field choose where to look. Typing `like:"a knight in the rain"` does the same thing.

Words and tags in the same search narrow the results, and the sentence sorts what's left. For example, `tag:armor like:"in the rain"` finds armour pictures with the rainiest first.

> **Note**
> The model reads roughly the first 40 words of a sentence. A short sentence that says what's in the picture works best.

## When the model is not there yet

Searching by meaning needs the image similarity model. Without it, the line in the list is greyed out and explains why, <kbd>Shift</kbd>+<kbd>Enter</kbd> does nothing, and a banner above the files offers **Open Models**. You can download the model under **Finding pictures** in Models.

Once it's installed, the model reads your pictures in the background. Until it has read them all, a banner shows how many it has done, and the rest don't appear in the results yet.

## By the picture and by the description

If your pictures have descriptions, the app searches those too and combines both into a single order. This needs two more models. The description model writes a few sentences about each picture, and the text model reads them. You'll find both in Models, under **Describing pictures** and **Search by meaning**.

In **Details** view, each one has its own column:

```props
Best match: The two scores combined
By the picture: How well the picture fits, from the image similarity model
By the description: How well its description fits
From the description: The sentence in the description that fits best, with its words marked
```

In the grid, a small mark on each tile shows which one found it and how sure it is. A banner tells you when only one of them could search, or how many pictures haven't been described yet.

## Search in the descriptions

The **Descriptions** tab lists what the description model wrote about each picture. While you type in the search field, the list below it offers **Search in the descriptions**. This opens the tab with your words, where you can search the descriptions' text by its words, or by the meaning of a sentence.

## Related

- [Searching by words and tags](search.md)
- [Descriptions](descriptions.md)
- [Models and the GPU pack](models.md)
