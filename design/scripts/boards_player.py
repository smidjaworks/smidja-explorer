# Boards 256 to 258: videos played in the viewer (ADR 0082 §2), file groups in the grid and their file operations, and a
# group in the viewer with its subtitles (ADR 0083). With boardkit.py:
#   python -X utf8 design/scripts/boards_player.py design/canvas/project
import sys

from boardkit import (CREDIT, board, btn, c, cap, col, div, el, grid, iconbtn, num, numbered, panel, questions, row, small, src, text, window)

OWNER = "2026-12-16: enable to view video with srts as one file, not as multiple; group some files into one in our app, generic, videos are one of the adapters; build all features"

# Two glyphs the system lacks, drawn as its icons are (16 px, a 1.5 stroke): speaker and subtitles.
GLYPHS = {"speaker": "M2.5 6v4h2.5L8.5 13V3L5 6H2.5M11 5.8a3 3 0 0 1 0 4.4M12.8 4a5.5 5.5 0 0 1 0 8", "subtitles": "M2 3.5h12v9H2zM4.5 7.5h3M9.5 7.5h2M4.5 10h2M8.5 10h3"}


def glyph(name, label):
    return (f'<span role="img" aria-label="{label}" title="{label}" style="display: inline-flex; width: 32px; height: 32px; align-items: center; justify-content: center">'
            f'<svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="{GLYPHS[name]}"/></svg></span>')


def mono(t):
    return f'<span style="font-family: \'Geist Mono\', monospace; font-size: 12px; font-variant-numeric: tabular-nums">{t}</span>'


def player(at, of, value, playing=True, subs=True, label="Place in the video"):
    """The bar under the picture: Play or Pause, the place, the times, the sound, the subtitles, full screen."""
    return div(
        iconbtn("pause" if playing else "play", "Pause (Space)" if playing else "Play (Space)") + mono(at) +
        c("Slider", st="display: block; flex: 1; min-width: 0", aria_label=label, value=value, max=100, fill=True, value_text=f"{at} of {of}") + mono(of) +
        glyph("speaker", "Mute (M)") + c("Slider", st="display: block; flex: none", aria_label="Volume", value=80, value_text="80 %") +
        (glyph("subtitles", "Subtitles (C)") if subs else "") + iconbtn("full-screen", "Full screen (F11)"),
        "box-sizing: border-box; width: 100%; display: flex; align-items: center; gap: 12px; padding: 4px 8px; border-radius: 8px; background: var(--raised)")


def picture(k, w, h, inner=""):
    return div(f'<img src="{src(k)}" alt="A frame of the video" style="display: block; width: 100%; height: 100%; object-fit: cover">' + inner, f"position: relative; width: {w}px; height: {h}px; flex: none; overflow: hidden")


def line(words, size=20):
    return div(f'<span style="padding: 2px 8px; border-radius: 6px; background: #151515; color: #ffffff; font-size: {size}px; line-height: {size + 8}px">{words}</span>', "position: absolute; left: 0; right: 0; bottom: 20px; display: flex; justify-content: center")


def vid(k, name, length, **p):
    return c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", src=src(k), name=name, title=p.pop("title", f"{name}, {length}"), badge=length, **p)


def stage(inner):
    return div(inner, "flex: 1; min-height: 0; min-width: 0; box-sizing: border-box; border-radius: 10px; background: var(--panel); padding: 20px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px")


FACTS = [{"label": "Name", "value": "harbour_film.mp4"}, {"label": "Kind", "value": "MP4 video"}, {"label": "Length", "value": "24:10"},
         {"label": "Dimensions", "value": "1,920 × 1,080"}, {"label": "Size", "value": "1.2 GB"}]


def side(*parts):
    return panel("".join(parts), st="flex: 0 0 340px")


def part(title, inner):
    return c("Disclosure", inner, st="display: block", title=title, default_open=True)


# ---- 256 ----

def playing():
    left = div(stage(picture("twilight", 1000, 562) + div(player("3:42", "24:10", 15, subs=False), "width: 1000px")), "flex: 1; min-width: 0; display: flex")
    return window("1 Playing: the bar under the picture, the place in the video in the middle", ["Refs"], "Refs",
                  div(left + side(part("File", c("PropertyList", items=FACTS))), "flex: 1; min-height: 0; display: flex; gap: 8px"), w=1440, h=860)


