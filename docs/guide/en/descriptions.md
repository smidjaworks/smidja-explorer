---
id: guide.descriptions
title: Descriptions
chapter: Models and descriptions
lead: A description model writes a few sentences about each picture you ask for. You read and edit them, search them by their words or their meaning, and take the tags they suggest.
version: 0.1.0
minutes: 4
screens: [boards 83, 85, 96, 97]
---

# Descriptions

A description says what a picture shows: the subject, the setting, the style and any text in it. Search by meaning reads them, and they can suggest tags. They are written on your graphics card, by a model you choose; nothing is sent anywhere.

## Turn descriptions on

1. Open **Tools** and choose **Models**.
2. Under **Describing pictures**, press **Accept and download** on a **Description model**, after reading its licence.
3. For search by meaning through the descriptions, do the same for a **Text model** under **Search by meaning**.

Once the model is active, pictures are described only when you ask. To have every picture described, turn on **Describe the whole library in the background** under **Descriptions** on the same page. It says how long that takes at today's pace; newest pictures go first, and new pictures are described as they arrive.

## Describe pictures, a folder or a tag

- Pictures: pick them, right-click one and choose **Describe now**. They go first in the line.
- A folder: right-click it in the folder tree and choose **Describe this folder…**.
- A tag: right-click it in the sidebar and choose **Describe its pictures…**.

For a folder, a tag or more than 100 pictures, a dialog first says how many pictures there are, how many are described already and about how long it takes. Tick **Describe new pictures added to it later** to keep a folder described, then press the button, such as **Describe 240 pictures**.

The Queue's Descriptions card shows how far it is, with what you asked for under **Asked for**. There you can cancel an ask.

## Read and edit a description

In the viewer, the panel's **Description** part shows the description of the picture open, with the model that wrote it. Its menu, **More for the description**, has **Copy the description**, **Search with this description**, **Edit** and **Describe again**.

1. Choose **Edit**.
2. Change the words and press **Save**.

Your words are what search and the tags read from then on. The model's description stays under **Earlier**. If the picture is described again, yours stays shown; to go back to the model's, choose **Remove your words** in the description's menu in **Descriptions**.

## Search the descriptions

1. Open **Tools** and choose **Descriptions**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>D</kbd>.
2. Type in the search field above the list.
3. Beside it, choose **Words** for the exact words, or **Meaning** for a sentence. **Meaning** needs the text model.

The list shows each picture with its description. Narrow it by **Model**, **Described**, **Folder** and **Show**, such as only those **Could not be described**. The description chosen is at the right, with **Open**, **Edit** and **Describe again**.

```keys
Up Down: Choose a description
Enter: Open it in the viewer
Ctrl K: Search
```

## Tags suggested from descriptions

When a picture is chosen in **Descriptions**, **Tags it suggests** lists the tags its description suggests, and the words that matched are marked in it. Press a tag to confirm it on the picture, or its × to reject it. While you search by **Meaning**, **Tags like this sentence** names the tags whose own descriptions read most like what you typed.

A tag with a description of its own can be checked against each picture by the description model. Turn on **Suggest tags for the whole library in the background** under **Tags with a description** in **Settings** › **Tags**; the suggestions wait for you in **Review**.

> **Note**
> A description is never written into your files. To keep it beside the picture for another program, write a metadata file.

## Related

- [Models and the GPU pack](models.md)
- [Searching by meaning](search-meaning.md)
- [Metadata files beside the pictures](metadata-files.md)
