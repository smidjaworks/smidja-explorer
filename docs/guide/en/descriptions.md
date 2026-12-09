---
id: guide.descriptions
title: Descriptions
chapter: Models and descriptions
lead: A description model writes a few sentences about each picture you ask it to. You can read and edit them, search them by their words or their meaning, and take the tags they suggest.
version: 0.1.0
minutes: 4
screens: [boards 83, 85, 96, 97]
---

# Descriptions

A description says what a picture shows: the subject, the setting, the style and any text in it. Search by meaning reads them, and they can suggest tags. A model you choose writes them on your graphics card, so nothing is sent anywhere.

## Turn descriptions on

1. Open **Tools** and choose **Models**.
2. Under **Describing pictures**, read the licence of a **Description model** and press **Accept and download**.
3. To search the descriptions by meaning, do the same for a **Text model** under **Search by meaning**.

Once the model is active, it describes pictures only when you ask. To have every picture described, turn on **Describe the whole library in the background** under **Descriptions** on the same page. It tells you how long that will take at the current pace. The newest pictures go first, and new pictures are described as they arrive.

## Describe pictures, a folder or a tag

- Pictures: select them, right-click one and choose **Describe now**. They jump to the front of the line.
- A folder: right-click it in the folder tree and choose **Describe this folder…**.
- A tag: right-click it in the sidebar and choose **Describe its pictures…**.

For a folder, a tag or more than 100 pictures, a dialog first tells you how many pictures there are, how many are already described and roughly how long it will take. To keep a folder described as you add to it, tick **Describe new pictures added to it later**. Then press the button, such as **Describe 240 pictures**.

The Descriptions card in the Queue shows the progress, and what you asked for is listed under **Asked for**. You can cancel a request there.

## Read and edit a description

In the viewer, the **Description** part of the panel shows the open picture's description and the model that wrote it. Its menu, **More for the description**, has **Copy the description**, **Search with this description**, **Edit** and **Describe again**.

1. Choose **Edit**.
2. Change the text and press **Save**.

From then on, search and tag suggestions use your version. The model's description is kept under **Earlier**. If the picture is described again, your version stays on show. To go back to the model's, choose **Remove your words** in the description's menu in **Descriptions**.

## Search the descriptions

1. Open **Tools** and choose **Descriptions**, or press <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>D</kbd>.
2. Type in the search field above the list.
3. Next to it, choose **Words** to match the exact words, or **Meaning** to search with a sentence. **Meaning** needs the text model.

The list shows each picture with its description. You can narrow it by **Model**, **Described**, **Folder** and **Show**, for example to only the ones that **Could not be described**. The selected description appears on the right, with **Open**, **Edit** and **Describe again**.

```keys
Up Down: Choose a description
Enter: Open it in the viewer
Ctrl K: Search
```

## Tags suggested from descriptions

When you select a picture in **Descriptions**, **Tags it suggests** lists the tags its description points to, and the matching words are highlighted in the text. Press a tag to confirm it on the picture, or its × to reject it. While you search by **Meaning**, **Tags like this sentence** shows the tags whose own descriptions are closest to what you typed.

If a tag has a description of its own, the description model can check it against each picture. Turn on **Suggest tags for the whole library in the background** under **Tags with a description** in **Settings** › **Tags**. The suggestions wait for you in **Review**.

> **Note**
> Descriptions are never written into your files. To keep one next to the picture for another program, write a metadata file.

## Related

- [Models and the GPU pack](models.md)
- [Searching by meaning](search-meaning.md)
- [Metadata files beside the pictures](metadata-files.md)