def states():
    def one(t, inner, note):
        return panel(cap(t) + div(inner, "display: flex; flex-direction: column; gap: 8px") + small(note))
    big = btn("Play", variant="primary", icon="play")
    still = picture("twilight", 420, 236, div(big, "position: absolute; inset: 0; display: flex; align-items: center; justify-content: center"))
    full = div(picture("twilight", 420, 236, div(player("3:42", "24:10", 15, subs=False), "position: absolute; left: 8px; right: 8px; bottom: 8px")), "")
    cannot = c("EmptyState", "Its format is one the app cannot play. Your usual player may.", plain=True, icon="film", title="This video does not play here", action="Open with the default program")
    over = div(picture("twilight", 420, 236, div(btn("Play again", icon="play"), "position: absolute; inset: 0; display: flex; align-items: center; justify-content: center")), "")
    return grid(one("2 Opened: the still, and Play", still, "Nothing plays by itself. Space or a click on the picture plays and pauses.") +
                one("3 Full screen: the bar over the picture", full, "It goes after 2 seconds without the pointer or a key, and comes back with either.") +
                one("4 At the end", over, "It stops on its last picture. The next file is not opened by itself.") +
                one("5 A video the app cannot play", cannot, "HEVC from many phones, AVI, WMV and others. The thumbnail and the preview in the grid work all the same."), 2, 12)


def keys():
    ks = [("Space", "Play or pause"), ("Shift+Left, Shift+Right", "5 seconds back or on"), ("M", "Sound off or on"), ("C", "Subtitles off or on"), ("F11 or Enter", "Full screen"), ("Left, Right", "The file before or after, as on a picture")]
    return panel(cap("The keys") + "".join(row(c("Badge", k, st="display: inline-flex", variant="key") + text(w)) for k, w in ks), gap=6)


def player_body():
    rules = numbered("Rules", [
        "The bar is a new part of the design system, PlayerBar, made of Button, Slider and the two new icons speaker and subtitles. It is added to the system once this board is agreed.",
        "A video is read in pieces, so one of several GB starts at once and the slider reaches any place in it.",
        "The sound's level is kept for the next video, and the place in a video until the app closes.",
        "Leaving the file, the tab or the viewer pauses it. Two videos never play at once.",
        "Turn, zoom, faces and colours are not offered on a video, as on board 254.",
        "Playing needs no ffmpeg: a video with no thumbnail plays too.",
        "Hidden to the tray or minimised, the video pauses."])
    qs = questions([("Play as soon as it is opened?", "no. The app plays nothing by itself, and paging through a folder with the arrow keys would start the sound of each."),
                    ("A double click on a video in the grid: the viewer or your usual player?", "the viewer, as for a picture. Today it opens your usual player; that stays in the file's menu, as Open with the default program. It changes what you are used to, so it needs your word."),
                    ("Left and Right: seek, as video players do, or page, as the viewer does?", "page, with Shift to seek. They mean the same on every file that way."),
                    ("Go on from where you stopped the last time, after the app was closed?", "not now. It needs a place to keep it for each video; say so if you want it.")])
    return div(col(playing(), st="flex: none") + col(states() + div(keys() + div(qs, "flex: 1; min-width: 0"), "display: flex; gap: 12px; align-items: flex-start") + rules + small(CREDIT + " They stand in for frames of videos."), st="flex: 1", gap=12), "display: flex; gap: 12px; align-items: flex-start")


# ---- 257 ----

def count(n, label):
    return el("Button", str(n), size="xs", icon="layers", aria_label=label, title=label)


