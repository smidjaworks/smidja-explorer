# Boards 253 to 255, videos (ADR 0082): their tiles, the preview on hover and Video under Medium; a video in the viewer
# until it plays there; ffmpeg in the settings. With boardkit.py:
#   python -X utf8 design/scripts/boards_videos.py design/canvas/project
import sys

from boardkit import (J, CREDIT, PICS, board, btn, c, cap, col, div, el, grid, numbered, panel, questions, row, small, src, window)

OWNER = "2026-12-16: thumbnails of videos and a preview on hover, design first; video is its own kind of medium; four moments; ffmpeg straight from BtbN, as an option"


def vid(k, name, length, **p):
    return c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", src=src(k), name=name, title=p.pop("title", f"{name}, {length}"), badge=length, **p)


def pic(k, **p):
    name = PICS[k][3].split("/")[1]
    return c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", src=src(k), name=name, title=name, **p)


def plain(kind, name, why):
    return c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", kind=kind, name=name, title=f"{name}, {why}")


# ---- 253 ----

def tiles():
    return panel(cap("1 In the grid: a frame of the video, its length bottom left") + grid(
        vid("arabian", "horse_walk_cycle.mp4", "0:08") + pic("saddled") + vid("twilight", "clouds_timelapse.mov", "1:24") +
        pic("helmet") + vid("hands", "drawing_hands_lesson.mkv", "1:02:45") + vid("pond", "IMG_2041.mov", "0:31"), 6, 12) +
        small("The length takes the place GIF and WEBP have on an animated picture's tile (board 150). Minutes and seconds; hours only when there are any."))


def moments():
    stills = [("twilight", "0:08"), ("kashmir", "0:30"), ("windmill", "0:52"), ("prater", "1:14")]
    strip = grid("".join(col(c("GridTile", st="display: block", ratio="4 / 3", src=src(k), title=f"The moment at {at}") + small(f"from {at}, 1 second"), gap=4) for k, at in stills), 4, 8)
    tile = vid("twilight", "clouds_timelapse.mov", "1:24", state="hover")
    return panel(cap("2 On hover: a short silent preview, four moments from across the video, one second each, over and over") +
                 div(div(tile, "flex: 0 0 240px") + div(strip + small("What the tile plays, one after the other. A video of up to 6 seconds plays from its start instead, without cuts."), "flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px"),
                     "display: flex; gap: 24px; align-items: flex-start") +
                 small("The first time, the still stays until the preview is made; it is kept for the next time. A pointer that leaves stops it."))


def without():
    return panel(cap("3 A video with no picture: the plain tile, the reason in its tooltip") + grid(
        col(plain("MP4", "lesson_04.mp4", "no picture: video support is not set up, see Settings, Thumbnails") + small("No ffmpeg on this computer: “lesson_04.mp4, no picture: video support is not set up, see Settings, Thumbnails”"), gap=6) +
        col(plain("MP4", "new_upload.mp4", "no picture yet") + small("Not reached yet: “new_upload.mp4, no picture yet”"), gap=6) +
        col(plain("MP4", "half_download.mp4", "cannot be read") + small("Damaged: “half_download.mp4, cannot be read”"), gap=6) +
        col(plain("MP4", "interview_sound.mp4", "sound only") + small("No picture in it: “interview_sound.mp4, sound only”"), gap=6), 4, 12))


def side_rows(current):
    rows = [("camera", "Photo", "412"), ("brush", "Art", "1,860"), ("sparkle", "AI-generated", "94"), ("image", "Screenshot", "37"), ("film", "Video", "126")]
    return c("Heading", st="display: block", level="3", title="Medium", open=True) + "".join(
        c("SidebarRow", st="display: block", icon=i, label=n, count=k, pressed=True if n == current else None) for i, n, k in rows)


