---
id: guide.language
title: Choosing the language
chapter: Settings
lead: The app speaks English and Czech. It follows Windows until you choose; your own names are never translated.
version: 0.1.0
minutes: 2
screens: [board 119]
---

# Choosing the language

The app's own words, its menus, buttons and messages, come in English and Czech. The names you gave, such as folders, tags, collections and notes, stay as you wrote them in either language.

## Choose the language

1. Open **Settings** and choose **Language**.
2. Under **Language of the app**, choose **Same as Windows**, **English** or **Čeština**.

![Settings › Language, with the language of the app chosen.](../img/en/language.png)

The change shows at once, in the window and in the tray icon's menu. The start-up window follows from the next start.

**Same as Windows** is the choice at first. Beside it, a line says why the app is in the language it is, such as **You chose Czech.** When Windows is in a language the app has no translation for, the app is in English.

## What is translated

```props
The app: Menus, buttons, messages, the keyboard help, the tray's menu
Shipped names: The media the app brought (photo, sketch) and their groups, while you have not renamed them; the kinds of tags
Formats: Dates, numbers, sizes and counts
```

Dates, numbers and sizes are written the way the language writes them, so `1.2 GB` in English is `1,2 GB` in Czech.

## What is never translated

```props
Your names: Files, folders, tags, collections, notes, your descriptions
The models' words: Tags the taggers suggest and the descriptions the model writes, in English
Search keys: tag:, kind:, width: and the rest, so a saved view works in either language
```

> **Tip**
> A tag a model suggests comes in English. Give it another name in your language in the tag manager, and both names find it.

## Related

- [A tour of Settings](settings.md)
- [Keeping your tags in order](tag-manager.md)
- [Searching by words and tags](search.md)
