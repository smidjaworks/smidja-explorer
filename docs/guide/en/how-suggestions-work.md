---
id: guide.how-suggestions-work
title: How the app works out its suggestions
chapter: Models and descriptions
lead: What the app does with a new picture, where a suggested tag comes from, what your answers teach it, and how it recognises a person.
version: 0.1.0
minutes: 5
screens: [board 264]
---

# How the app works out its suggestions

The app suggests tags, recognises people and finds pictures that look alike. You can use all of that without knowing how it works. This article is for when you wonder why a suggestion turned up, or what would make the next ones better.

## What happens to a new picture

When you add a library folder, or save a picture into one, the app reads the picture in the background. Whatever is on screen comes first. This part works on any computer:

```props
A thumbnail: Made first, so the folder fills in
Where it came from: Read from sidecar files, keywords, the file name and the download record
Colours and layout: Kept for searching by colour and by layout
Copies: The file is compared with your others to find duplicates
```

After that come the models you've downloaded, on your graphics card. The image similarity model also tells photos from drawings. That matters because the **Photo tagger** and the face models work on photos only.

Each time the app learns something new about a picture, it works out that picture's suggestions again. A tag you've confirmed or rejected stays as you left it.

## Where a suggested tag comes from

Five kinds of sources can name a tag. The app weighs what they say, and trusts some more than others. In this diagram, the most trusted are at the top.

![Five kinds of sources are weighed together. The result waits for you in Review, and your answers become examples.](../img/en/suggestions-tags.png)

What people wrote about a picture counts the most, such as the tags in a sidecar file. The words of a description count the least. When different kinds of sources agree, the app is surer than any one of them alone.

If the app is sure enough, the tag is **Suggested**. If it's possible but weaker, it's **Not sure**, and Review keeps it apart. Anything weaker than that isn't shown at all. A picture has only one medium, so if both photo and illustration are likely, Review asks you which one it is under **Conflicts**.

To see the sources for one picture, look at **Why** in Review, or press **Show why** in the viewer.

A suggestion becomes one of your tags only when you confirm it. The exception is a tag you gave a rule, which the app then puts on by itself. [Keeping your tags in order](tag-manager.md) explains how to set one.

## What your answers teach

The image similarity model sums up each picture as a long row of numbers. Pictures that show similar things get similar numbers. That lets the app learn a tag from your own examples:

- Once five pictures have the tag, confirmed or added by hand, the app works out what they have in common and looks for it in the rest of your library. This works even for a character too new for any model to know.
- Once you've also rejected enough pictures, it learns where the tag ends. This helps most with characters who look alike.

Until a tag has five pictures, a description you write for it in **Tag manager** gives the app something to go by. A character drawn in many different styles needs more examples. Tags put on by a rule don't count as examples, so the app can't learn from its own mistakes. The model itself never changes: what the app learned from you is kept in your library.

## How a person is recognised

Faces have two models of their own. They start only when you turn on **Recognise by face** for a person's tag.

![From a photo to a suggestion. Faces without a name are grouped in People.](../img/en/suggestions-faces.png)

The first model finds the faces in a photo. The second turns each face into a row of numbers, and two photos of the same person give similar rows. The app compares them with the person's faces you already confirmed, and needs five clear ones before it suggests anything.

How sure a match is depends on the faces alone. It doesn't rise because you gave more examples or have more people in your library. It never puts a name to a face that you haven't named yourself. [Recognising a person by face](recognising-by-face.md) takes you through it.

## How duplicates, look-alikes and similar pictures differ

```props
Duplicates: Copies of one picture, even in another size or format
Look-alikes: Different pictures that show something similar, already in groups
Find similar: The pictures closest to the one you choose
```

For duplicates, the app compares the files themselves, and then a tiny grey version of each picture. This needs no model. Look-alikes compare the rows of numbers from the image similarity model. Find similar uses those rows too when you search by content, but by layout it compares only where the lines and edges are, which needs no model either.

## What stays on your computer

All of this happens on your computer. The models run on your own graphics card, and no picture, face or answer is sent anywhere to be recognised. [Privacy](privacy.md) lists when the app does go online, and what changes if you turn on assistants or add an extension.

## Related

- [Answering suggested tags in Review](review.md)
- [Models and the GPU pack](models.md)
- [Background work and the Queue](queue.md)
