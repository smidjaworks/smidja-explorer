---
id: guide.search
title: Searching by words and tags
chapter: Searching
lead: Find files by their names, their tags and the text they carry, in the open folder, including its subfolders, or across the whole library.
version: 0.1.0
minutes: 4
screens: [board 37]
---

# Searching by words and tags

The search field is on the right of the toolbar. In a library folder, it searches file names, tags and any text the files carry: titles, captions, notes, prompts, keywords, and the text of the files saved beside them. In a folder outside the library, it only matches names.

## Search a folder or the whole library

1. Open a library folder.
2. Press <kbd>Ctrl</kbd>+<kbd>K</kbd>, or click the field. <kbd>Ctrl</kbd>+<kbd>F</kbd> and <kbd>F3</kbd> work too.
3. Type a word or two. The results update as you type, and <kbd>Enter</kbd> searches straight away.

A strip under the toolbar shows how many files match and where. Use the menu at the end of the search field to choose **This folder**, **With subfolders** or **Whole library**; a new search includes subfolders. If the whole library has more matches, a button such as **Search the whole library: 12** takes you there in one click. While a search is on, the sidebar shows the **Tags in the results**.

![A search in a library folder and its subfolders, with the strip under the toolbar showing how many files match.](../img/en/search-strip.png)

> **Note**
> The app reads the text inside new files in the background. Until it's done, a banner shows how far it has got. Names and tags are searched in every file in the meantime.

## Search by tags

1. Type `tag:` and the start of a tag's name, such as `tag:arm`. A list under the field offers matching tags, with their kind and how many files have them.
2. Choose one with <kbd>Down</kbd> and <kbd>Enter</kbd>, or click it.

The tag becomes a chip in the field, and only files where that tag is confirmed will match. You can also type the whole name after `tag:` and then a space to make the same chip. If the name has a space in it, put it in quotes, like `tag:"rim light"`. Without `tag:`, what you type is searched as words, in names, tags and text, and the list offers **Search the text for "arm"**.

To look for a tag of one kind, type that kind's key instead of `tag:`: `artist:`, `character:`, `series:`, `person:`, `subject:`, `general:` or `meta:`. `medium:art` finds art, and `medium:photo` finds photos.

## Narrow it down

You can combine any of these in one search, and a file has to match all of them:

```props
Both words: `golden armor`
Words starting with arm: `arm*`
The exact phrase: `"golden armor"`
Without a word: `-sketch`
Without a tag: `-tag:wip`
From a site: `site:pixiv`
From no known site: `site:-`
From a batch: `batch:"armor refs"`
One kind of file: `kind:video`
```

A minus leaves out a word, a phrase or a tag; `site:`, `batch:`, `kind:` and `like:` don't take one.

`kind:` accepts `image`, `video`, `media`, `document`, `text` and `other`. A site or batch search always covers the whole library, just like the site and batch entries in the sidebar.

To remove a chip, click its ×, or press <kbd>Backspace</kbd> in the empty field to remove them one at a time. <kbd>Esc</kbd> clears the text you're typing, and a second press leaves the field. The chips stay until you remove them.

## See where a file matched

In the grid, a line under each tile shows where your words were found, such as `Title: Golden armor at dusk`, with the words highlighted. In **Details**, two extra columns show the same thing: **Found in** and **Where**.

To put the best matches first, choose **Best match** in **Sort by**. If nothing matches, the empty page offers **Search the whole library** and a hint: try fewer words, or the start of a word followed by `*`.

> **Tip**
> If you keep coming back to a search, you can keep it: **Save as a view** in the strip adds it to the sidebar.

## Related

- [Searching by meaning](search-meaning.md): describe a picture in a sentence to find it by what it shows.
- [Adding tags yourself](tags-by-hand.md)
- [Pins, favourites and collections](collections.md)
