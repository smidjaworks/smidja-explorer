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

The app suggests tags from what it finds beside and inside your files: sidecar files, keywords, file names and download records. With a tagging model it also suggests tags from what each picture shows. A suggestion is never a tag of yours until you confirm it. Suggestions are made only for files in library folders.

## Turn on suggestions from the pictures

Without a tagging model, only what is beside and inside the files suggests tags. Review then says **Nothing to review** with a line about it, and **Open Models** takes you to the models.

1. Open **Tools** and choose **Models**.
2. Under **Tagging**, find **Art tagger**, read its licence and press **Accept and download**.
3. The first time, the app asks for **The GPU pack**, which runs the models on your graphics card. Press **Download the GPU pack**.

Once the model is installed, the background work reads your pictures and new suggestions arrive in Review as it goes. For photos, add the **Photo tagger** the same way.

> **Note**
> The models run on your computer, on an NVIDIA graphics card. No picture is sent anywhere.

## Confirm and reject with the keys

1. Press **To review** under **To sort out** in the sidebar, or open **Tools** and choose **Review**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>R</kbd>.
2. At the top, choose what to review: **Suggested 12**, **Not sure 4**, **Conflicts 2**, **New names 7** or **Check again 1**. Each says how many wait.
3. Choose a tag in the list on the left. Its files show in the middle, each with how sure the app is.
4. Untick the files that do not have the tag: a click on the tick, or <kbd>Space</kbd> on the file under the cursor.
5. Press **Confirm 9 ticked**, or <kbd>A</kbd>. To answer no for the ticked files instead, press **Reject 9 ticked**, or <kbd>R</kbd>.

A suggestion's files start ticked; a file that is **Not sure** starts unticked. The keys act only on the files ticked: the others stay as they were, and a line beside **All 12** says how many. When a tag has no files left to answer, the next one is chosen, so you can go through the list with the keys alone.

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
> A tag you reject is not suggested on that file again, and your answers are examples the app learns the tag from. If you answered by mistake, press <kbd>Ctrl</kbd>+<kbd>Z</kbd>: each answer is one step of undo, however many files it is for.

## Answer from the viewer

Double-click a file, or press <kbd>Enter</kbd>, to look at it at full size. The panel's **In Review** part answers for the picture shown only: **Confirm** or <kbd>A</kbd>, **Reject** or <kbd>R</kbd>; in a conflict, **It is …** with <kbd>1</kbd> and <kbd>2</kbd>. The part then says **Confirmed** or **Rejected** and the picture stays; <kbd>Right</kbd> shows the next one, and <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes the answer back. While the viewer is opened from Review, <kbd>R</kbd> rejects instead of turning the picture; **Turn right** in its bar still turns it. New names and Check again stay read only there.

## See where a suggestion came from

Above the files, **Found from** lists the sources behind the tag, each with on how many files. The **Found from** filter above the list shows only the tags from one source, such as a keyword in the file or a tagger.

On the right, **On this file** lists everything that waits on the file under the cursor. Below it, **Why**, with the tag's name, says each source and how sure it was, and how they add up. **Confirm 3 suggested** confirms everything suggested on that one file; **Open in the viewer** opens it.

In the viewer, the panel's tags part shows **Suggested** and **Not sure** for the picture open. Right-click a suggested tag for **Confirm**, **Reject** or **Why**, or press **Show why**. **Review this file** opens the file in Review.

## Answer conflicts

A conflict is two sources that disagree, such as two characters for one picture.

1. Choose **Conflicts** at the top, and a conflict in the list.
2. Tick the files you want to answer. Nothing is ticked first.
3. Press **It is Mira: 3 ticked**, or the other candidate, or **Neither: 3 ticked**.

The first and second candidates are also the keys 1 and 2 of the number row. The app reads the key's place, so they work on any keyboard layout.

## Answer new names

A new name is a name a sidecar, a keyword or a site gave a file that matches none of your tags. Choose **New names** at the top, and a name in the list. The panel says where the name was found and what kind it seems to be.

- **Create the tag** makes it a tag of the kind under **Kind**, and every file with the name gets it suggested.
- **Another name for…** makes it another name of a tag you have, so it finds that tag from then on.
- **Not a tag** ignores the name on every file.
- **Later** leaves it for now.

To answer several at once, pick them with <kbd>Ctrl</kbd> and a click, then press **Create 3 tags as their kinds** or **Not tags**.

**Check again** lists tags confirmed through another name that has since become a tag of its own. Tick the files that keep it and press **Keep on 2 ticked**, or **Take off 2 ticked**.

## Related

- [Adding tags yourself](tags-by-hand.md)
- [Keeping your tags in order](tag-manager.md)
- [Models and the GPU pack](models.md)