def medium():
    side = div(side_rows("Video"), "flex: 0 0 240px; display: flex; flex-direction: column; gap: 1px")
    found = col(row(c("Field", c("Chip", "Video", st="display: inline-flex", variant="filter", removable=True), st="flex: 1", search=True, aria_label="Search", placeholder="Search names, tags and text")) +
                grid(vid("arabian", "horse_walk_cycle.mp4", "0:08") + vid("twilight", "clouds_timelapse.mov", "1:24") + vid("hands", "drawing_hands_lesson.mkv", "1:02:45") + vid("pond", "IMG_2041.mov", "0:31"), 4, 12),
                gap=12, st="flex: 1")
    return panel(cap("4 Video under Medium in the sidebar, beside Photo, Art, AI-generated and Screenshot") + div(side + found, "display: flex; gap: 24px; align-items: flex-start") +
                 small("The file itself says it is a video, so it is never a suggestion and never waits in Review. A click filters, as on the others."))


def setting_switch():
    return panel(cap("5 Settings, Thumbnails: its own switch, under Play animations in the grid") +
                 c("SettingRow", title="Play animations in the grid", hint="An animated GIF or WebP plays on its tile under the pointer and at the cursor.", control=el("Switch", default_checked=True, aria_label="Play animations in the grid")) +
                 c("SettingRow", title="Play videos in the grid", hint="A video shows a short silent preview on its tile, made the first time you point at it.", control=el("Switch", default_checked=True, aria_label="Play videos in the grid")))


RULES_GRID = [
    "The picture is one frame, from about a tenth of the way in, so it is not a black first one. A video filmed upright is upright.",
    "The preview follows board 150: after 300 ms, one tile at a time, the cursor's tile when the pointer is on none, and never with reduced motion.",
    "The length shows whether or not the tile may play. A video with no length known has no badge.",
    "Video is a medium of its own, decided by the kind of file. It cannot be given to a picture: pictures dropped on the row are refused with “Video is for video files”. A video takes no other medium.",
    "Models leave videos alone for now: no suggested tags, descriptions, Find similar, colours or look-alikes. Tags by hand, notes, collections and search by name work as on any file.",
    "No new component: GridTile, SidebarRow and SettingRow as they are, and the film icon.",
]
QS_GRID = [
    ("A play mark on the tile as well as the length?", "no. Only videos have a length, so it says both."),
    ("A Video badge at the top right, as Photo and Art have?", "no. The length already says it is a video, and the badge would be on every one."),
    ("Where does Video stand in the Medium section?", "last, as it is not guessed as the others are. The order is yours in Settings, Sidebar."),
    ("Is the toolbar's Filter, Video, still needed?", "yes, it stays: it works in folders outside the library too, where Medium is not shown."),
]


def grid_body():
    left = col(tiles() + moments() + without() + medium(), st="flex: 0 0 1640px", gap=12)
    right = col(setting_switch() + numbered("Rules", RULES_GRID) + questions(QS_GRID) + small(CREDIT + " They stand in for frames of videos."), st="flex: 1", gap=12)
    return div(left + right, "display: flex; gap: 12px; align-items: flex-start")


# ---- 254 ----

FACTS = [{"label": "Name", "value": "clouds_timelapse.mov"}, {"label": "Kind", "value": "MOV video"}, {"label": "Length", "value": "1:24"},
         {"label": "Dimensions", "value": "1,920 × 1,080"}, {"label": "Size", "value": "212 MB"}, {"label": "Changed", "value": "12 Dec 2026, 18:20"}]


def stage(inner):
    return div(inner, "flex: 1; min-height: 0; min-width: 0; box-sizing: border-box; border-radius: 10px; background: var(--panel); padding: 20px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 16px")


def viewer():
    still = f'<img src="{src("twilight")}" alt="clouds_timelapse.mov, a frame" style="display: block; width: 900px; height: 506px; object-fit: cover">'
    strip = div("".join(div(vid(k, n, t, state=s), "flex: 0 0 96px") for k, n, t, s in [
        ("arabian", "", "0:08", "default"), ("twilight", "", "1:24", "selected"), ("hands", "", "1:02:45", "default"), ("pond", "", "0:31", "default")]),
        "box-sizing: border-box; border-radius: 10px; background: var(--panel); padding: 8px; display: flex; gap: 8px; justify-content: center")
    left = div(stage(still + btn("Open with the default program", variant="primary", icon="external")) + strip, "flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px")
    right = panel(c("Disclosure", c("PropertyList", items=FACTS), st="display: block", title="File", default_open=True) +
                  c("Disclosure", row(c("Chip", "timelapse", st="display: inline-flex", removable=True) + c("Chip", "clouds", st="display: inline-flex", removable=True)), st="display: block", title="Tags", default_open=True), st="flex: 0 0 340px")
    return window("1 The viewer on a video, until the app plays videos itself", ["Refs"], "Refs", div(left + right, "flex: 1; min-height: 0; display: flex; gap: 8px"), w=1440, h=900)


