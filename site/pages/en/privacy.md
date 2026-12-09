---
title: Privacy
lead: The app is built so your pictures, tags and review answers stay on your computer. This page lists every time it goes online, and what it sends.
---

## What stays on your computer

Everything you keep in the app stays in its data folder: your pictures, their thumbnails, tags, descriptions, review answers, collections and logs. There's no account and nothing to sign in to.

The models that suggest tags, find similar pictures and write descriptions run on your own graphics card. No picture, or any part of one, is sent anywhere to be identified.

## When the app uses the network

```facts
Checking for an update | When you press Check for updates, or once a day if you set Look for updates to Once a day | GitHub Releases, for this app's newest release. The request says only that it comes from smidja-explorer: not the app's version, nothing about your computer or your library.
Installing an update | Only when you press Download and agree to it | From GitHub: the installer and its signed list of checksums, each request saying only that it comes from smidja-explorer.
The list of models | When you open Models, at most once a day, or press Check for new models | A plain request for the list of models the app can download, saying only that it comes from smidja-explorer. A version built without the list's address never asks for it.
Downloading a model or the GPU pack | Only when you press Download, after its licence | From Hugging Face, NVIDIA, Microsoft's NuGet or GitHub. The request for the file, saying only that it comes from smidja-explorer; nothing about your library.
A picture from a web browser | When a browser drags in a picture as its address only, and Fetch a picture a web browser drags in as its address only is on | The site the picture is on, asked for that one picture, with no cookies and nothing about you or your library. Most browsers hand the picture over themselves; then nothing is fetched.
```

None of these requests includes your files, paths, tags or counts, and none carries a cookie or an ID. There's no usage tracking and no crash reporting. Every request is listed in Settings › Privacy, under Requests to the internet: when it was made, what it asked for, where it went and what came back.

## Assistants

If you turn on Assistants (MCP), a program such as Claude Desktop can ask the app about your library over a local connection. It only sees what you allow in Settings, never the files you've marked as never to send, and every call is logged where you can read it.

> **Note**
> What the assistant does with that information is up to that program and its privacy terms.

## This website

This site doesn't set cookies, doesn't count visitors and doesn't load anything from other sites. It's hosted on GitHub Pages and the download comes from GitHub, so GitHub's terms apply to both.
