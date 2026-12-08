---
id: guide.tag-manager
title: Keeping your tags in order
chapter: Tags and review
lead: The tag manager lists every tag you have. Rename and merge tags, give them other names, describe them, and tidy the names that look alike.
version: 0.1.0
minutes: 5
screens: [boards 38, 49, 74, 111]
---

# Keeping your tags in order

Over time, tags pile up from many places: your own typing, sidecar files, sites and the taggers. The same thing ends up under two names, or a name is spelt three ways. The tag manager is where you put this right. Every change in it is saved at once and is one step of undo.

Open **Tools** and choose **Tag manager**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>T</kbd>. From a tag anywhere in the app, its menu has **Manage this tag**.

## Find a tag and rename it

1. Type in **Find a tag or another name** at the top, or choose a kind on the left.
2. Choose the tag in the table. Its panel opens on the right.
3. Change its **Name** and press <kbd>Enter</kbd>.

The table says each tag's **Kind**, which files it **Applies to**, its **Other names**, on how many **Files** it is and on how many it is **Suggested**. A click on a column's head sorts by it. To change the kind, choose it in the panel's **Kind**.

![The tag manager: the kinds at the left, the tags in the table, and the panel of the one chosen, knight.](../img/en/tag-manager.png)

If another tag of the same kind has the new name already, the panel says so and offers **Merge into it**.

## Merge tags that are the same thing

1. In the table, pick the tags: <kbd>Ctrl</kbd> and a click adds one.
2. Press **Merge the 3 selected…**, or right-click one of them.
3. Under **Keep the name**, choose which name stays, or **Another name…** to type a new one.
4. Read **After the merge**, then press **Merge 3 tags into "knight"**.

The files of every tag move to the one kept, and the other names become its other names, so typing them still finds it. For one tag, **Merge into another tag** at the foot of its panel does the same.

> **Tip**
> Merge when two tags are the same thing. When a name is only another way to write a tag, add it as another name instead: no files move.

## Give a tag other names

Other names are other spellings, scripts and site names of the same tag, such as `雷電将軍` for `raiden shogun`. Typing one finds the tag, and a file whose sidecar or site has one gets the tag suggested.

1. Choose the tag.
2. Type the name in **Add a name** under **Other names**, and press <kbd>Enter</kbd>.

To take one away, open its menu and choose **Remove**. If an other name is really a tag of its own, choose **This is a different tag…**.

## Describe a tag and say what it applies to

1. Choose the tag.
2. Write a sentence or two in **Description**: what a picture with the tag shows.
3. Under **Applies to**, choose **Any**, **Images** or **Videos**.

A description makes the suggestions from pictures and their descriptions surer, and lets **Find images for this tag** look for pictures like it before you have examples. **How it is suggested** shows the words found in pictures' descriptions. A tag that applies to images only is never suggested on a video. **Links** keeps web pages about the tag, which open in your browser.

## Tidy names that look alike

On the left, **Needs attention** gathers what is worth a look. **Alike names** lists pairs of tags whose names are alike, a name that is another tag's other name, and the same name in two kinds.

1. Choose **Alike names**.
2. For each pair, press **Merge into "knight"** to make them one, or **Not the same**.

A pair you call **Not the same** is not listed again. **On no file** lists tags no file has any more, and **Used often, no description** the tags worth describing. To delete a tag, press **Delete the tag from 12 files** in its panel: the files keep everything else.

## Related

- [Adding tags yourself](tags-by-hand.md)
- [Answering suggested tags in Review](review.md)
- [Descriptions](descriptions.md)
