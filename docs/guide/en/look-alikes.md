---
id: guide.look-alikes
title: Look-alike groups
chapter: Sorting out
lead: The app puts together pictures that are different but alike in what they show, such as one character, one set or one style. You look through a group, take out what does not belong and tag the rest at once.
version: 0.1.0
minutes: 4
screens: [boards 11, 64]
---

# Look-alike groups

Duplicates are copies of one picture. Look-alikes are different pictures that show something alike: the same character in several poses, the photos of one set, a scene from two angles, or one artist's style. The image similarity model reads every picture in your library folders, and the app groups the ones it finds close. Nothing in a look-alike group is ever deleted.

## Open a group

1. Press **Look-alikes** under **To sort out** in the sidebar, or open **Tools** and choose **Look-alikes**.
2. Choose a group in the list at the left. Each row says how many files it has and how alike they are.

**Order of the groups** sorts the list by **Largest first** or **Most alike first**. On the right are the group's files, each with how alike it is to the file the group is named by. **Open in a new tab** shows the whole group as a folder view, where you can sort, select and copy as anywhere else.

> **Note**
> Look-alike groups need the image similarity model, from **Models**. Groups appear in the background once your pictures are read, and change as new pictures arrive.

## See why they look alike

Above the files, three facts say how the group was made: **Made with**, the model; **How alike**, on average, to the named file; and **Grouped from**, how alike files must be to be grouped. Under each picture a word says why it is there:

```props
Names the group: The file most like the others
Close to it: Each is among the files most like the other
Through others: Like other files of the group more than the named one
From a larger group: Kept when a group too large or too mixed was broken up
```

For the full answer about one file, right-click it and choose **Why it is here**, or press <kbd>I</kbd>. A tile that stands for several copies of one picture has **Show the copies** in its menu, which opens them in **Duplicates**.

## Make the groups tighter or looser

1. Press **Tighter** to keep only files more alike. Large groups split, and loose ones go.
2. Press **Looser** to let less alike files join. Groups grow, and new ones appear.

While the groups are made again both buttons wait, and a toast then says the new bar and how many groups and files there are now. The bar stays until you change it again. At the tightest or loosest bar the button greys out, and its tooltip says why.

## Take out what does not belong

1. Pick the files that do not belong: a click picks one, <kbd>Ctrl</kbd> and a click adds one, <kbd>Shift</kbd> and a click a run.
2. Press **Take these 2 out of the group** in the bar at the bottom, or choose **Take out of this group** from the menu.

The file the group is named by stays in it. If the whole group is wrong, press **These aren't alike**: the group goes from the list.

> **Caution: your answers are remembered**
> Files taken out are not put back in that group, and a group you said is not alike is not made again. Each answer is one step of undo, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes it back.

## Tag a whole group

1. In **Tags for all 12**, type a tag and press <kbd>Enter</kbd>. Add as many as you like; each shows as a chip, and a name that is not a tag yet is marked **New**: Tag all makes it.
2. Press **Tag all**.

Every file of the group gets the tags, as if you had added them one by one. **Already on some:** lists the tags some files of the group have; press one to take it into the field.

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
