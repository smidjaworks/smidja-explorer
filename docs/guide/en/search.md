---
id: guide.search
title: Searching by words and tags
chapter: Searching
lead: Find files by their names, their tags and the text they carry, in the open folder, with its subfolders or across the whole library.
version: 0.1.0
minutes: 4
screens: [board 37]
---

# Searching by words and tags

The search field is at the right of the toolbar. In a library folder it searches the files' names, their tags and the text they carry: titles, captions, notes, prompts, keywords and the text of the files beside them. In a folder outside the library it only matches names.

## Search a folder or the whole library

1. Open a library folder.
2. Press <kbd>Ctrl</kbd>+<kbd>K</kbd>, or click the field. <kbd>Ctrl</kbd>+<kbd>F</kbd> and <kbd>F3</kbd> do the same.
3. Type a word or two. The files follow as you type; <kbd>Enter</kbd> searches at once.

A strip under the toolbar says how many files match and where. Choose **This folder**, **With subfolders** or **Whole library** in the menu at the search field's end; a search starts with subfolders. When the whole library holds more, a button such as **Search the whole library: 12** goes there in one press. While a search is on, the sidebar's tags are the **Tags in the results**.

![A search in a library folder and its subfolders: the strip under the toolbar says how many files match.](../img/en/search-strip.png)

> **Note**
> The text inside new files is read in the background. Until all of it is, a banner says how far it is; names and tags are searched in every file meanwhile.

## Search by tags

1. Type the start of a tag's name. A list under the field offers the tags that fit, with their kind and how many files carry them.
2. Choose one with <kbd>Down</kbd> and <kbd>Enter</kbd>, or click it.

The tag becomes a chip in the field, and only the files where it is confirmed match. Typing `tag:` and the name, then a space, makes the same chip; put the name in quotes when it has a space, as `tag:"rim light"`. The list's last line, such as **Search the text for "arm"**, searches the words instead.

To ask for a tag of one kind, type the kind's key in place of `tag:`: `artist:`, `character:`, `series:`, `person:`, `subject:`, `general:` or `meta:`. `medium:art` finds the art, `medium:photo` the photos.

## Narrow it down

These can be mixed in one search, and every one must fit:

```props
Both words: golden armor
Words starting with arm: arm*
The words together: "golden armor"
Without a word: -sketch
Without a tag: -tag:wip
From a site: site:pixiv
From no known site: site:-
From a batch: batch:"armor refs"
One kind of file: kind:video
```

`kind:` takes `image`, `video`, `media`, `document`, `text` and `other`. A site or a batch always searches the whole library, as the sidebar's do.

A chip goes with its ×, or with <kbd>Backspace</kbd> in the empty field, one a press. <kbd>Esc</kbd> empties the text you are typing and, pressed again, leaves the field; the chips stay until you take them out.

## See where a file matched

In the grid, a line under each tile shows where the words were found, such as `Title: Golden armor at dusk`, the words marked. In **Details** two more columns say the same: **Found in** and **Where**.

To have the files that match best first, choose **Best match** in **Sort by**. When nothing matches, the empty page offers **Search the whole library**, and a hint: fewer words, or the start of a word with `*`.

> **Tip**
> A search you come back to can be kept: **Save as a view** in the strip puts it in the sidebar.

## Related

- [Searching by meaning](search-meaning.md): a sentence finds pictures by what they show.
- [Adding tags yourself](tags-by-hand.md)
- [Pins, favourites and collections](collections.md)