def folded():
    before = grid(vid("twilight", "harbour_film.mp4", "24:10") + "".join(c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", kind=k, name=n, title=n) for k, n in [("SRT", "harbour_film.en.srt"), ("SRT", "harbour_film.cs.srt")]) +
                  c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", src=src("windmill"), name="DSC_0142.jpg", title="DSC_0142.jpg") + c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", kind="NEF", name="DSC_0142.nef", title="DSC_0142.nef"), 5, 12)
    after = grid(vid("twilight", "harbour_film.mp4", "24:10", stack=count(3, "3 files in this group")) +
                 c("GridTile", st="display: block; min-width: 0", ratio="4 / 3", src=src("windmill"), name="DSC_0142.jpg", title="DSC_0142.jpg", stack=count(2, "2 files in this group")), 5, 12)
    return panel(cap("1 Now: five files") + before) + panel(cap("2 As groups: two tiles, each with how many files it holds") + after +
                 small("The tile is the stack a sequence has (board 128), with the number of files. A press on it opens the list of frame 3."))


def opened():
    cols = [{"key": "n", "label": "Name"}, {"key": "r", "label": "What it is", "width": "160px"}, {"key": "s", "label": "Size", "width": "90px", "align": "end", "mono": True}]
    rows = [{"key": "a", "cells": ["harbour_film.mp4", "Video, shown", "1.2 GB"]}, {"key": "b", "cells": ["harbour_film.en.srt", "Subtitles, English", "84 kB"]}, {"key": "d", "cells": ["harbour_film.cs.srt", "Subtitles, Czech", "88 kB"]}]
    return panel(cap("3 The files of a group, from the number on its tile") + c("Table", st="display: flex", aria_label="Files in this group", columns=cols, rows=rows) +
                 row(btn("Show in Explorer", size="sm") + btn("Ungroup", size="sm")) + small("A popover at the tile. A double click opens the file with its own program."))


def by_hand():
    bar = c("SelectionBar", btn("Copy to…", size="sm") + btn("Move to…", size="sm") + btn("Group as one file", size="sm", icon="layers") + btn("Clear", size="sm", variant="plain"), st="display: block", summary="4 selected", detail="38 MB")
    ask = c("Dialog", div(text("The file shown is the one you pick here. The others go with it when it is moved, copied, renamed or deleted.") +
            c("MenuButton", st="display: block", label="Shown", value="poster_final.png", items=["poster_final.png", "poster_final.psd", "poster_fonts.txt", "poster_notes.txt"], fill=True), "display: flex; flex-direction: column; gap: 12px"), title="Group 4 files as one?", confirm="Group", cancel="Cancel")
    return panel(cap("4 By hand: select files in one folder, then Group as one file") + bar + ask + small("Offered only for files of one folder; else the button is off and says why. Undo takes it back."))


def operations():
    dele = c("Dialog", "harbour_film.mp4 and the 2 files grouped with it go to the recycle bin.", title="Delete 3 files?", confirm="Delete", cancel="Cancel")
    ren = c("Dialog", div(c("Field", st="display: block", label="Name", value="Harbour 1962.mp4") + small("Also renamed: harbour_film.en.srt to Harbour 1962.en.srt, harbour_film.cs.srt to Harbour 1962.cs.srt."), "display: flex; flex-direction: column; gap: 8px"), title="Rename harbour_film.mp4", confirm="Rename", cancel="Cancel")
    return panel(cap("5 What you do to one is done to all of them, and the questions say so") + grid(dele + ren, 2, 12) + c("Toast", "3 files moved to Films.", st="display: block", action="Undo"))


def switches():
    sw = lambda t, h, on: c("SettingRow", title=t, hint=h, control=el("Switch", default_checked=on, aria_label=t))
    return panel(cap("6 Settings, Files: what is grouped by itself") +
                 sw("Subtitles with their video", "film.srt and film.en.srt with film.mp4.", True) +
                 sw("Metadata files with their picture", "The .xmp and .reflib.json files that go with a picture already.", True) +
                 sw("Camera raw with its JPEG", "DSC_0142.nef with DSC_0142.jpg. Off, as some keep them apart on purpose.", False) +
                 small("View in the toolbar gets Groups as one tile, beside Sequences as one tile: off, every file has its own tile and nothing else changes."))


