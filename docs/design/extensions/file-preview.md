# The hook point file.preview

Status: built; its live check (`wails3 task livecheck:drawn`) passes in Windows Sandbox. Step 9.2 of [the implementation](../extensions-implementation.md). An extension makes the picture of a file whose format the app does not read; the file then has a thumbnail, a preview, tags and look-alikes as a PSD has ([0056](../../adr/0056-stand-in-images-for-more-formats.md)).

The formats go into the app's one registry, with its guardrails (`internal/formats`). Where this differs from the first sketch it is marked **changed**.

## How it works

1. The manifest names the formats: `"previews": {"version": 1, "formats": [".blend"]}`, the hook `file.preview` and the permission `file.path`.
2. When the owner agrees to the extension, the app registers the formats. Files of them are images from then on. What the registry refuses is shown on the extension's page.
3. A background line of the Queue, one per extension, asks the tool for one file a call, as many calls at once as the manifest's `concurrency`, at most four: `{"file": GivenFile, "maxSide": 2560}`, the file with its `fullPath`.
4. The app checks the picture and **keeps it on disk**, then queues the file's thumbnail. The thumbnail, the viewer and the models read the kept picture; none of them ever calls the tool.

### Why the pictures are fetched ahead (changed)

The sketch made an extension's picture as an adapter's stand-in is made: inside the thumbnail's work, when first needed. The code says no to that:

- `Thumbs.make` holds one of the image engine's turns, under the thumbnail's deadline, while the stand-in is made. A slow tool would hold up every other thumbnail.
- A tool that is off or not running would fail the thumbnail and model jobs of its files, up to their last attempt.
- Stand-ins are dropped a minute after their last use and when the app quits. The viewer and each later model pass would call the tool again.

Kept pictures make it one call a file for each state of the file and version of the previews, and everything goes on working while the tool is off.

## The rules

| Question                   | Answer                                                                                                                                                                                                                                                                                                                                                     |
|----------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| The reply (**changed**)    | JSON, as every other hook's: `{"picture": {"mime", "width", "height", "data"}}`, base64, with the original's `size` when known; or `{"none": "no-preview"}` or `{"none": "unreadable"}`. The sketch sent the image as the body; that needs a second way of reading, checking and logging a reply. The limit of 8 MiB a reply holds a picture of about 6 MB |
| What is accepted           | PNG or JPEG by its first bytes, at most 2,560 px a side, its size read from the picture and not taken from the reply                                                                                                                                                                                                                                       |
| `none`                     | An answer, not a failure: `no_preview` or `decode_failed` on the file, never counted towards the switch-off                                                                                                                                                                                                                                                |
| A failure                  | As `source.find`'s background line: retried after 2, 10 and 60 s, the tool not reachable tried again later, three failures within a minute switch the extension off                                                                                                                                                                                        |
| The previews' version      | Its own number, apart from the extension's. A higher one has the files asked again; a new release with the same one does not                                                                                                                                                                                                                               |
| The file changed           | Its size or time differs from the kept picture's: asked again                                                                                                                                                                                                                                                                                              |
| Switched off (**changed**) | The formats stay registered and the pictures kept, so nothing on screen changes; new files wait.                                                                                                                                                                                        |
| Removed                    | The formats go, the kept pictures too; the files are of kind other again. Their tags stay                                                                                                                                                                                                                                                                  |
| Not given                  | A file outside the extension's folders, outside the library, or held back by the never-send rules: it keeps the system's icon                                                                                                                                                                                                                              |
| Privacy                    | Each call in the call log and in Privacy › Sent, as every hook's                                                                                                                                                                                                                                                                                           |

## Where it is built

- **The contract**: the hook, `previews`, the request and the reply in the explorer profile's schema of smidja-extensions, with an example and a sample tool that draws a made-up format (`samples/explorer/pixel-text`), synced by `ext:sync`. The manifest's checks warn of a format the app reads or one of another kind.
- **Formats that come and go**: `LookAtFormats` (`feature/extensions/previewformats.go`) registers the formats of the agreed manifests granted `file.path`, at the start **before the first scan**, or the scan would make the files other, and at each change of the extensions. The store's `SetKindByExtension` has the files' kinds follow. The describe jobs and the palettes ask `Drawn` each time; the hasher leaves out only `AppDrawn`.
- **The line and the kept pictures**: the line (`previewline.go`) under the manager `source.find`'s lines have (`lines.go`), held by the pause and the governor. The pictures and the answers in `internal/previews`, one file each in `previews\<extension>\`, its name saying the file, its state and the version; they go with the file or the extension. `StandIns` reads a kept picture (`keptpreviews.go`); a file without one yet is neither queued nor counted as failed. When a format leaves, what the extension said of its files goes too: their failed jobs go back and are done with nothing to make.
- **The screens** (board 249): the extension's page with the formats it draws, those refused and why, and how many files are done; its line of the Queue; the viewer's File part, "Made by *name*". The guide's article for authors.
- **The live check**: `wails3 task livecheck:drawn` ([build.md](../../build.md#live-checks-in-a-sandbox)).

## What an adapter in the app does better

Most art programs keep a finished picture inside their files, as Photoshop, Clip Studio Paint, Krita and PureRef do. Such a format is an adapter of about 100 to 200 lines in `internal/standin`, with nothing to install; Krita's `.kra` is one.

The hook is for what an adapter cannot do: a format that needs its own program or a large library to draw, one under a licence the app cannot ship, or one only its author needs.
