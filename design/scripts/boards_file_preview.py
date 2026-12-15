# Board 249, the files an extension makes the pictures of (file.preview, ADR 0056, 0072), with boardkit.py:
#   python -X utf8 design/scripts/boards_file_preview.py design/canvas/project
import sys

from boardkit import (board, btn, c, cap, col, div, el, grid, mute, numbered, panel, questions, row, small, table, window)

OWNER = "2026-12-15: yes go ahead (docs/design/extensions/file-preview.md), Krita's files later"
NAME = "Voxel viewer"


def status(word, tone="ok", detail=""):
    return {"text": el("Status", word, tone=tone, detail=detail)}


def formats(rows):
    return table(["Format", "Files", "Pictures"], rows, f"The formats {NAME} draws", widths=["96px", "96px", "minmax(0, 1fr)"])


ALL = [[".vox", "1,204", status("1,198 made", detail="6 files hold no picture")],
       [".qb", "38", status("31 made", "idle", "7 to go")],
       [".psd", "—", status("Not given", "warn", "the app reads this format itself")],
       [".obj", "—", status("Not given", "warn", "Model viewer draws it already")]]
REVIEW = [[".vox", "1,204", status("It will draw them", "idle")], [".qb", "38", status("It will draw them", "idle")],
          [".psd", "—", status("Not given", "warn", "the app reads this format itself")]]
DONE = [[".vox", "1,204", status("1,198 made", detail="6 files hold no picture")], [".qb", "38", status("All made")]]


def formats_part(rows, lead, extra=""):
    return c("Heading", lead, level="2", title="Files it draws") + formats(rows) + extra


PERMS = [
    {"title": "What it may read", "items": [
        {"id": "file.facts", "label": "The file's facts", "line": "Path from the library folder, name, kind, size, dates, width, height, tags"},
        {"id": "file.path", "label": "Its path on disk", "line": "Where the file is on this computer", "warn": True}]},
]


def page():
    mark = c("ExtensionIcon", st="display: inline-flex", name="images", size=64)
    name = col(c("Heading", level="1", title=NAME, meta="From a folder, 1.2.0") +
               row(c("TrustMark", st="display: inline-flex", level="signed", detail="k8pd 2wqa") + c("Status", "On", st="display: inline-flex", tone="ok", detail="answered 14:09"), gap=10),
               gap=6, st="flex: 1 1 400px")
    end = col(c("Switch", st="display: inline-flex", default_checked=True, label="On") + btn("Remove…", size="sm"), st="align-items: flex-end")
    left = col(c("Heading", level="2", title="About") +
               '<p style="margin: 0; max-width: 640px">Draws voxel models, so they have a picture like any other file.</p>' +
               formats_part(ALL, "Formats the app does not read. Each file is asked about once, in the background, and the picture is kept.") +
               c("Heading", "What it is given and where it may show. A change counts from its next call.", level="2", title="Permissions and scope") +
               c("PermissionList", groups=PERMS, aria_label=f"What {NAME} is given") +
               row('<span style="flex: 1 1 240px">Which files <span style="color: var(--mute)">A file outside is never given or named.</span></span>' +
                   c("SegmentedControl", st="display: inline-flex", options="Every library folder,Chosen folders", default_value="Every library folder", aria_label="Which files")),
               gap=12, st="flex: 3 1 0")
    right = col(c("Heading", level="2", title="Who made it and where it is") +
                c("PropertyList", items=[{"label": "Publisher", "value": "mapmaker"}, {"label": "Folder", "value": "D:\\Tools\\voxel-viewer", "mono": True}, {"label": "Last answered", "value": "Today, 14:09"}]) +
                c("Heading", level="2", title="What it needs") +
                c("PropertyList", items=[{"label": "Runs as", "value": "A Node.js program, on this computer"}, {"label": "Runtime", "value": "Ready"}]), st="flex: 2 1 0")
    main = div(div(mark + name + end, "display: flex; gap: 16px; align-items: flex-start") + div(left + right, "display: flex; gap: 40px"),
               "flex: 1; min-width: 0; box-sizing: border-box; border-radius: 10px; background: var(--panel); padding: 20px 28px; display: flex; flex-direction: column; gap: 20px; overflow: hidden")
    return window("1 An extension's page: Files it draws, between About and the permissions", ["Refs", "Extensions"], "Extensions", main, w=1600, h=880,
                  items=[{"key": "q", "tone": "ok", "label": "Drawing 1,229 of 1,242", "detail": NAME}])


def states():
    def one(title, body):
        return panel(cap(title) + body)
    return grid(
        one("Everything made", formats_part(DONE, "Every file has its answer.")) +
        one("Switched off", formats_part(DONE, "Switched off: the pictures stay, and new files wait until it is on.")) +
        one("Without the path", c("Banner", "It draws .vox and .qb files, and needs their path on disk for that.", tone="warn", title="It cannot open the files.", action="Allow") +
            mute("Its formats are not registered: the files keep the system's icon.")), 3)


