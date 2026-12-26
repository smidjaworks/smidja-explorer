# User guide: outline

The user guide's chapters and articles, in the order of the guide's contents (board 139), from the first start to the app itself. Each article lists the tasks it teaches (three to six, one `h2` each) and the screens and boards it shows. The guide is written in `docs/guide/en/` and `docs/guide/cs/`, one Markdown file per article with the same name in both; how it is written is [style.md](style.md). The design of the guide in the app and on the web is boards 138 to 145 and 164 to 166 on the canvas page Guide and site; `cmd/site` builds the guide on the web from these files, only the articles written in both languages.

The sample article, setting the tone: [en/finding-sequences.md](en/finding-sequences.md).

Each article has a stable id (`guide.<file name>`), which the app's F1 and Learn more buttons link to (board 138, D3 to D5).

## 1. Getting started

| Article                                                        | Tasks                                                                                                                                                                                             | Shows                                      |
|----------------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------------|
| Installing the app (`installing`, written)                     | See what will work on your computer (the check script); download and check the installer; get past SmartScreen while the installer is unsigned; choose the program folder and the components; install over an older version; run the portable zip instead | Board 121; the site's Download (board 145) |
| The first start (`first-start`, written)                       | Choose where the data folder goes; add the first library folder; what happens in the background first (thumbnails); what the start-up window and the library check say                            | Boards 14, 16, 44, 177                     |
| Finding your way around (`window`, written)                    | The tab strip and the toolbar; the sidebar's sections; the status bar and the Queue pill; closing the window and the tray's menu; Help, F1 and `?`                                                | Boards 1, 33, 110, 138, 180                |
| Library folders and other folders (`library-folders`, written) | What a library folder gets that other folders do not; add one; leave folders out (exclusions); remove one, and what is kept; the data and models folders are kept apart from them (board 160)     | Boards 1, 2, 19, 160; ADR 0020, 0025       |

## 2. Browsing

| Article                                                   | Tasks                                                                                                                                                                                                                                                                                                                              | Shows                                           |
|-----------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------------------------------------------------|
| Folders, tabs and the sidebar (`browsing`, written)       | Open folders in tabs and close them, one, the others or those on a side; pin a tab so that it stays; go back, forward and up; move through the folder tree with the keys; pin a folder or a file, with an icon; put the sidebar's sections and rows in your order; compare pictures side by side                                   | Boards 34, 65, 67, 103, 123, 148, 220           |
| Views, sorting and tile size (`views`, written)           | Grid, cards, list and details; sort by up to three keys and keep a folder's own order; group by date; one tile size for every grid; filter by medium and kind                                                                                                                                                                      | Boards 22, 26, 30, 58, 66, 115                  |
| Pins, favourites and collections (`collections`, written) | Add to favourites; make a collection and add to it; order and tidy a collection; save a search as a view                                                                                                                                                                                                                                                        | Boards 40, 41                                   |
| Copying, moving and renaming (`file-operations`, written) | Copy and move, with the keys, by dragging or from the bar, and what a clash asks; rename a file or a folder; files that belong together; copy files up from subfolders; bring files in from Explorer                                                                                                                               | Boards 15, 23, 55, 104, 169, 257                |
| The viewer (`viewer`, written)                            | Open a picture and step through the folder; zoom, turn, flip, full screen, look-only; watch a video, with its subtitles; read the panel's parts and choose which show; the palette and the metadata; where a photo was taken, from its file; the previews inside Photoshop, Clip Studio Paint, Krita, PureRef and camera raw files | Boards 3, 31, 35, 57, 79, 81, 88, 102, 149, 256 |
| Selecting several (`selecting`, written)                  | Click, Ctrl, Shift runs and Ctrl+A; the bar at the bottom and its buttons; tick a run in Review                                                                                                                                                                                                                                    | Boards 109, 112, 113, 169; ADR 0060             |
| Hiding NSFW files (`nsfw`, written)                       | Mark files and folders as NSFW; hide or show them with one switch; see that something is hidden; what assistants and exports get                                                                                                                                                                                                   | Boards 232, 233, 234; ADR 0079                  |

## 3. Tags and review

| Article                                                       | Tasks                                                                                                                                                                                                    | Shows                                                                  |
|---------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------|
| Adding tags yourself (`tags-by-hand`, written)                | Tag one picture or a selection; give a tag's kind with a prefix (`artist:`); take a tag off; find tags in this view in the sidebar                                                                       | Boards 24, 53, 89; ADR 0034                                            |
| Answering suggested tags in Review (`review`, written)        | Turn on suggestions (the tagger and the GPU pack); accept and reject with the keys; see where a suggestion came from; answer conflicts and new names                                                     | Boards 4, 39, 60, 92; ADR 0045                                         |
| Keeping your tags in order (`tag-manager`, written)           | Rename and merge tags; other names (aliases); a tag's description and what it applies to; a tag put on by itself from a percentage; a picture for a tag; alike names, ignored names                      | Boards 38, 49, 74, 111, 230, 231, 262, 263; ADR 0049, 0053, 0078, 0085 |
| Choosing which tags show where (`tag-display`, written)       | Choose kinds for the sidebar, the tiles and the viewer; suggested tags shown or not                                                                                                                      | Board 59; ADR 0054                                                     |
| Recognising a person by face (`recognising-by-face`, written) | Get the face models; switch it on for a person tag; answer the suggestions found by face; say who a face is in the viewer; find pictures with a face; mark a box not a face; draw a face that was missed | Boards 146, 147, 151, 156, 159, 213; ADR 0065                          |
| Naming the people in your photos (`faces-view`, written)      | Open the People tab; answer the faces suggested for a person; name a group; take out a face that is someone else; hide a group of strangers; mark what isn't a face                                      | Boards 163, 212 to 214; ADR 0070                                       |

