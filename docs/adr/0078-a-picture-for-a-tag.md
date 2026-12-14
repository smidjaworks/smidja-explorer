# 0078: A picture for a tag

Status: Accepted (the owner, on boards 230 and 231, 2026-12-12). Built.

## Context

A person's tag shows one of the faces it is recognised by (ADR [0065](0065-recognising-a-person-by-face.md), board 146). Every other tag shows its kind's icon. The owner asked to keep the face and to be able to give any tag a picture of their own, taken from the library or from a file on disk.

## Decision

- **What a tag shows**, in this order: the owner's picture, the face it is recognised by, its kind's icon. One place decides it (`frontend/src/tagpicture.ts`) and one component draws it (`views/TagPicture.tsx` over the design system's `FaceCutout`): square at 72 px in the tag manager's panel and About this tag, round at 20 px in the sidebar, the tag manager's rows and the tag field's list. Chips, Review and the exports have none.
- **The picture is a square of one file**, the app's own small copy of it: 256 by 256 px, WebP. The worker cuts it from the whole file, not from its thumbnail (`thumbnail` with `cut`, [protocol](../design/protocol.md)), in the owner's turn (ADR [0042](0042-viewer-transforms.md)). The square is at least 64 px of the picture a side; a smaller picture's short side is used whole.
- **The copy is kept in `library.db`**, in the table `tag_pictures`, one row a tag. It is the owner's choice, not something the app can make again: it must be in every copy of the library and in a restore, and must survive the loss of `thumbs.db` and of the file it is from. A copy is some 10 to 20 kB, at most 512 kB, so hundreds of tags with a picture are a few megabytes.
- **The copy is base64 text**, in the table's last column: the undo log keeps a row as JSON, which holds no bytes, so one mechanism gives the step back whole. Being last, it is not read by a query that does not ask for it.
- **Where it is from is kept beside it**: the library's file, or the path of a file on disk, with the box cut and the turn. They serve "Change the square…", "Open the file it is from" and the rule that hides a picture cut from a file that is hidden as NSFW ([0079](0079-files-and-folders-marked-nsfw.md)). The file has no foreign key on purpose: a file that leaves the library takes nothing from the picture, and the API says it is gone.
- **A file on disk is only read**: never moved, never added to the library. Go asks for it through `contracts.Desktop`, holds the one file chosen, and gives the UI a number for it, its name and its size; its path never reaches the UI. A file chosen that is the library's own is used as the library's. To change the square later the file is read again, and asked for again when it is not there.
- **Every change is one step of undo**: `tag.picture` (given or replaced) and `tag.pictureOff` (taken away). Choosing a picture neither tags the file nor changes it.
- **Merging two tags** keeps the kept tag's picture; without one it takes the other's. **Deleting a tag** takes its picture with it. Undo gives both back.
- **The picture is served by its version** (`/tagpicture/<tag>?v=<version>`): a new picture is a new address, so the webview may keep the answer for good. The lists refresh by the event `tags.changed`, as for any change of a tag.
- **The export carries a picture** on its tag's line ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4): the copy, the box, the turn and where it was cut (a file of the library by its root, path and MD5; a file on disk by its path). An import gives it to a tag here that has none: cut from the file matched here, or, that file not matched, from where it would be below the folder chosen for its root. The metadata files, the MCP tools and `smidja` do not carry it. The copies of the library and their restore carry it.

## Consequences

- Tags fetched for the lists say only the picture's version, file and box; the copy is read by its route alone.
- A library restored on another computer shows its tags' pictures before any of its files is there.