def groups_body():
    rules = numbered("Rules", [
        "Found by the names alone, in one folder, so it is right at once and never waits in Review. With film.mp4 and film.mkv both there, film.srt belongs to neither.",
        "Tags and notes are on the file shown. Those of the others stay on them and come back when they are ungrouped.",
        "A search that matches a name in the group finds the file shown.",
        "Ungroup on a group found by itself is remembered: it is not grouped again.",
        "A file whose name is taken at the destination stays where it is and is listed as failed, as now.",
        "When the file shown goes missing, the others have their tiles again: no file is ever out of reach.",
        "No new component: GridTile's stack, Popover, Table, SelectionBar, Dialog and SettingRow."])
    qs = questions([("The same stack for a group as for a sequence?", "yes. Both are several files in one tile; the number opens what is in it."),
                    ("Count a group as one file in the folder's count and the status bar?", "yes, one. The selection's size counts all of them, and the questions before a delete say the true number."),
                    ("Raw and JPEG pairs on from the start?", "no, for those who sort them apart."),
                    ("Groups in the folders outside the library too?", "yes for the ones found by name; by hand only inside it, where the app has a place to keep them.")])
    return div(col(folded() + by_hand() + operations(), st="flex: 0 0 1500px", gap=12) + col(opened() + switches() + rules + qs + small(CREDIT + " They stand in for frames of videos."), st="flex: 1", gap=12), "display: flex; gap: 12px; align-items: flex-start")


# ---- 258 ----

def in_group(current):
    def one(n, what):
        return c("SidebarRow", st="display: block", icon="file" if "srt" in n else "film", label=n, count=what, pressed=True if n == current else None)
    return (one("harbour_film.mp4", "shown") + one("harbour_film.en.srt", "English") + one("harbour_film.cs.srt", "Czech") + row(btn("Show in Explorer", size="sm") + btn("Ungroup", size="sm"), st="padding-top: 8px"))


def subtitled():
    left = div(stage(picture("twilight", 1000, 562, line("The boats come in before the light goes.")) + div(player("3:42", "24:10", 15), "width: 1000px")), "flex: 1; min-width: 0; display: flex")
    return window("1 A film with its subtitles: one file, the words over the picture", ["Refs"], "Refs",
                  div(left + side(part("File", c("PropertyList", items=FACTS)), part("Files in this group", in_group("harbour_film.mp4"))), "flex: 1; min-height: 0; display: flex; gap: 8px"), w=1440, h=860)


def subtitle_menu():
    items = [{"label": "Off", "checked": False}, {"label": "English", "checked": True}, {"label": "Czech", "checked": False}]
    return panel(cap("2 The subtitles' button opens the choice") + c("Menu", st="display: inline-block; width: 220px", aria_label="Subtitles", items=items) +
                 small("The names come from the files: .en is English. One with no language in its name is called by its file name. C turns them off and on again."))


def subtitles_body():
    rules = numbered("Rules", [
        "The button is there only when the group has subtitles. .srt, .vtt, .ass and .ssa are read; the styling of .ass is left out.",
        "The language chosen is kept: the next film starts with it when it has it. The first time, the app's own language, else none.",
        "Text saved in an older encoding is read too, so Czech letters are right.",
        "In full screen the words move up while the bar is there, so it never covers them.",
        "Files in this group is a part of the panel as the others are, and can be hidden in Settings, Viewer. It is there for every group, not for films alone."])
    qs = questions([("Subtitles on by themselves when a film has them?", "only in the language chosen before, or the app's. Else Off."),
                    ("Subtitles inside an MKV file?", "not now. They need ffmpeg to take them out first; the files beside the film come first.")])
    return div(col(subtitled(), st="flex: none") + col(subtitle_menu() + rules + qs + small(CREDIT + " They stand in for frames of videos."), st="flex: 1", gap=12), "display: flex; gap: 12px; align-items: flex-start")


def write(out):
    board(out, "UiVideoPlayer", "The viewer plays videos", 1180, OWNER, "2026-12-16: playing a video in the viewer (ADR 0082 §2), to agree", player_body)
    board(out, "UiFileGroups", "File groups: several files shown and handled as one", 1380, OWNER, "2026-12-16: a film with its subtitles, a raw with its JPEG, or files picked by hand (ADR 0083), to agree", groups_body)
    board(out, "UiVideoSubtitles", "A group in the viewer, and a film's subtitles", 960, OWNER, "2026-12-16: the subtitles of a film's group while it plays (ADR 0083 §5), to agree", subtitles_body)


if __name__ == "__main__":
    write(sys.argv[1])