## 4. Searching

| Article                                            | Tasks                                                                                                                                                              | Shows                                 |
|----------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------|
| Searching by words and tags (`search`, written)    | Search this folder, with subfolders, or the whole library; `tag:`, `site:`, `batch:`, `kind:`, `arm*`, phrases and minus; read where a file matched                | Board 37; ADR 0045                    |
| Searching by meaning (`search-meaning`, written)   | Type a sentence; by the picture and by the description; what the text model adds                                                                                   | Boards 73, 86, 96; ADR 0059           |
| Searching by colour (`search-colour`, written)     | Pick colours from the swatches; type a hex code or `color:`; pictures with a palette like this one                                                                 | Boards 78, 79, 80; ADR 0057           |
| Searching by size (`search-size`, written)         | Pictures at least so big; portrait, landscape, square                                                                                                              | Board 114                             |
| Finding similar pictures (`find-similar`, written) | From any picture or tile; alike by content or by layout; from a picture dropped or pasted from outside; tag the pictures picked in the results; what is never sent | Boards 25, 71, 72, 112, 221; ADR 0055 |

## 5. Sorting out

| Article                                          | Tasks                                                                                                                           | Shows                            |
|--------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------|----------------------------------|
| Clearing out duplicates (`duplicates`, written)  | Find exact and near copies; keep the suggested copy, or pick; keep all; what goes to the recycle bin                            | Boards 12, 50, 51, 107; ADR 0043 |
| Look-alike groups (`look-alikes`, written)       | Open a group and see why they look alike; Tighter and Looser; take pictures out; tag a group                                    | Boards 11, 64; ADR 0047 §7       |
| Finding sequences (`finding-sequences`, written) | Where suggestions are; answer one; the film; step through in the viewer; make one yourself, add to one, look harder in a folder | Boards 117, 124 to 128; ADR 0061 |
| Missing files (`missing-files`, written)         | Why a file is missing; a file that came back or moved; remove the records                                                       | Boards 18, 36; ADR 0024          |

## 6. Models and descriptions

| Article                                                                 | Tasks                                                                                                                                                                                                      | Shows                                             |
|-------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------------|
| Models and the GPU pack (`models`, written)                             | What each purpose does; download the GPU pack and a model after its licence; what works without an NVIDIA card; move the models folder; use your own model server                                          | Boards 45, 46, 84, 99; ADR 0047, 0059             |
| How the app works out its suggestions (`how-suggestions-work`, written) | What happens to a new picture; where a suggested tag comes from; what your answers teach; how a person is recognised; how duplicates, look-alikes and similar pictures differ; what stays on your computer | Board 264; ADR 0012, 0043, 0044, 0045, 0065, 0077 |
| Descriptions (`descriptions`, written)                                  | Turn descriptions on; describe pictures, a folder, a tag or the whole library; read, edit and search them; the groups of descriptions alike; tags suggested from them                                      | Boards 83, 85, 96, 97, 239, 241; ADR 0080         |
| Background work and the Queue (`queue`, written)                        | Read the Queue's lines; pause and resume; why work is held (a full-screen program, battery, hours); files that could not be processed and trying again                                                     | Boards 61, 94, 95, 108, 184; ADR 0021, 0048       |

## 7. Bringing in and taking out

| Article                                                        | Tasks                                                                                                                        | Shows                             |
|----------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------|-----------------------------------|
| Importing a folder with tags (`import-folder`, written)        | Import a folder into the library with tags from its subfolders' names; what is copied and what is skipped; tag the files already in the library folder; the result, again | Boards 63, 90, 116, 219; ADR 0052 |
| Sources, sites and batches (`sources`, written)                | Where a file came from; sites and posts; batches and their labels                                                            | Boards 36, 52; ADR 0043           |
| Export and import (`export`, written)                          | Export tags and answers; import them on another computer; the lines that did not match                                       | Board 43; ADR 0046 §4, §5         |
| Metadata files beside the pictures (`metadata-files`, written) | Write sidecars and sequence files; what other programs read                                                                  | Board 118; ADR 0061 §5            |

## 8. Keeping things safe

