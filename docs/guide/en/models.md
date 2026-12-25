---
id: guide.models
title: Models and the GPU pack
chapter: Models and descriptions
lead: The models that find similar pictures, suggest tags, describe pictures and recognise faces run on your own graphics card. You choose which ones to download, after reading each licence.
version: 0.1.0
minutes: 5
screens: [boards 45, 46, 84, 99]
---

# Models and the GPU pack

Browsing, search, your own tags and duplicates don't need a model. Everything else the app does with your pictures comes from models: small programs that look at each picture. They run on your NVIDIA graphics card, on this computer, and nothing is downloaded until you ask for it.

## What each purpose does

Open **Tools** and choose **Models**, or open **Settings** and choose **Models**. At the top you'll see the graphics card, the GPU pack, the model server and the models folder. Below them, each purpose has a card that says what it gives you, what waits until you have it, and its current state.

![Models: the GPU pack banner, the graphics card, the GPU pack, the model server and the models folder, then each purpose, none with a model yet.](../img/en/models-page.png)

- **Finding pictures**: **Image similarity** reads what each picture shows. Find similar, look-alike groups, tags from examples and search by a sentence all need it.
- **Tagging**: the **Art tagger** suggests tags, characters and series, and the **Photo tagger** works on photos only. You answer their suggestions in **Review**.
- **Describing pictures**: the **Description model** writes a few sentences about each picture.
- **Search by meaning**: the **Text model** reads those descriptions, so you can find pictures with a sentence that matches what they say.
- **Faces**: **Finds faces** and **Recognises faces** recognise a person you've tagged by their face, in photos.

Each role has one active model. The one marked **Recommended** is the first choice, and the rest are under **Other choices**.

## Download the GPU pack and a model

The models run on the graphics card through the GPU pack. You need it once, before your first model.

1. Press **Download the GPU pack** on the banner, or **Accept and download** on a model's row. If you start with a model, the app asks for the pack along with it.
2. In the dialog, press **Read the licence** and read it.
3. Press **Accept and download**.

Downloads run one at a time, showing how much is done and how long is left, with **Pause** and **Resume** on the row. Each file is checked before it's used, and then the model is tested on reference images. Once it says **Active**, it starts working in the background, and the Queue shows its progress.

To use a different model for a role, download it, press **Make it active** on its row, then **Switch**. Every picture is read again for the new model in the background, and the previous one keeps working until that's done.

> **Caution: a licence is remembered**
> When you accept, the licence is stored with what's installed. Read it before you accept.

On a computer without internet access, use **Where the files come from** on the model's row: it lists each file with the repository and commit it comes from, its size and its SHA-256. **Copy the addresses** gives you every file with its size and SHA-256. Put the files in the folder it names, then press **Accept and download**; any files already in place are used as they are.

## What works without an NVIDIA card

Without an NVIDIA graphics card, **Models** says **Model features are off.** Browsing, search, tagging by hand and duplicates work as usual. Find similar still goes by layout, and descriptions work through your own model server, described below. Tag suggestions from the pictures, find similar and search by what they show, look-alike groups and faces wait.

If you have the card but it or its driver is too old, the page says which one and what it needs. After you update the driver, press **Check again**.

## Move the models folder

The models are kept next to the app unless you choose another folder. They can take up several gigabytes.

1. On the **Models folder** card, press **Change**.
2. Choose the new folder.
3. Press **Move** if it's on the same drive, or **Copy and move** if it's on another.

You can keep browsing while they move, but model work waits until it's finished. Every file is checked in its new place before the app uses it. If copying to another drive stops partway, choose the same folder again and it goes on where it stopped.

## Use your own model server

The description and text models run in a model server. By default the app runs one for you. It starts when there's work to do and stops a minute after, which frees up the card's memory again.

If you already run a server with the OpenAI API on this computer, you can use that instead:

1. Under **Describing pictures**, find **Model server** and choose **Your own server**.
2. Type its address, such as `127.0.0.1:8080`, and press **Check**.
3. If your server needs a key, type it and press **Save key**.

When the server responds, the card says **Answers** and lists its models. The app never starts or stops your server, and it only accepts an address on this computer.

While your own server is set, adding a description or text model downloads nothing, because your server has its own copy; the app just checks that the model is there. If you later switch back to the app's server, such a model stops with **Stopped: your model server is no longer set**, and **Resume** downloads its files.

## Related

- [Descriptions](descriptions.md)
- [Background work and the Queue](queue.md)
- [Privacy](privacy.md)