def queue():
    cards = [
        dict(state="working", status="Working", count="1,229 of 1,242", value=1229, max=1242, now="Refs\\voxels\\harbour.qb", actions=[{"label": "Pause"}]),
        dict(state="waiting", status="Waiting", reason=f"{NAME} does not answer, tried again 14:20", count="1,229 of 1,242", value=1229, max=1242),
        dict(state="paused", status="Paused by you", count="1,229 of 1,242", value=1229, max=1242),
        dict(state="idle", status="Up to date", count="Last finished 14:22"),
    ]
    return panel(cap("3 Its line of the Queue, in Elsewhere, beside the other extensions' lines") +
                 grid("".join(c("JobCard", name=f"{NAME}: pictures of files", **k) for k in cards), 2) +
                 small("The extension's own name first, as its line for finding sources has it. No estimate of time: how fast a tool draws is the tool's."))


def facts(shown):
    return [{"label": "Name", "value": "harbour.vox"}, {"label": "Kind", "value": "VOX"}, {"label": "Size", "value": "4.1 MB"},
            {"label": "Dimensions", "value": "4,096 × 4,096"}, {"label": "Shown", "value": shown}]


def viewer():
    made = panel(cap("4 The viewer's File part: who made the picture") +
                 c("Disclosure", c("PropertyList", items=facts(f"A picture made by {NAME}, 2,048 × 2,048")), title="File", default_open=True) +
                 small("The row Shown of board 81 with the extension's name. Dimensions only when the tool gave the original's. Folded, the summary ends with preview."))

    def stage(title, head, words, action="Open with the default program"):
        return panel(cap(title) + c("EmptyState", words, plain=True, icon="file", title=head, action=action))
    return made + grid(
        stage("5 Not drawn yet", "No picture yet", f"{NAME} draws these files in the background and has not reached this one.") +
        stage("6 Not drawn yet, switched off", "No picture yet", f"{NAME} draws these files, and it is switched off.", "Open its page") +
        stage("7 The tool found none", "No picture in this file", f"{NAME} opened the file and found nothing to show.") +
        stage("8 The tool cannot read it", "This file cannot be read", f"{NAME} could not read it. It may be damaged."), 2) + panel(
        cap("In the grid") +
        grid("".join([
            c("GridTile", ratio="3 / 2", tone="cool", badge="VOX", name="harbour.vox", title=f"harbour.vox, picture made by {NAME}"),
            c("GridTile", ratio="3 / 2", kind="VOX", name="new.vox", title="new.vox, no picture yet"),
            c("GridTile", ratio="3 / 2", kind="VOX", name="empty.vox", title="empty.vox, no picture in this file")]), 3) +
        small("As board 81: the format on the badge, nothing else on the tile. Without a picture, the plain tile of its type; its tooltip says why."))


def dialogs():
    return grid(
        panel(cap("2 Before adding it: the review says which files it would draw, over what it asks for") +
              formats_part(REVIEW, "Formats the app does not read. Their files become pictures, with tags and look-alikes.") +
              c("Heading", level="2", title="What it asks for") + c("PermissionList", groups=PERMS, aria_label="What it asks for")) +
        panel(cap("9 Removing it") + c("Dialog", "Its folder stays where it is; the app forgets it. Its 1,229 pictures are deleted, and .vox and .qb files show their icon again. Their tags stay.",
                                       title=f"Remove {NAME}?", confirm="Remove", cancel="Cancel")), 2)


def rules():
    return numbered("Rules", [
        "Files it draws shows only for an extension whose manifest names formats. One row a format, in the manifest's order, the ones not given last.",
        "Files counts the library's files of the format that it may be given: its folders, not those held back. Pictures counts its answers; a file it has no picture of is an answer.",
        "Not given always says why: the app reads the format itself, it is a video's, a document's or a text's, or another extension, by name, draws it already.",
        "Nothing on screen waits for the tool. Until a picture is there the file looks as it did before the extension was added.",
        "Switched off, nothing changes on screen. Removed, the pictures go and the tags stay.",
        "Every call is in Activity and in Privacy, Sent, as any hook's."])


QS = [
    ("Where do the formats stand on the page?", "at the left, after About: they are what the extension does. Not a section of their own under the columns, which are for its settings and its calls."),
    ("A mark on the tile that an extension made the picture?", "no. The format's badge, as for a PSD; who made it is in the tooltip and the File part. The grid is for looking at pictures."),
    ("A way to have every picture made again?", "not now. A new version of the previews does it by itself, and so does a changed file. A button can come with the first need."),
    ("What does a file say while its picture is not there yet?", "“No picture yet”, with the extension's name and, when it is off, a way to its page. Never an error, and it is not counted as failed in the Queue."),
]


def body():
    left = col(page() + states() + dialogs(), st="flex: 0 0 1600px", gap=16)
    right = col(queue() + viewer() + rules() + questions(QS), st="flex: 1 1 600px", gap=8)
    return div(left + right, "display: flex; gap: 16px; align-items: flex-start")


def write(out):
    board(out, "UiExtensionFormats", "Files an extension draws: its page, the Queue, the viewer", 1860, OWNER,
          "2026-12-15: the screens of file.preview, agreed with every recommendation and built 2026-12-15", body, tone="ok", state="Built")


if __name__ == "__main__":
    write(sys.argv[1])