| Article                                            | Tasks                                                                                           | Shows                       |
|----------------------------------------------------|-------------------------------------------------------------------------------------------------|-----------------------------|
| Undo and redo (`undo`, written)                    | Undo from the toast or Ctrl+Z; redo; what is one step; what cannot be undone                    | Boards 42, 184; ADR 0046 §3 |
| The file log (`file-log`, written)                 | Read every change to your files; find one by day or file; how long it is kept                   | Boards 56, 62; ADR 0050     |
| Deleting and the recycle bin (`deleting`, written) | Allow deleting in Settings; delete to the recycle bin; restore from it; what the app never does | Board 129; ADR 0033         |
| Copies of the library (`library-copies`, written)  | Scheduled copies; keep them on another drive; restore one at the next start; `smidja restore` when the app does not start   | Board 122; ADR 0058         |

## 9. Settings

| Article                                     | Tasks                                                                                                                                                                                                                                                                                                                                         | Shows                                |
|---------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|--------------------------------------|
| A tour of Settings (`settings`, written)    | One section each: Folders, Files, Tags, Browsing, Sidebar, Viewer, Models, Background work, Backup and transfer, Thumbnails, Storage, Window and tray, Appearance, Language, Privacy, Assistants, Extensions, Keyboard, Updates, About and diagnostics; the search over the sections (Ctrl F) (one `h2` each; F1 in a section opens the section's own article, else this one, at its top) | Boards 7, 70, 98, 162, 176, 184, 227 |
| Choosing the language (`language`, written) | Same as Windows, English or Čeština; what is translated and what never is                                                                                                                                                                                                                                                                     | Board 119; ADR 0030                  |
| Keyboard shortcuts (`keyboard`, written)    | The keyboard help (`?`) and finding a key; the keys by screen                                                                                                                                                                                                                                                                                 | Board 13                             |

## 10. For power users

| Article                                                       | Tasks                                                                                                                                                                    | Shows                                   |
|---------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------|
| Using smidja, the command line (`command-line`, written)      | Put `smidja` on the PATH; `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `answer`, `describe`, `collections`, `collection add`, `status`; `--json`; `extensions`; `restore` | ADR 0028, 0062; `internal/capabilities` |
| Letting an assistant use your library (`assistants`, written) | Connect Claude Desktop or Claude Code; choose the access and each tool; never send; the sent list and the call log                                                       | Boards 105, 106; ADR 0028               |

## 11. The app itself

| Article                                | Tasks                                                                            | Shows                                                           |
|----------------------------------------|----------------------------------------------------------------------------------|-----------------------------------------------------------------|
| Updating the app (`updates`, written)  | Check for an update; read what is new; install it; what if an update fails       | Board 120; ADR 0058                                             |
| Uninstalling (`uninstalling`, written) | Uninstall; keep or remove the data folder and the models                         | Board 121                                                       |
| Privacy (`privacy`, written)           | What stays on your computer; every time the app uses the network; assistants     | Boards 106, 206; ADR 0016, 0032; the site's Privacy (board 145) |
| What is new (`whats-new`, written)     | One section per version, newest first; the same text as the site's release notes | Board 120                                                       |

## 12. Extensions

The owner's two articles first, then four for authors; the last two hold the Extensions pages' drawing (blocks beside their JSON, the sample played back, the ideas), built by `cmd/site` from `design/extensions-page` (board 204's link from the home page leads here).

| Article                                                    | Tasks                                                                                                                                                                                                                                               | Shows                                                      |
|------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------|
| Adding an extension (`extensions`, written)                | What an extension is and can do; find one in Discover; add your own from a file, a folder or an address; the permissions you grant; the command you agree to and its runtime                                                                        | Boards 189, 190, 191, 201, 205 to 207, 225; ADR 0072, 0076 |
| Using extensions (`extensions-in-use`, written)            | Run a command, the dead-link checker as the example; switch one or all off, remove one; keep them up to date; when one fails; what was sent; `smidja extensions`                                                                                    | Boards 189, 191, 193, 195, 210, 226                        |
| Writing an extension (`writing-extensions`, written)       | How it works: the app calls, blocks and canvas; the folder; the manifest; hook points and the envelope; replies; views and blocks; pictures of a format the app doesn't read; the icon and the words; `smidja extension check`; sharing, updating   | Boards 190, 194, 261; smidja-extensions                    |
| When your extension runs (`running-extensions`, written)   | Errors and retries; events; the limits and times; what is given and what may be written; where the tool runs; finding what went wrong                                                                                                               | Boards 191, 194                                            |
| Blocks, each beside its JSON (`extension-blocks`, written) | How a view is drawn; every block beside its JSON; actions and replies; a page of your own in a canvas; the source lookup played back                                                                                                                                                | Boards 196 to 199; `design/extensions-page`                |
| Ideas for extensions (`extension-ideas`, written)          | The twenty-five ideas, each with its panel and manifest; what cannot be an extension                                                                                                                                                                | `design/extensions-page/use-cases.js`                      |

## Also

- No article of its own says how to use the guide: Help, F1 and Learn more are in Finding your way around (`window`), which F1 in the Guide tab opens.
- Not in the guide: the design boards, the ADRs and anything for developers; `docs/` is for those.
