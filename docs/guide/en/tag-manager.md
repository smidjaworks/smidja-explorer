---
id: guide.tag-manager
title: Keeping your tags in order
chapter: Tags and review
lead: The tag manager lists every tag you have. Use it to rename and merge tags, give them other names, describe them, and tidy up names that look alike.
version: 0.1.0
minutes: 6
screens: [boards 38, 49, 74, 111, 230, 231, 262, 263]
---

# Keeping your tags in order

Over time, tags pile up from all sorts of places: your own typing, sidecar files, sites and the taggers. The same thing ends up with two tags, or one name gets spelt three ways. The tag manager is where you sort this out. Every change you make there is saved straight away, and each one can be undone.

Open **Tools** and choose **Tag manager**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>T</kbd>. Wherever a tag appears in the app, its menu also has **Manage this tag**.

## Find a tag and rename it

1. Type in **Find a tag or another name** at the top, or choose a kind on the left.
2. Choose the tag in the table. Its panel opens on the right.
3. Change its **Name** and press <kbd>Enter</kbd>.

For each tag, the table shows how many **Files** have it and on how many it's **Suggested**. The wider the table, the more it shows: its **Kind** and **Other names**, then which files it **Applies to** and its **Description**. Click a column heading to sort by it. To change a tag's kind, use **Kind** in the panel. **New tag**, or <kbd>Ctrl</kbd>+<kbd>N</kbd>, makes a tag before any file has it.

On a very wide screen, the files of the chosen tag show beside its panel, newest first, with the files it's only suggested on a click away. Double-click a file to open it in the viewer, or press **Show all** to see them all as a folder view filtered by the tag.

![The tag manager: the kinds on the left, the tags in the table, and the panel for the selected tag, knight.](../img/en/tag-manager.png)

If another tag of the same kind already has the new name, the panel tells you and offers **Merge into it**.

## Merge tags that are the same thing

1. Select the tags in the table. <kbd>Ctrl</kbd> and a click adds one.
2. Press **Merge the 3 selected…**, or right-click one of them.
3. Under **Keep the name**, choose which name stays, or choose **Another name…** to type a new one.
4. Check **After the merge**, then press **Merge 3 tags into “knight”**.

All the files move to the tag you keep, and the other names become its other names, so typing them still finds it. For a single tag, **Merge into another tag** at the bottom of its panel does the same.

> **Tip**
> Merge when two tags mean the same thing. When a name is just another way of writing a tag, add it as another name instead, and no files have to move.

## Give a tag other names

Other names are different spellings, scripts or site names for the same tag, such as `雷電将軍` for `raiden shogun`. Typing one finds the tag, and if a file's sidecar or site uses one, the tag is suggested for that file.

1. Choose the tag.
2. Under **Other names**, type the name in **Add a name** and press <kbd>Enter</kbd>.

To remove one, open its menu and choose **Remove**. If another name is really a tag in its own right, choose **This is a different tag…**.

## Describe a tag and say what it applies to

1. Choose the tag.
2. In **Description**, write what a picture with this tag shows, one phrase on each line. Several plain phrases find more than one long sentence.
3. Under **Applies to**, choose **Any**, **Images** or **Videos**.

A description makes suggestions from pictures and their descriptions more accurate. It also lets **Find images for this tag** look for matching pictures before you've given any examples. **How it is suggested** shows the words it looks for in pictures' descriptions. A tag that applies to images only is never suggested for a video. **Links** holds web pages about the tag, which open in your browser.

## Have a tag put on by itself

If the image model is good at telling a tag, it can put it on without asking you. Every tag starts with this switched off. You'll see it for tags that have a description or enough examples, once an image model is installed.

1. Choose the tag and find **Put on by itself** in its panel.
2. In **From (%)**, set how sure the image model has to be, from 50 to 99. A lower number finds more files and is wrong more often. The panel shows how many files it would tag now.
3. Turn the switch on. The app shows the files it's least sure of, because that's where the mistakes are. Press **Show them all** to look through them first, or **Tag 120 files** to go ahead.

The app can already tell **photo** and **illustration** apart with the larger SigLIP 2 model, without examples from you. These two tags have one more choice, **How to decide**:

- **Balanced** makes two scores into one and finds the most files.
- **Extra sure** also asks each of the two scores to be at least 80%. It finds fewer files and is wrong less often.

Sketches count as illustrations, and a very realistic picture made by AI can still pass for a photo. Once you've confirmed five files, the app learns from yours too and the choice goes away. If you describe a medium in your own words, all of them are told by their descriptions instead.

New files then get the tag as they're read. **What it has done** lists each time it tagged files, and **Take back** takes that whole lot off again. Tags you confirmed yourself stay, and a tag you've rejected is never put back.

In the viewer, such a tag says **Put on by your rule**. Press **Confirm** to make it yours, or **Not illustration** to take it off. Only your own answers teach the app, so a rule can't learn from its own mistakes. To list the tags with a rule, use the **Put on by itself** filter above the table.

## Give a tag a picture

A tag can have a picture of its own, shown beside its name in the sidebar and in lists, and larger in its panel. Without one, a person recognised by face shows that face, and any other tag shows its kind's icon.

1. Choose the tag, then press **Choose a picture…** under its name. If it already shows a picture or a face, the button is **Change the picture**.
2. Choose one of the files with the tag, or press **Another file of the library…** or **From a file on disk…**.
3. Drag the square over the part you want. The wheel or **Size** makes it larger or smaller, and the arrow keys move it.
4. Press **Use this picture**.

You can also start from an image: right-click it and choose **Use as the picture of a tag…**. The image doesn't get the tag, and no file is changed or moved. The app keeps its own small copy, so the picture stays even if the file is later gone. To take it away, choose **Remove the picture**, or **Back to the face** for a person.

## Tidy names that look alike

On the left, **Needs attention** collects things worth a look. **Alike names** lists pairs of tags with similar names, names that are also another tag's other name, and the same name used in two kinds.

1. Choose **Alike names**.
2. For each pair, press **Merge into "knight"** to make them one tag, or **Not the same**.

A pair you mark **Not the same** won't be listed again. **On no file** lists tags that no file has any more, and **Used often, no description** lists tags worth describing. To delete a tag, press **Delete the tag from 12 files** in its panel. The files keep everything else.

**Other names to look at** lists other names that may belong to a different tag. **Names from sites** takes you to the new names waiting in Review. **Ignored names** lists the names that are never suggested, those you said are not tags and a few that came with the app, and **Stop ignoring** lets one be suggested again.

## Related

- [Adding tags yourself](tags-by-hand.md)
- [Answering suggested tags in Review](review.md)
- [Descriptions](descriptions.md)
