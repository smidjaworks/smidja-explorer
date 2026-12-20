---
id: guide.viewer
title: The viewer
chapter: Browsing
lead: Open a picture large, step through its folder, and zoom, turn and flip it without changing the file. The panel beside it shows everything the app knows about the picture.
version: 0.1.0
minutes: 6
screens: [boards 3, 31, 35, 57, 79, 81, 88, 102, 149, 256]
---

# The viewer

The viewer shows one picture as large as the window allows, with a strip of the folder's files underneath and a panel at the side. Nothing you do in the viewer changes the file itself, unless you rename or delete it.

## Open a picture and step through the folder

1. Double-click a picture, or select it and press <kbd>Enter</kbd>.
2. Press <kbd>Left</kbd> and <kbd>Right</kbd> to go to the previous or next picture, or click one in the strip.
3. Press <kbd>Esc</kbd> to go back to the folder, at the picture you were looking at.

![The viewer: the picture, the tools above it and the panel at the side.](../img/en/viewer.png)

<kbd>Home</kbd> and <kbd>End</kbd> go to the first and last file. The viewer steps through the files just as the folder shows them, in the same order, and only the ones its search or filter lets through.

## Zoom, turn and flip

Above the picture, choose **Fit**, **Fill** or **100%**, or type a size in **Zoom**. When the picture is larger than the window, press <kbd>N</kbd> to show a small navigator with the whole picture, and drag its frame to move around.

```keys
F: Fit
Shift F: Fill the stage
1: Actual size
+ -: Zoom in or out
.: Turn right
,: Turn left
H: Flip left to right
V: Flip top to bottom
G: Grey
N: Turn the navigator on or off
```

Hold <kbd>Ctrl</kbd> and turn the mouse wheel to zoom around the pointer. A turn is remembered for the file, and its tile in the grid is shown turned too. Flips and **Grey** are temporary. They stay on as you move from picture to picture, until you press them again. The panel's **View** part shows what you've changed, and **Reset the view** shows the picture as the file has it again.

## Watch a video

Double-click a video to open it in the viewer, then press **Play** or <kbd>Space</kbd>. Nothing plays until you ask for it.

```keys
Space: Play or pause
Shift Left: 5 seconds back
Shift Right: 5 seconds on
M: Turn the sound off or on
C: Turn the subtitles off or on
```

The bar under the picture shows where you are. Drag its slider to go anywhere in the video. <kbd>Left</kbd> and <kbd>Right</kbd> still go to the previous and next file. In full screen, the bar hides after two seconds and comes back when you move the mouse or press a key.

If there are subtitles beside the video, such as `film.srt` or `film.en.srt` beside `film.mp4`, the bar has a **Subtitles** button. Pick a language there, or **Off**. <kbd>C</kbd> turns them off and on again. The app remembers the language, and the next video starts with it when it has it. It reads `.srt`, `.vtt`, `.ass` and `.ssa` files, and shows their words without special styling. Subtitles stored inside the video file aren't shown.

If you leave a video and open it again, it continues from the same place, until you close the app or leave it in the tray for more than five minutes.

The app plays most MP4, MOV, MKV and WebM files. For others, such as AVI and WMV, and HEVC videos from many phones, the viewer says **This video does not play here**, and **Open with the default program** opens it in your usual player. You'll also find **Open with the default program** in the menu when you right-click a picture or a video in the grid.

## Full screen and the look-only viewer

Press <kbd>F11</kbd> or <kbd>Enter</kbd> in the viewer to go full screen. <kbd>Esc</kbd> leaves full screen, and a second <kbd>Esc</kbd> takes you back to the folder.

If you open a picture from another screen, such as Review, Duplicates or Find similar, it opens in a viewer marked **Look only**. You can look at it and step through that screen's list, but nothing you do there changes the file. Your answers stay on that screen, except for Review's answers about the picture shown (see [Answering suggested tags in Review](review.md)). **Open in its folder** opens the picture in the full viewer, in a tab of its folder.

If a picture can't be shown at full size, the stage tells you why: the file isn't there any more, it couldn't be read, it looks damaged, or the window can't display its format. If the file is gone or couldn't be read, **Try again** tries to load it again. Otherwise, **Open with the default program** opens it in the program Windows uses for that type of file. The strip still shows its thumbnail.

## Read the panel

The panel beside the picture is split into parts, and you can fold each one:

![The panel's parts, folded, with Tags open.](../img/en/viewer-panel.png)

- **File**: the name, folder, kind, size, dimensions and dates, with **Open with the default program**.
- **View**: any turns and flips you've made.
- **Metadata**: what's stored in the file, such as the camera, the lens and any text a program wrote into it. **Show all** lists every field, and **Copy all** copies them.
- **Location**: where a photo was taken, if the file says so, with the place, city and country, the coordinates and the altitude. **Copy coordinates** copies them for use in a map.
- **Colours**: the picture's palette. Click a colour to search by it, or right-click it to copy its code. **Like this palette**, or <kbd>Shift</kbd>+<kbd>C</kbd>, finds pictures with similar colours.
- **Files in this group**, when the file shown stands for several, such as a video and its subtitles. See [Files that belong together](file-operations.md#files-that-belong-together).
- **Description**, **Source**, **Sequence**, **Tags**, **Faces** and **Collections**, when the app knows them, and your own **Note**. A note is just for you: search finds it, but no model reads it.

Some parts only appear when they have something to show for that file, such as **Location** for a photo that records where it was taken.

## Photoshop, Clip Studio Paint, Krita, PureRef and camera raw

For these files, the app shows the preview that the program or the camera saved inside them, in the grid as well as in the viewer. You don't need the program, and tags, search and Find similar work from the same preview.

```props
Photoshop (.psd, .psb): The whole picture, if it was saved with maximum compatibility; otherwise a small thumbnail.
Clip Studio Paint (.clip): The canvas preview.
Krita (.kra): The whole picture, with its layers merged; in a file without it, Krita's small preview.
PureRef (.pur): The board's thumbnail, 256 pixels wide.
Camera raw (.cr2, .cr3, .nef, .arw, .dng, .raf and others): The camera's own preview. The raw data isn't decoded.
```

In the panel, **Shown** under **File** says which preview you're looking at and how big it is. If a file has none, the viewer says **No embedded preview**. An [extension](extensions.md) can add pictures for other formats.

## Choose which parts show

1. Open **Settings** at **Viewer**.
2. Under **The panel's parts**, drag the parts into the order you want, or use <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Up</kbd> and <kbd>Down</kbd>.
3. Set each one to **Open at first** or **Folded at first**, or hide it.

Hidden parts are listed under **Hidden**. Tick one to show it again; it goes back at the end. When you fold a part in the viewer, that's remembered here too. If a key needs a hidden part, such as <kbd>T</kbd> for **Tags**, the part appears for that file.

## Related

- [Selecting several](selecting.md)
- [Searching by colour](search-colour.md)
- [Adding tags yourself](tags-by-hand.md)
