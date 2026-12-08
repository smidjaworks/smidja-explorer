---
id: guide.models
title: Models and the GPU pack
chapter: Models and descriptions
lead: The models that find similar pictures, suggest tags, describe pictures and recognise faces run on your own graphics card. You choose which to download, after reading each licence.
version: 0.1.0
minutes: 5
screens: [boards 45, 46, 84, 99]
---

# Models and the GPU pack

Browsing, search, your own tags and duplicates need no model. The rest of what the app does with your pictures comes from models: small programs that look at each picture. They run on your NVIDIA graphics card, on this computer, and nothing is downloaded until you ask.

## What each purpose does

Open **Tools** and choose **Models**, or open **Settings** and choose **Models**. At the top are the graphics card, the GPU pack, the model server and the models folder. Under them, each purpose is a card that says what it gives, what waits without it, and its state.

![Models: the GPU pack's banner, the graphics card, the GPU pack, the model server and the models folder, then each purpose, none with a model yet.](../img/en/models-page.png)

- **Finding pictures**: **Image similarity** reads what each picture shows. Find similar, look-alike groups, tags from examples and search by a sentence need it.
- **Tagging**: the **Art tagger** suggests tags, characters and series, and the **Photo tagger** runs on photos only. You answer them in **Review**.
- **Describing pictures**: the **Description model** writes a few sentences about each picture.
- **Search by meaning**: the **Text model** reads those descriptions, so a sentence finds pictures by what they say.
- **Faces**: **Finds faces** and **Recognises faces** recognise a person you tagged by their face, in photos.

Each role has one active model. The one marked **Recommended** is the first choice; the others are under **Other choices**.

## Download the GPU pack and a model

The models run on the graphics card through the GPU pack, which is needed once, before the first model.

1. Press **Download the GPU pack** on the banner, or **Accept and download** on a model's row. The pack is asked for with the first model.
2. In the dialog, press **Read the licence** and read it.
3. Press **Accept and download**.

Downloads go one at a time, with how much is done and how long is left; **Pause** and **Resume** are on the row. Each file is checked before it is used, then the model is tested on reference images. Once it says **Active**, its work starts in the background, and the Queue shows how far it is.

To use another model in a role, press **Make it active** on its row once it is downloaded, then **Switch**. Every picture is read again for it in the background; until then the one before keeps working.

> **Caution: a licence is remembered**
> Accepting stores the licence with what is installed. Some models have a non-commercial licence, and the row says so: read it before you accept.

On a computer without the internet, use **Get the files by hand** on the model's row: **Copy the addresses** gives every file with its size and SHA-256. Put the files in the folder it names, then press **Accept and download**; files already in place are taken as they are.

## What works without an NVIDIA card

Without an NVIDIA graphics card, **Models** says **Model features are off.** Browsing, search, tags by hand and duplicates work as before. Tagging, find similar, look-alike groups, descriptions and faces wait.

If the card is there but the driver or the card is too old, the page says which, and what it needs. After you update the driver, press **Check again**.

## Move the models folder

The models are kept next to the app unless you choose another folder. They can take several gigabytes.

1. On the **Models folder** card, press **Change**.
2. Choose the new folder.
3. Press **Move** on the same drive, or **Copy and move** on another.

Browsing goes on while they move; model work waits until it is done. Every file is checked in its new place before the app uses it.

## Use your own model server

The description and text models run in a model server. By default the app runs it for you: it starts when there is work and stops a minute after, so the card's memory is free again.

If you already run a server with the OpenAI API on this computer, you can use it instead:

1. Under **Describing pictures**, find **Model server** and choose **Your own server**.
2. Type its address, such as `127.0.0.1:8080`, and press **Check**.
3. If your server asks for a key, type it and press **Save key**.

When the server answers, it says **Answers** and lists its models. The app never starts or stops your server. Only an address on this computer is accepted.

While your own server is set, a description or text model you add downloads nothing: your server has its own copy, and the app checks the model there. If you later go back to the app's server, such a model stops with **Stopped: your model server is no longer set**; **Resume** downloads its files.

## Related

- [Descriptions](descriptions.md)
- [Background work and the Queue](queue.md)
- [Privacy](privacy.md)
