---
title: Privacy
lead: Your pictures, tags and review answers stay on your computer. This page lists every time the app goes online and what it sends.
---

## What stays on your computer

Everything you keep in the app lives in its data folder: thumbnails, tags, descriptions, review answers, collections and logs. Your pictures stay in your own folders. There's no account and nothing to sign in to.

The models that suggest tags, find similar pictures, recognise faces and write descriptions run on your own graphics card. No picture, or any part of one, is ever sent off to be identified.

## When the app goes online

There are only six reasons. None of them sends your files, folder names, tags or counts, and none carries a cookie or an ID.

```facts
Checking for updates | When you press Check for updates, or once a day if you've turned that on. | Asks GitHub for the newest release. The request says it comes from smidja-explorer and nothing else, not even the app's version.
Installing an update | Only when you press Install and agree to it. | Downloads the installer and its signed checksums from GitHub.
Models | When you open Models (at most once a day), press Check for new models, or download a model after reading its licence. | Fetches the list of models, then the files of the model you picked, from Hugging Face, NVIDIA, Microsoft's NuGet or GitHub.
Video support | When you press Download… or Update… in Settings, Thumbnails, and agree. | Fetches ffmpeg, the program that reads videos, from GitHub. Nothing about your videos is sent.
A picture dragged from a browser | When a browser hands over only the picture's address. Most browsers hand over the picture itself, and then nothing is fetched. | Downloads that one picture from the site it's on, with no cookies. You can turn this off in Settings › Privacy.
Finding extensions | Only if you turn on Reach the marketplace: when you open Discover or Updates, check or install, or once a day if you've turned that on. | Fetches each source's whole list of extensions and its signature, an extension's own picture when it's shown, its README when you open its page, and its package when you install it. It doesn't say what you have installed.
```

There's no usage tracking and no crash reporting. Every request the app makes is listed in Settings › Privacy, under Requests to the internet, with when it happened, where it went and what came back.

## Assistants

If you turn on Assistants (MCP), a program such as Claude Desktop can ask the app about your library over a local connection. It sees only what you allow in Settings, never the folders and tags you've marked as off limits, and every call is logged where you can read it.

> **Note**
> What the assistant does with that information is up to that program and its own privacy terms.

## Extensions

An extension you add is a program of its own on your computer. If it runs in Docker, Docker downloads its image from the registry the extension names, the first time it starts and after an update that brings a new image. That download isn't in the app's list of requests. The app gives the extension only what you allow and records what it gave. It can't see what the extension then sends to the internet, so add only ones you trust.

## This website

This site doesn't set cookies, doesn't count visitors and doesn't load anything from other sites. It's hosted on GitHub Pages and the download comes from GitHub, so GitHub's terms apply to both.
