# The hook point file.preview: the plan

Status: proposed 2026-12-15, nothing built. Step 9.2 of [the implementation](../extensions-implementation.md). An extension makes the picture of a file whose format the app does not read; the file then has a thumbnail, a preview, tags and look-alikes as a PSD has ([0056](../../adr/0056-stand-in-images-for-more-formats.md)).

In place since 2026-12-15: the registry the formats go into, with its guardrails (`internal/formats`). [hooks.md §11](hooks.md#filepreview) holds the first sketch; this plan differs from it where marked **changed**, and hooks.md and the ADRs take the plan's words in step 1.

## How it works

1. The manifest names the formats: `"previews": {"version": 1, "formats": [".kra"]}`, the hook `file.preview` and the permission `file.path`.
2. When the owner agrees to the extension, the app registers the formats. Files of them are images from then on. What the registry refuses is shown on the extension's page.
3. A background line of the Queue, one per extension, asks the tool for one file at a time: `{"file": GivenFile, "maxSide": 2560}`, the file with its `fullPath`.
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
| Switched off (**changed**) | The formats stay registered and the pictures kept, so nothing on screen changes; new files wait. ADR 0056 says "while it is on"; it becomes "while it is installed"                                                                                                                                                                                        |
| Removed                    | The formats go, the kept pictures too; the files are of kind other again. Their tags stay                                                                                                                                                                                                                                                                  |
| Not given                  | A file outside the extension's folders, outside the library, or held back by the never-send rules: it keeps the system's icon                                                                                                                                                                                                                              |
| Privacy                    | Each call in the call log and in Privacy › Sent, as every hook's                                                                                                                                                                                                                                                                                           |

## Steps

Each step is one branch, merged when its checks pass.

| # | Step                                                | Holds                                                                                                                                                                                                                                                                                                                                                                                                                          |
|---|-----------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 1 | The contract (smidja-extensions)                    | The hook, `previews`, the request and the reply in the profile's schema; the profile's document; an example; a small sample tool that draws a made-up format. Then `ext:sync`, and hooks.md, 0056 and 0072 here. The version: profile 1 while no release of the app is out, else profile 2, as an older app refuses a hook it does not know                                                                                    |
| 2 | Boards (Claude Design)                              | The extension's page: the formats it draws, those refused and why, how many files are done. Its line of the Queue. The viewer's File part: "Made by *name*". Agreed before step 6                                                                                                                                                                                                                                              |
| 3 | The call (`internal/extensions`, `call`, `conform`) | The types, the manifest's checks (a format the app reads or of another kind is a warning), the hook's spec, the picture's check, the conformance check's call                                                                                                                                                                                                                                                                  |
| 4 | Formats that come and go                            | Registered from the agreed manifests at the start, **before the first scan**, or the scan would make the files other. A store method that sets the kind of files by extension (SQLite, memory, shared test, `changes.go`). The describe jobs and the palettes ask `Drawn` each time instead of once at the start. `formats` takes a format's name and version apart from `standin.Adapter`, as an extension's has no `Extract` |
| 5 | The line and the kept pictures                      | The line on the pattern of `background.go` and `backgroundline.go`, held by the pause and the governor. The pictures in a folder of the data folder (`internal/datafiles`), counted in Storage, removed with the file or the extension. The answers in `extension_results`, which already has the hook and the version. `StandIns` reads a kept picture; a file without one yet is neither queued nor counted as failed        |
| 6 | The screens                                         | Step 2's boards built, English and Czech; the user guide's article for authors                                                                                                                                                                                                                                                                                                                                                 |
| 7 | The live check                                      | In Windows Sandbox with the sample tool: added, pictures come, switched off and the pictures stay, a broken file says so, removed and the icons are back                                                                                                                                                                                                                                                                       |

Step 4 is the riskiest: kinds are stored with each file, so a mistake there hides or shows files wrongly. It is merged alone, with no change anyone sees.

The size: 9.2 said 300 to 500 lines. With the line, the kept pictures and the kinds it is more likely 1,000 to 1,400, tests not counted.

## Whether to build it now

Most art programs keep a finished picture inside their files, as Photoshop, Clip Studio Paint and PureRef do. Such a format is an adapter of about 100 to 200 lines in `internal/standin`, with nothing to install. Krita's `.kra` is likely one: a zip with the merged picture in it (to be checked on a file).

The hook earns its size for what an adapter cannot do: a format that needs its own program or a large library to draw, one under a licence the app cannot ship, or one only its author needs.

**Recommended**: read `.kra` in the app if it is wanted, and build this when the first format of the second kind comes up. Step 4 can go ahead on its own if the extensions are to be opened to other authors soon.
