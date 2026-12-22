# Board 262, a tag put on by itself from a percentage (ADR 0085), with boardkit.py:
#   python -X utf8 design/scripts/boards_tag_rules.py design/canvas/project
import sys

from boardkit import CREDIT, board, c, cap, col, div, el, fname, grid, head, numbered, panel, questions, row, small, table, text, tile

OWNER = "2026-12-22: how to improve confidence on photos and add an autotagging rule, configurable on % of confidence"


def setting(on, percent, hint, extra=""):
    switch = el("Switch", checked=on, aria_label="Put on by itself")
    return c("SettingRow", extra, title="Put on by itself", hint=hint, control=switch) + (
        row(div(c("Field", label="From", value=percent, numeric=True), "width: 88px; flex: none") +
            small("per cent sure, from 50 to 99. Lower finds more and is wrong more often."), gap=12, st="align-items: flex-end"))


def frame(title, inner, words, st=""):
    return panel(cap(title) + inner + small(words), gap=12, pad=16, st=st)


def tag_panel():
    off = head("illustration", "Medium · 1,204 files") + setting(False, "95", "Puts this tag on files the image model is sure of, without asking you.") + small("Would tag 3,180 files now.")
    on = head("illustration", "Medium · 4,452 files") + setting(True, "95", "On since 22 December. New files are tagged as they are read.") + (
        cap("What it has done") + table(["When", "Files", ""], [
            ["22 Dec 2026, 14:10", {"text": "3,180", "mono": True, "align": "end"}, {"text": el("Button", "Take back", variant="quiet", size="sm")}],
            ["23 Dec 2026, 09:02", {"text": "68", "mono": True, "align": "end"}, {"text": el("Button", "Take back", variant="quiet", size="sm")}]],
            "What the rule has done", ["minmax(0, 1fr)", "72px", "104px"]))
    return grid(frame("1 Tag manager, the chosen tag: the rule is off", off, "The count follows the percentage as it is typed. Nothing is tagged yet.") +
                frame("2 The same, switched on", on, "Files are those that still have the tag from the rule. A tag you confirmed yourself is yours and is not taken back."), 2, gap=8)


def described():
    lines = "a drawing\na digital painting of a character\nline art\na cartoon picture"
    return frame("5 The tag's description: one phrase on each line",
                 c("Field", label="Description", value=lines, multiline=True, rows=4, hint="One on each line. Together they work better than one long sentence."),
                 "Several plain phrases find more of a tag than one. A description of one line works as it does today.")


def sample(k, score):
    return div(tile(k) + small(score), "min-width: 0")


def asked():
    picks = grid("".join(sample(k, s) for k, s in (("dora", "95%"), ("tieleman", "95%"), ("lisa", "96%"), ("caille", "96%"), ("singing", "97%"), ("arabian", "99%"))), 3, gap=12)
    body = col(text("At 95% or more. You can take it all back in one step.") + cap("The least sure first") + picks + small("6 of 3,180 shown"), gap=8)
    return frame("3 Switching it on asks once, with the files it is least sure of",
                 c("Dialog", body, title="Put illustration on 3,180 files?", confirm="Tag 3,180 files", secondary="Show them all", width=600),
                 "The least sure are where the mistakes are, so they are the ones to look at.")


def marked():
    chips = row(c("Chip", "illustration", st="display: inline-flex") + c("SourceChip", st="display: inline-flex", source="other", label="Put on by your rule", score="96%", title="Put on by your rule for illustration, from 95%"), gap=8)
    return frame("4 In the viewer: a tag the rule put on says so", div(tile("lisa"), "width: 320px") + chips +
                 row(c("Button", "Confirm", st="display: inline-flex", size="sm") + c("Button", "Not illustration", st="display: inline-flex", size="sm", variant="quiet"), gap=8),
                 "Search, filters and counts treat it as any other tag. Confirm makes it yours; Not illustration takes it off and teaches the image model.")


def body():
    top = div(col(tag_panel() + described(), gap=8, st="flex: 1 1 1300px") + div(asked(), "flex: 1 1 900px; min-width: 0") + div(marked(), "flex: 1 1 560px; min-width: 0"),
              "display: flex; gap: 8px; align-items: flex-start")
    low = grid(numbered("Rules", [
        "Any tag that is suggested from its description or your examples can have one. All are off until you switch one on.",
        "The percentage is the image model's own score, the one shown on a suggestion's source.",
        "A tag you confirmed or rejected is never changed. A medium is not put on where you chose another, or where anything else speaks for another, such as the file's own AI data.",
        "What a rule puts on is not learned from. Only your own answers are.",
        "A file is tagged by a rule once: what you took back stays off, and is a suggestion again.",
        "Taking back a run is one step of undo. Switching the rule off leaves its tags on."]) +
        questions([
            ("Where do the rules live: with each tag, or on one page in Settings?", "with the tag, beside its description and its examples. The tag manager's list can be filtered to the tags with a rule."),
            ("Which percentage to start from?", "95. Fewer files, but few mistakes; you lower it after looking at what it finds."),
            ("Should a wrong rule tag also take other media off when you choose another?", "yes: choosing photo by hand takes off the illustration a rule put on, never one you put on yourself.")]), 2, gap=8)
    return col(top + low + small("The numbers are examples. " + CREDIT), gap=8)


def write(out):
    board(out, "UiTagRules", "A tag put on by itself, from a percentage you set", 960, OWNER,
          "2026-12-22: the part below the window is built (ADR 0085); no screen until this is agreed", body)


if __name__ == "__main__":
    write(sys.argv[1])