def empty(title, head, words, action="Open with the default program"):
    return panel(cap(title) + c("EmptyState", words, plain=True, icon="film", title=head, action=action))


def viewer_body():
    states = grid(
        empty("2 Video support is not set up", "No picture of this video", "The app needs ffmpeg to show one. You can download it in Settings, Thumbnails.", "Open the settings") +
        empty("3 Not reached yet", "No picture yet", "It is made in the background and shows here when it is ready.") +
        empty("4 Damaged", "This video cannot be read", "The file may be damaged or not fully downloaded.") +
        empty("5 Sound only", "No picture in this file", "It holds sound alone."), 2, 12)
    rules = numbered("Rules", [
        "The frame is the large thumbnail, drawn no larger than the stage. Its length is a fact in File, not a badge on the picture.",
        "Open with the default program starts your usual player. A double click on a video in the grid still goes straight there.",
        "Left and Right reach videos as before; what the viewer does to a picture (turn, zoom, faces, colours) is not offered on a video.",
        "File gains the row Length. The parts Colours, Description, People and Suggestions are left out, as the models leave videos alone.",
        "When the app plays videos, the player takes this place, with a board of its own; a video it cannot play keeps this screen."])
    qs = questions([("The button under the picture or on it?", "under it, so the frame is seen whole and nothing looks like a play button that does not play here."),
                    ("Should the picture show the preview moving here too?", "no. A still and a clear button; the player comes next.")])
    return div(div(viewer(), "flex: none") + col(states + rules + qs + small(CREDIT), st="flex: 1", gap=12), "display: flex; gap: 12px; align-items: flex-start")


# ---- 255 ----

HINT = "Pictures and previews of videos need ffmpeg, a free program that reads nearly every video format."


def support(label, status, control, extra=""):
    tone, word, *detail = status
    state = c("Status", word, st="display: flex", tone=tone, detail=detail[0] if detail else None)
    return panel(cap(label) + c("SettingRow", state + extra, title="Video support", hint=HINT, control=control))


def small_btn(label, **p):
    return el("Button", label, size="sm", **p)


def pair(*labels):
    """Two buttons at the row's end."""
    return J("React.createElement('span', {style: {display: 'flex', gap: 8}}, " + ", ".join(small_btn(l, key=l) for l in labels) + ")")


def newer(tone, word, detail):
    """The second status, of the newer ffmpeg, under the one in use."""
    return c("Status", word, st="display: flex", tone=tone, detail=detail)


