---
id: guide.review
title: Answering suggested tags in Review
chapter: Tags and review
lead: The app suggests tags for the pictures in your library folders. In Review you confirm or reject them, many files at a time, and see where each suggestion came from.
version: 0.1.0
minutes: 5
screens: [boards 4, 39, 60, 92]
---

# Answering suggested tags in Review

The app suggests tags based on what it finds beside and inside your files: sidecar files, keywords, file names and download records. With a tagging model, it also suggests tags from what each picture shows. A suggestion never becomes one of your tags until you confirm it. Suggestions are only made for files in library folders.

## Turn on suggestions from the pictures

Without a tagging model, suggestions come only from what's beside and inside the files. In that case Review says **Nothing to review** and explains why, and **Open Models** takes you to the models.

1. Open **Tools** and choose **Models**.
2. Under **Tagging**, find the **Art tagger**, read its licence and press **Accept and download**.
3. The first time, the app asks about the GPU pack before the model. It runs the models on your graphics card. Press **Accept and download** for the pack, then again for the model.

Once the model is installed, it reads your pictures in the background, and new suggestions show up in Review as it goes. For photos, add the **Photo tagger** the same way.

> **Note**
> The models run on your own computer, on an NVIDIA graphics card. No picture is sent anywhere.

## Confirm and reject with the keys

1. Press **To review** under **To sort out** in the sidebar, or open **Tools** and choose **Review**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>R</kbd>.
2. At the top, choose what to review: **Suggested 12**, **Not sure 4**, **Conflicts 2**, **New names 7** or **Check again 1**. Each shows how many are waiting.
3. Choose a tag in the list on the left. Its files appear in the middle, each showing how sure the app is.
4. Untick the files that don't have the tag: click the tick, or press <kbd>Space</kbd> on the file under the cursor.
5. Press **Confirm 9 ticked**, or <kbd>A</kbd>. To say no for the ticked files instead, press **Reject 9 ticked**, or <kbd>R</kbd>.

A suggestion's files start out ticked, except files that are **Not sure**, which start unticked. The keys only act on ticked files, and the rest stay as they were; a line next to **All 12** says how many that is. When a tag has no files left to answer, the next tag is chosen for you, so you can work through the list with the keys alone.

```keys
Space: Tick or untick
Shift Click: Tick or untick a run
Shift Arrows: Tick a run with the arrows
Ctrl A: Tick all
A: Confirm ticked
R: Reject ticked
J K: Next or previous tag
Enter: Open the file
```

> **Caution: your answers are remembered**
> A tag you reject isn't suggested on that file again, and your answers are examples the app learns the tag from. If you answered by mistake, press <kbd>Ctrl</kbd>+<kbd>Z</kbd>. Each answer is one step of undo, however many files it covered.

## Answer from the viewer

Double-click a file, or press <kbd>Enter</kbd>, to see it at full size. The **In Review** part of the panel answers for the picture on screen only: **Confirm** or <kbd>A</kbd>, **Reject** or <kbd>R</kbd>, and for a conflict, **It is …** with <kbd>1</kbd> and <kbd>2</kbd>. It then shows **Confirmed** or **Rejected** and the picture stays put. <kbd>Right</kbd> moves to the next one, and <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes the answer back.

New names and Check again are read only in the viewer; answer them in Review.

## See where a suggestion came from

Above the files, **Found from** lists the sources behind the tag, each with how many files it covers. The **Found from** filter above the list shows only the tags from one source, such as a keyword in the file or a tagger.

On the right, **On this file** lists everything waiting on the file under the cursor. Below that, **Why**, with the tag's name, shows each source, how sure it was and how they add up. **Confirm 3 suggested** confirms everything suggested for that one file, and **Open in the viewer** opens it. [How the app works out its suggestions](how-suggestions-work.md) explains how the sources are weighed.

In the viewer, the tags part of the panel shows **Suggested** and **Not sure** for the open picture. Right-click a suggested tag for **Confirm**, **Reject** or **Why**, or press **Show why**. **Review this file** opens the file in Review.

## Answer conflicts

A conflict is when two sources disagree about a picture's medium: one says it's a photo, another that it's an illustration. A picture has only one medium, so you say which.

1. Choose **Conflicts** at the top, then a conflict in the list.
2. Tick the files you want to answer. Nothing is ticked to start with.
3. Press **It is photo: 3 ticked**, the button for the other candidate, or **Neither: 3 ticked**.

You can also pick the first and second candidates with the 1 and 2 keys on the number row. The app goes by the key's position, so they work with any keyboard layout.

## Answer new names

A new name is a name that a sidecar, a keyword or a site gave a file, which doesn't match any of your tags. Choose **New names** at the top, then a name in the list. The panel shows where the name was found and what kind of tag it seems to be.

- **Create the tag** turns it into a tag of the kind shown under **Kind**, and every file with that name gets it as a suggestion.
- **Another name for…** makes it another name for one of your tags, so it finds that tag from then on.
- **Not a tag** ignores the name on every file.
- **Later** leaves it for now.

To answer several at once, pick them with <kbd>Ctrl</kbd> and a click, then press **Create 3 tags as their kinds** or **Not tags**.

**Check again** lists tags that were confirmed through another name, where that name has since become a tag of its own. Tick the files that should keep it and press **Keep on 2 ticked**, or **Take off 2 ticked**.

## Related

- [Adding tags yourself](tags-by-hand.md)
- [Keeping your tags in order](tag-manager.md)
- [Models and the GPU pack](models.md)
