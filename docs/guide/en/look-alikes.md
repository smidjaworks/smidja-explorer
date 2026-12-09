---
id: guide.look-alikes
title: Look-alike groups
chapter: Sorting out
lead: The app groups pictures that are different but show something alike, such as one character, one set or one style. You look through a group, take out what doesn't belong and tag the rest in one go.
version: 0.1.0
minutes: 4
screens: [boards 11, 64]
---

# Look-alike groups

Duplicates are copies of one picture. Look-alikes are different pictures that show something similar: the same character in several poses, the photos from one set, a scene from two angles, or one artist's style. The image similarity model reads every picture in your library folders, and the app groups the ones that come out close. Nothing in a look-alike group is ever deleted.

## Open a group

1. Press **Look-alikes** under **To sort out** in the sidebar, or open **Tools** and choose **Look-alikes**.
2. Choose a group in the list on the left. Each row shows how many files the group has and how alike they are.

**Order of the groups** sorts the list by **Largest first** or **Most alike first**. On the right are the group's files, each showing how alike it is to the file the group is named after. **Open in a new tab** shows the whole group as a folder view, where you can sort, select and copy as you would anywhere else.

> **Note**
> Look-alike groups need the image similarity model, which you get from **Models**. Groups appear in the background once your pictures have been read, and they change as new pictures arrive.

## See why they look alike

Above the files, three facts tell you how the group was made. **Made with** is the model. **How alike** is the average likeness to the named file. **Grouped from** is how alike files must be to end up in a group. Under each picture, a word says why it's there:

```props
Names the group: The file most like the others
Close to it: Each is among the other's closest matches
Through others: More like other files in the group than like the named one
From a larger group: Kept when a group that was too large or too mixed got split up
```

For the full story on one file, right-click it and choose **Why it is here**, or press <kbd>I</kbd>. If a tile stands for several copies of one picture, its menu has **Show the copies**, which opens them in **Duplicates**.

## Make the groups tighter or looser

1. Press **Tighter** to keep only files that are more alike. Large groups split up, and loose ones disappear.
2. Press **Looser** to let in files that are less alike. Groups grow, and new ones appear.

Both buttons wait while the groups are rebuilt. A toast then tells you the new threshold and how many groups and files there are now. The threshold stays until you change it again. At the tightest or loosest setting, the button greys out and its tooltip tells you why.

## Take out what does not belong

1. Pick the files that don't belong. A click picks one, <kbd>Ctrl</kbd>+click adds one, and <kbd>Shift</kbd>+click adds a run.
2. Press **Take these 2 out of the group** in the bar at the bottom, or choose **Take out of this group** from the menu.

The file the group is named after always stays in it. If the whole group is wrong, press **These aren't alike** and the group leaves the list.

> **Caution: your answers are remembered**
> Files you take out aren't put back into that group, and a group you've marked as not alike won't be made again. Each answer is one step of undo, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes it back.

## Tag a whole group

1. In **Tags for all 12**, type a tag and press <kbd>Enter</kbd>. Add as many as you like. Each one shows as a chip, and a name that isn't a tag yet is marked **New**; Tag all creates it.
2. Press **Tag all**.

Every file in the group gets the tags, just as if you'd added them one by one. **Already on some:** lists tags that some files in the group already have; press one to add it to the field.

```keys
Ctrl A: Select all
Space: Select or unselect
Enter: Open the file
Shift S: Find similar
I: Why it is here
T: Tags
S: Add to favourites
```

## Related

- [Clearing out duplicates](duplicates.md)
- [Finding similar pictures](find-similar.md)
- [Models and the GPU pack](models.md)
