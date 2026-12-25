---
id: guide.privacy
title: Privacy
chapter: The app itself
lead: Your pictures, tags and answers stay on your computer. This article lists every time the app goes online, what it sends, and where you can check for yourself.
version: 0.1.0
minutes: 3
screens: [boards 106, 206]
---

# Privacy

There's no account and nothing to sign in to. The app doesn't send usage statistics or crash reports. Nothing about your library leaves this computer unless you turn on assistants or add an extension that sends it.

## What stays on your computer

Everything you keep in the app lives in its data folder and nowhere else: thumbnails, tags, descriptions, your answers, collections, notes and logs. Your pictures stay where they are.

The models that suggest tags, find similar pictures, recognise faces and write descriptions all run on your own graphics card. No picture, or any part of one, is sent anywhere to be identified.

## Every time the app uses the network

The app only goes online for the reasons below, and none of these requests carries your files, paths, tags or numbers:

```facts
Updates | When you press Check for updates, or once a day if you've turned that on. | Asks GitHub for the newest release. When you agree to install, it downloads the installer and its signed checksums.
Models | When you open Models (at most once a day), press Check for new models, or download a model after accepting its licence. | Fetches the list of models, then the files of the model you chose. A version built without the list's address never asks for it.
Video support | When you press Download… or Update… in Settings, Thumbnails, and agree. | Fetches ffmpeg, the program that reads videos, from GitHub. Nothing about your videos is sent.
A picture from a browser | When a web browser drags in only a picture's address. | Downloads that one picture from the site it's on, as the browser would.
Extensions | Only with Reach the marketplace on: when you open Discover or Updates, check or install, or once a day if you've turned that on. | Fetches each source's whole list and its signature, an extension's own picture when it's shown, its README when you open its page, and its package when you install it. What you have installed isn't sent.
An extension in Docker | When it's first started, and after an update that brings a new image. | Docker, not the app, downloads its image from the registry the extension names, such as ghcr.io. You agreed to the image with its command.
```

Each one the app makes is a plain request, with no cookie, no ID and no app version. Update and model requests only say that they come from smidja-explorer.

To see the requests of the last 90 days, open **Settings**, choose **Privacy** and look under **Requests to the internet**. It shows when each was made, what it asked for, which address it went to and what came back. If there are more than 2,000, only the newest 2,000 are kept. Docker's own downloads aren't in it.

Most browsers hand over a dragged picture themselves. If you never want the app to fetch one from its address, turn off **Fetch a picture a web browser drags in as its address only** in the same place.

## Assistants and extensions

The app itself sends nothing from your library. Two things you can add may: an assistant and an extension. When you turn on **Assistants (MCP)**, a program such as Claude Desktop can read whatever you allow. They stay off until you do.

In **Privacy**, under **Never send**, you can list folders and tags that no assistant will ever see. Files you marked [NSFW](nsfw.md), and files in folders you marked, are on that list from the start. A folder on the list stays on it when you rename or move it in the app. If you rename it outside the app, the list says **Not found** beside it: add it again under its new name. **Sent list** shows how many files went to each program. In the viewer's info panel, **Sent** shows what was sent from a picture, to whom and when.

An extension is a program of its own on this computer. The app gives it only what you allowed, but can't see what it then sends to the internet. See [Adding an extension](extensions.md).

> **Note**
> What an assistant does with what it read is up to that program and its own privacy terms.

## Related

- [Letting an assistant use your library](assistants.md)
- [Updating the app](updates.md)
- [Models and the GPU pack](models.md)
