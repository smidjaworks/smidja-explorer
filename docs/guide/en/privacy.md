---
id: guide.privacy
title: Privacy
chapter: The app itself
lead: Your pictures, tags and answers stay on your computer. This article says every time the app uses the network, what it sends, and where you can check.
version: 0.1.0
minutes: 3
screens: [board 106]
---

# Privacy

There is no account and nothing to sign in to. The app sends no usage figures and no crash reports. Nothing about your library leaves this computer unless you switch it on, and the only thing that can be switched on is assistants.

## What stays on your computer

Everything you keep in the app is in its data folder and nowhere else: the thumbnails, tags, descriptions, your answers, collections, notes and the logs. Your pictures stay where they are.

The models that suggest tags, find similar pictures, recognise faces and write descriptions run on your own graphics card. No picture, and no part of one, is sent anywhere to be identified.

## Every time the app uses the network

The app makes a request to the internet only for these, and none of them carries a file, path, tag or number of yours:

```facts
Updates | When you press Check for updates, or once a day if you chose it | GitHub, for this app's newest release; then the installer and its signed list, when you agree to install.
Models | When you open Models, at most once a day, or press Check for new models; and when you download a model after its licence | The list of models, and the files of the model you chose. A version whose list has no address never asks for it.
A picture from a browser | When a web browser drags in a picture as its address only | The site the picture is on, as the browser asked it.
```

Each is a plain request: no cookie, no ID and not the app's version. Those of the updates and the models say only that they come from smidja-explorer.

To see each request, open **Settings**, choose **Privacy** and look under **Requests to the internet**: when, what, to which address and what came back.

Most browsers hand a dragged picture over themselves. To never fetch one by its address, turn off **Fetch a picture a web browser drags in as its address only** in the same place.

## Assistants

Assistants are the one way something of your library can leave: when you turn on **Assistants (MCP)**, a program such as Claude Desktop can read what you allow. They are off until you do.

In **Privacy**, under **Never send**, list folders and tags no assistant ever sees. **Sent list** says how many files went to each program, and the viewer's info panel shows, under **Sent to assistants**, what of a picture was sent, to whom and when.

> **Note**
> What an assistant does with what it read is up to that program and its own privacy terms.

## Related

- [Letting an assistant use your library](assistants.md)
- [Updating the app](updates.md)
- [Models and the GPU pack](models.md)
