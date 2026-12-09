---
id: guide.language
title: Choosing the language
chapter: Settings
lead: The app comes in English and Czech. It follows Windows until you choose otherwise, and your own names are never translated.
version: 0.1.0
minutes: 2
screens: [board 119]
---

# Choosing the language

The app's own words, meaning its menus, buttons and messages, come in English and Czech. The names you gave things, such as folders, tags, collections and notes, stay exactly as you wrote them in either language.

## Choose the language

1. Open **Settings** and choose **Language**.
2. Under **Language of the app**, choose **Same as Windows**, **English** or **Čeština**.

![Settings › Language, with the language of the app selected.](../img/en/language.png)

The change shows straight away, in the window and in the tray icon's menu. The start-up window switches from the next start.

**Same as Windows** is selected at first. A line next to it tells you why the app is in its current language, such as **You chose Czech.** If Windows is set to a language the app hasn't been translated into, the app uses English.

## What is translated

```props
The app: Menus, buttons, messages, the keyboard help and the tray menu
Shipped names: The media the app comes with (photo, sketch) and their groups, as long as you haven't renamed them; the kinds of tags
Formats: Dates, numbers, sizes and counts
```

Dates, numbers and sizes follow the language's own conventions, so `1.2 GB` in English becomes `1,2 GB` in Czech.

## What is never translated

```props
Your names: Files, folders, tags, collections, notes and your descriptions
The models' words: Tags the taggers suggest and descriptions the model writes, which are in English
Search keys: tag:, kind:, width: and the rest, so a saved view works in either language
```

> **Tip**
> Tags suggested by a model come in English. Give a tag a second name in your own language in the tag manager, and either name will find it.

## Related

- [A tour of Settings](settings.md)
- [Keeping your tags in order](tag-manager.md)
- [Searching by words and tags](search.md)
