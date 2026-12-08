---
id: guide.viewer
title: The viewer
chapter: Browsing
lead: Open a picture large, step through its folder, zoom, turn and flip it without changing the file, and read everything the app knows about it in the panel beside it.
version: 0.1.0
minutes: 5
screens: [boards 3, 31, 35, 57, 79, 88, 102, 149]
---

# The viewer

The viewer shows one picture as large as the window allows, with a strip of the folder's files under it and a panel at the side. Nothing you do in the viewer changes the file itself, unless you rename or delete it.

## Open a picture and step through the folder

1. Double-click a picture, or select it and press <kbd>Enter</kbd>.
2. Press <kbd>Left</kbd> and <kbd>Right</kbd> for the picture before or after, or click one in the strip.
3. Press <kbd>Esc</kbd> to go back to the folder, to the picture you were on.

![The viewer: the picture, the tools above it and the panel at the side.](../img/en/viewer.png)

<kbd>Home</kbd> and <kbd>End</kbd> go to the first and last file. The viewer steps through the files as the folder shows them: in its order, and only those its search or filter lets through.

## Zoom, turn and flip

Above the picture, choose **Fit**, **Fill** or **100%**, or type a size in **Zoom**. While the picture is larger than the window, <kbd>N</kbd> shows a small navigator with the whole picture; drag its frame to move the view.

```keys
F: Fit
Shift F: Fill the stage
1: Actual size
+ -: Zoom in, out
.: Turn right
,: Turn left
H: Flip left to right
V: Flip top to bottom
G: Grey
N: Navigator on, off
```

<kbd>Ctrl</kbd> and the mouse wheel zooms around the pointer. A turn is kept for the file, and its tile in the grid is drawn turned too. Flips and **Grey** are for now: they stay on from picture to picture until you press them again. The panel's **View** part says what is changed; **Reset the view** puts it back as the file is.

## Full screen and the look-only viewer

Press <kbd>F11</kbd> or <kbd>Enter</kbd> in the viewer for full screen; <kbd>Esc</kbd> leaves it, and a second <kbd>Esc</kbd> goes back to the folder.

A picture opened from another screen, such as Review, Duplicates or Find similar, opens in a viewer marked **Look only**. You can look and step through that screen's list, but nothing there changes the file; the answers stay on that screen, except Review's for the picture shown (see [Answering suggested tags in Review](review.md)). **Open in its folder** opens the picture in a tab of its folder, in the full viewer.

When a picture cannot be shown at full size, the stage says why: the file is no longer there, it could not be read, it looks damaged, or the window cannot draw its format. For a file gone or unreadable, **Try again** asks for it again; for the others, **Open with the default program** opens it in the program Windows has for its type. The strip still shows its thumbnail.

## Read the panel

The panel beside the picture is in parts, each of which you can fold:

![The panel's parts, folded, with Tags open.](../img/en/viewer-panel.png)

- **File**: the name, folder, kind, size, dimensions and dates, with **Open with the default program**.
- **View**: the turn and flips you made.
- **Metadata**: what the file carries, such as the camera, the lens and the text a program wrote in it. **Show all** lists every field, **Copy all** copies them.
- **Location**: where a photo was taken, when the file says so: the place, city and country, the coordinates and the altitude. **Copy coordinates** copies them for a map.
- **Colours**: the picture's palette. Click a colour to search by it; right-click it to copy its code. **Like this palette**, or <kbd>Shift</kbd>+<kbd>C</kbd>, finds pictures with colours like these.
- **Description**, **Source**, **Sequence**, **Tags**, **Faces** and **Collections**, where the app knows them, and your **Note**: words for you alone, which search finds and no model reads.

Some parts show only when they have something for that file, such as **Location** for a photo that says where it was taken.

## Choose which parts show

1. Open **Settings** at **Viewer**.
2. Under **The panel's parts**, drag the parts into your order, or use <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Up</kbd> and <kbd>Down</kbd>.
3. Set each one to **Open at first** or **Folded at first**, or hide it.

A hidden part is listed under **Hidden**; tick it to show it again, at the end. A fold you make in the viewer is kept here too. If a key needs a hidden part, such as <kbd>T</kbd> for **Tags**, the part shows for that file.

## Related

- [Selecting several](selecting.md)
- [Searching by colour](search-colour.md)
- [Adding tags yourself](tags-by-hand.md)
