---
title: Privacy
lead: The app is made so that your pictures, tags and answers stay on your computer. This page says when it uses the network at all, and what is sent.
---

## What stays on your computer

Everything you keep in the app: your pictures, their thumbnails, tags, descriptions, answers, collections and the logs. They are in the app's data folder and nowhere else. There is no account and nothing to sign in to.

The models that suggest tags, find similar pictures and write descriptions run on your own graphics card. No picture, and no part of one, is sent to a service to be identified.

## When the app uses the network

```facts
Checking for an update | When you press Check for updates, or once a day if you set Look for updates to Once a day | GitHub Releases, for this app's newest release. The request says only that it comes from smidja-explorer: not the app's version, nothing about your computer or your library.
Installing an update | Only when you press Download and agree to it | From GitHub: the installer and its signed list of checksums, each request saying only that it comes from smidja-explorer.
The list of models | When you open Models, at most once a day, or press Check for new models | A plain request for the list of models the app can download, saying only that it comes from smidja-explorer. A version built without the list's address never asks for it.
Downloading a model or the GPU pack | Only when you press Download, after its licence | From Hugging Face, NVIDIA, Microsoft's NuGet or GitHub. The request for the file, saying only that it comes from smidja-explorer; nothing about your library.
A picture from a web browser | When a browser drags in a picture as its address only, and Fetch a picture a web browser drags in as its address only is on | The site the picture is on, asked for that one picture, with no cookies and nothing about you or your library. Most browsers hand the picture over themselves; then nothing is fetched.
```

None of these carries a file, path, tag or number of yours, a cookie or an ID. There are no usage figures and no crash reports. Every request is listed in Settings › Privacy, under Requests to the internet: when, what, to which address and what came back.

## Assistants

If you turn on Assistants (MCP), a program such as Claude Desktop can ask the app about your library over a connection on your computer. It sees only what you allow in Settings, never the files you mark as never to send, and every call is written to a log you can read.

> **Note**
> What an assistant then does with what it read is up to that program and its own privacy terms.

## This website

This site sets no cookies, counts no visitors and loads nothing from other sites. It is served by GitHub Pages, and the download comes from GitHub; GitHub's own terms apply to both.
