---
id: guide.recognising-by-face
title: Recognising a person by face
chapter: Tags and review
lead: For a person you tagged, the app can suggest your other photos of them by their face. You switch it on for the tags you choose, confirm what is right, and say who a face is in the viewer.
version: 0.1.0
minutes: 4
screens: [boards 146, 147, 151, 156, 159]
---

# Recognising a person by face

Say you have ten photos of a cosplayer or a model, tagged with their name, and hundreds more that are not tagged. The app can look at the faces in the tagged photos and suggest the same tag where it sees a face like them. It does this only for person tags you switch it on for, and only in photos. It never names people you did not tag: their faces show in groups in **Faces**, for you to name if you want to. Nothing leaves your computer.

## Get the face models

Two models do the work: one finds faces in a photo, the other compares a face with your examples. Both run on your graphics card.

1. Open **Settings**, then **Models**.
2. Go to the last section, **Faces**.
3. Download a model under each of its two headings.

Until both are in use, nothing is matched.

## Switch it on for a person

1. Open **Tags** and choose a person tag.
2. In its panel, turn on **Recognise by face**.

A person filed as a character or a general tag has no switch: its panel says the switch is for a person, with **Make it a person**. That changes the tag's kind, one step <kbd>Ctrl</kbd>+<kbd>Z</kbd> takes back, and the switch shows, off.

The lines under the switch say how the tag stands: how many of your pictures have a face that counts, how many more photos are wanted, or how many faces it is using. The app needs five clear faces of a person before it suggests anything. Confirm a few more photos of them if it asks.

Under the lines, **Faces used** shows the faces the tag is recognised by. If one is the wrong person, press it and choose the line that says it is not them.

> **Note**
> The first tag you switch on starts the face models on all your photos, which takes a while in a large library. The Queue shows it as **Finding faces** and **Reading faces**. Drawings are never looked at.

## Answer the suggestions

Photos found by face come to **Review** like every other suggestion. To see only these, set **Found from** to the face model. For each picture, **Why** shows the face that matched, cut out of the picture.

A person tag recognised by face shows one of its faces beside its name in the sidebar and in **Tags**. A small number after it says how many pictures wait for your answer; press it to open the person in **Faces**, where you answer their suggested faces.

## Search for a person

Type `person:` and the name in the search field, or pick the person from the list under it. The search finds the pictures with the tag and those where the person's face was recognised, as long as the face models are in use and the tag has **Recognise by face** on; otherwise it finds the tag alone and a banner says why, with **Open the tag** or **Open Models**.

Under each picture a line says how it was found: **Tagged**, by face with how sure the match is, or **Tagged and by face**. A picture found by face shows the face that matched. The line above the results counts both, and two buttons follow it: one lists only the pictures found by face and not tagged yet, to tag them in one go; the other opens the ones that are not sure in **Review**.

`tag:` with the name still finds only the pictures you tagged, and `-person:` leaves out both. Assistants and `rl` find the tag alone.

## Say who a face is

Open a photo in the viewer. The panel has a part **Faces**, with a row for each face found.

1. Turn on **Show on the picture** to draw a box round each face, or point at a row.
2. Press a face's row or its box.
3. Choose **This is…** and pick the person, or type a new name.

For a suggested face, **Confirm** on its row says yes at once. Saying who a face is puts the tag on the picture and makes that face an example, the best kind the tag can get. It is also how you answer a picture with several people in it.

In a picture that already has the person's tag, the app names the face the tag uses as its example: the row shows the name with **By the picture's tag**. It is not an answer of yours and nothing is stored, but the face is already the person, so there is nothing to confirm: **Change** names someone else, and the face's menu has the line that says it is not them.

```keys
P: Faces on the picture on, off
Shift P: Draw a face
```

When <kbd>P</kbd> turns the faces on and none can be drawn, a toast says why: no person tag has **Recognise by face** on, with **Open the people in Tags**, or the picture is not a photo. The setting changes all the same, so the boxes show once faces are looked for.

> **Tip**
> **Find pictures with this face** in a face's menu lists the photos with a face like it, most alike first. It needs no tag and stores nothing.

Every face found, by person and in groups, is in the **Faces** tab: **Show all faces** under **Faces used** opens it on the person, and **All faces** in a face's menu opens it where that face is.

## Correct what was found

The models sometimes find a face where there is none, such as a print on a shirt, and miss a face that is there.

- **Not a face**: press the face's row or its box and choose **Not a face**, the last line of its menu. The box and its row go at once, and the face is never matched or used as an example. The part then says how many are marked not a face; **Show** lists them, and **It is a face** takes the answer back.
- **Draw a face**: press **Draw a face** at the end of the part, or <kbd>Shift</kbd>+<kbd>P</kbd>, and drag a box round the face on the picture. When you let go, the face's menu opens: choose **This is…** to say who it is, or press <kbd>Esc</kbd> to remove the box. A box must be at least 40 pixels of the photo a side. The app looks inside the box for the eyes, nose and mouth; when it finds none, the row says the match may be weaker.

Both are one step of undo. Faces are drawn only on photos.

## Related

- [Answering suggested tags in Review](review.md)
- [Naming the people in your photos](faces-view.md)
- [Undo and redo](undo.md)
