---
id: guide.recognising-by-face
title: Recognising a person by face
chapter: Tags and review
lead: For a person you've tagged, the app can find your other photos of them by their face. You switch it on for the tags you choose, confirm what's right, and tell the app who a face is in the viewer.
version: 0.1.0
minutes: 4
screens: [boards 146, 147, 151, 156, 159, 213]
---

# Recognising a person by face

Say you have ten photos of a cosplayer or a model tagged with their name, and hundreds more that aren't tagged. The app can look at the faces in the tagged photos and suggest the same tag wherever it sees a similar face. It only does this for person tags you switch it on for, and only in photos. It never names people you haven't tagged. Their faces appear in groups in **People**, where you can name them if you want to. Nothing leaves your computer.

## Get the face models

Two models do the work. One finds faces in a photo, and the other compares each face with your examples. Both run on your graphics card.

1. Open **Settings**, then **Models**.
2. Go to the last section, **Faces**.
3. Download a model under each of its two headings.

Nothing is matched until both models are in use. The image similarity model, under **Finding pictures**, has to be in use too. [How the app works out its suggestions](how-suggestions-work.md) shows the steps from a photo to a suggestion.

## Switch it on for a person

1. Open **Tools**, choose **Tag manager** and then a person tag.
2. In its panel, turn on **Recognise by face**.

If a person has been filed as a character or a general tag, there's no switch. Instead, the panel explains that the switch is only for people and offers **Make it a person**. This changes the tag's kind, which you can undo with <kbd>Ctrl</kbd>+<kbd>Z</kbd>, and the switch then appears, turned off.

The lines under the switch show where the tag stands: how many of your pictures have a usable face, how many more photos are needed, or how many faces it's using. The app needs five clear faces of a person before it suggests anything. If it asks, confirm a few more photos of them.

Below those lines, **Faces used** shows the faces the tag is recognised by. If one of them is the wrong person, press it and choose the line saying it isn't them.

> **Note**
> The first tag you switch on starts the face models on all your photos, which takes a while in a large library. The Queue shows this as **Finding faces** and **Reading faces**. Drawings are never looked at.

## Answer the suggestions

Photos found by face go to **Review**, just like any other suggestion. To see only these, set **Found from** to the face model. For each picture, **Why** shows the face that matched, cut out of the picture.

A person tag that's recognised by face shows one of its faces next to its name in the sidebar and in **Tag manager**. A small number after it tells you how many pictures are waiting for your answer. Press it to open the person in **People**, where you can answer their suggested faces.

To look through more candidates yourself, choose **Find images for this tag** from the tag's menu. For a person recognised by face it lists your photos by how alike the faces are, most alike first, with a box around the face that matched. Tick the right ones and confirm them together.

## Search for a person

Type `person:` and the name in the search field, or pick the person from the list below it. The search finds pictures with the tag, plus those where the person's face was recognised, as long as the face models are in use and the tag has **Recognise by face** turned on. Otherwise it finds only the tagged pictures, and a banner explains why, with **Open the tag** or **Open Models**.

A line under each picture says how it was found: **Tagged**, by face along with how sure the match is, or **Tagged and by face**. A picture found by face shows the face that matched. The line above the results counts both kinds and is followed by two buttons. One lists only the pictures found by face that aren't tagged yet, so you can tag them in one go. The other opens the uncertain ones in **Review**.

`tag:` with the name still finds only the pictures you tagged, and `-person:` leaves out both kinds. Assistants and `smidja` find only the tagged pictures.

## Say who a face is

Open a photo in the viewer. The panel has a **Faces** part with a row for each face found.

1. Turn on **Show on the picture** to draw a box around each face, or point at a row.
2. Press a face's row or its box.
3. Choose **This is…** and pick the person, or type a new name.

For a suggested face, **Yes** on its row says yes straight away, and **Not Mira Hoshi** next to it says no. <kbd>Y</kbd> and <kbd>R</kbd> do the same for the face you point at, or the face you opened from **People**; from there the viewer then goes on to the person's next suggested face, on the same photo or the next, and <kbd>Tab</kbd> goes to the next face without answering. When you say who a face is, the tag is added to the picture and the face becomes an example, the best kind of example a tag can have. This is also how you answer for a picture with several people in it.

Saying no only takes that one face away from the person. It's never suggested for them again, and it doesn't change how their other faces are matched. If someone looks a lot like them, that person's other faces keep being suggested until you've answered each one. How sure a match is doesn't depend on how many examples a person has: someone with fifty example faces is matched on the same scale as someone with five.

In a picture that already has the person's tag, the app names the face that the tag uses as its example, and the row shows the name with **By the picture's tag**. This isn't one of your answers and nothing is stored, but the face already counts as that person, so there's nothing to confirm. **Change** names someone else, and the face's menu has the line saying it isn't them.

```keys
P: Turn faces on the picture on or off
Y: Yes, on the face opened
R: Not the person, on the face opened
Shift P: Draw a face
```

If you press <kbd>P</kbd> to turn faces on and none can be shown, a toast explains why. Either no person tag has **Recognise by face** turned on, in which case it offers **Open the people in Tag manager**, or the picture isn't a photo. The setting changes anyway, so the boxes appear once faces have been looked for.

> **Tip**
> **Find pictures with this face** in a face's menu lists photos with a similar face, most alike first. It doesn't need a tag and doesn't store anything.

Every face found, sorted by person and in groups, is in the **People** tab. **Show all 12 faces** under **Faces used** opens it at the person, and **All faces** in a face's menu opens it at that face.

## Correct what was found

The models sometimes find a face where there isn't one, such as a print on a shirt, or miss a face that's really there.

- **Not a face**: press the face's row or its box and choose **Not a face**, the last line in its menu. The box and its row disappear at once, and the face is never matched or used as an example. The part then shows how many faces are marked this way. **Show** lists them, and **It is a face** takes the answer back.
- **Draw a face**: press **Draw a face** at the end of the part, or <kbd>Shift</kbd>+<kbd>P</kbd>, and drag a box around the face on the picture. When you let go, the face's menu opens. Choose **This is…** to say who it is, or press <kbd>Esc</kbd> to remove the box. Each side of the box must be at least 40 pixels of the photo. The app looks inside the box for the eyes, nose and mouth, and if it can't find them, the row warns that the match may be weaker.

Each of these is one step of undo. You can only draw faces on photos.

## Related

- [Answering suggested tags in Review](review.md)
- [Naming the people in your photos](faces-view.md)
- [Undo and redo](undo.md)