def settings_body():
    rows = col(
        support("1 No ffmpeg on this computer", ("idle", "Not set up", "videos keep a plain tile"), small_btn("Download…")) +
        support("2 ffmpeg is already installed: used by itself, nothing to do", ("ok", "Using the ffmpeg on this computer", "8.0.1"), small_btn("Download ours instead…", variant="plain")) +
        support("3 Downloading", ("idle", "Downloading", "from github.com"), small_btn("Cancel"), c("Progress", st="display: block; width: 320px", label="31 MB of 78 MB", value=31, max=78)) +
        support("4 Downloaded", ("ok", "Using the downloaded ffmpeg", "8.1.3, 161 MB on disk"), small_btn("Remove…")) +
        support("5 The download did not check out", ("danger", "The download was damaged and has been thrown away"), small_btn("Try again")) +
        support("8 The download stopped: no connection, a full drive, or the models folder away", ("warn", "The download stopped", "there is no connection"), small_btn("Try again")) +
        support("9 A newer ffmpeg came with an update of the app: the one in use goes on", ("ok", "Using the downloaded ffmpeg", "8.1.3, 161 MB on disk"), pair("Update…", "Remove…"), newer("idle", "A newer ffmpeg can be downloaded", "9.0-20270131, about 80 MB")) +
        support("10 The update on its way: Cancel gives up the new one alone", ("ok", "Using the downloaded ffmpeg", "8.1.3, 161 MB on disk"), small_btn("Cancel"), newer("idle", "Downloading", "from github.com") + c("Progress", st="display: block; width: 320px", label="20 MB of 80 MB", value=20, max=80)) +
        support("11 The update stopped", ("ok", "Using the downloaded ffmpeg", "8.1.3, 161 MB on disk"), pair("Try again", "Cancel"), newer("warn", "The download stopped", "there is no connection")), gap=12, st="flex: 0 0 900px")
    dialogs = panel(cap("6 Before the download") + c("Dialog",
                    "The app downloads ffmpeg, about 78 MB, and checks it before use. It takes about 161 MB on disk. It comes from github.com/FFmpeg-Builds/FFmpeg-Builds, under the LGPL licence. Nothing about your files is sent.",
                    title="Download video support?", confirm="Download", cancel="Cancel")) + panel(cap("7 Before removing it") + c("Dialog",
                    "The pictures already made stay. New videos get a plain tile, unless ffmpeg is installed on this computer. Its files (161 MB) go to the recycle bin.",
                    title="Remove video support?", confirm="Remove", cancel="Cancel")) + panel(cap("12 Before the update") + c("Dialog",
                    "The app downloads ffmpeg 9.0-20270131, about 80 MB, and checks it before use. The one you have is used until then. It comes from github.com/FFmpeg-Builds/FFmpeg-Builds, under the LGPL licence. Nothing about your files is sent. Then the old one's files (161 MB) go to the recycle bin.",
                    title="Update video support?", confirm="Update", cancel="Cancel"))
    rules = numbered("Rules", [
        "The row stands in Settings, Thumbnails, above Play animations in the grid and Play videos in the grid.",
        "The downloaded one is used first, then the one installed on the computer. With neither, nothing asks or pops up: the row and a tile's tooltip are the only places that say so.",
        "Once there is an ffmpeg, the videos without a picture are tried again by themselves, as part of the Thumbnails line of the Queue.",
        "The download can be cancelled, which keeps nothing of it, and is listed in Privacy, Requests to the internet, as every request is. One that stopped by itself keeps what came, and Try again goes on from there.",
        "With neither, Play videos in the grid is disabled, and its hint says it needs video support.",
        "With Allow deleting files off, the question before removing says that the files stay, names their folder, and its button is Remove from the list, as for a model.",
        "A newer ffmpeg is offered only for the downloaded one, when an update of the app names a newer version; nothing asks or pops up. The old one serves until the new one is checked and ready, then goes as Remove does it. With Allow deleting files off, the question before the update says that the old one's files stay, and names their folder. Agreed by recommendation, 2026-12-23.",
        "No new component: SettingRow, Status, Progress, Button and Dialog."])
    qs = questions([("Offer the download when ffmpeg is already installed?", "yes, as the quiet button of frame 2: an old one may miss a format."),
                    ("Offer it at the first start?", "no. Only people with videos need it, and their tiles say where to get it.")])
    return div(rows + col(grid(dialogs, 2, 12) + rules + qs, st="flex: 1", gap=12), "display: flex; gap: 12px; align-items: flex-start")


def write(out):
    board(out, "UiVideoTiles", "Videos in the grid: the length, the preview on hover, Video under Medium", 1600, OWNER,
          "2026-12-16: how a video looks in the grid (ADR 0082), agreed with the recommendations", grid_body, tone="ok", state="Agreed and built")
    board(out, "UiVideoViewer", "A video in the viewer, until the app plays it", 1000, OWNER,
          "Board 256, the player, replaced this one 2026-12-17. 2026-12-16: the viewer on a video before it had a player (ADR 0082), agreed with the recommendations", viewer_body, tone="idle", state="Replaced by board 256")
    board(out, "UiVideoSupport", "Settings: video support, ffmpeg found or downloaded", 1500, OWNER,
          "2026-12-16: where ffmpeg comes from, and the download as an option (ADR 0082), agreed with the recommendations", settings_body, tone="ok", state="Agreed and built")


if __name__ == "__main__":
    write(sys.argv[1])
