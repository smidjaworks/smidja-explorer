# Board 263, how sure a rule is before it puts photo or illustration on (ADR 0085), with boardkit.py:
#   python -X utf8 design/scripts/boards_how_sure.py design/canvas/project
import sys

from boardkit import board, c, cap, col, el, grid, head, numbered, questions, small, table
from boards_tag_rules import frame, setting

OWNER = "2026-12-22: we could add the function, and also a small network, and an option to combine these to be sure"
CHOICES = [{"value": "balanced", "label": "Balanced"}, {"value": "sure", "label": "Extra sure"}]


def choice(value, hint):
    return c("Field", label="How to decide", hint=hint, control=el("SegmentedControl", options=CHOICES, value=value, aria_label="How to decide"))


def rule(name, lead, value, hint, count):
    return head(name, lead) + setting(True, "95", "On. New files are tagged as they are read.") + choice(value, hint) + small(count)


def cell(v):
    return {"text": v, "mono": True, "align": "end"}


def measured():
    rows = [["Today", "22%", "–", "–", "–", "–"], ["Balanced", "91%", "48%", "59%", "2.2%", "2.8%"],
            ["Balanced, with the photo tagger", "90%", "52%", "61%", "2.0%", "2.4%"], ["Extra sure", "–", "33%", "52%", "1.2%", "1.7%"]]
    return frame("4 What was measured, at 95%",
                 table(["", "Right first", "Photos tagged", "Drawings tagged", "Tags wrong", "AI tagged photo"],
                       [[r[0]] + [cell(v) for v in r[1:]] for r in rows], "What was measured", ["minmax(0, 1fr)"] + ["128px"] * 5),
                 "4,753 pictures of all the media, each scored by rules that never saw its source; the mean of three rounds. Today's figure is for photos alone. "
                 "None of 70 realistic AI faces was tagged photo.")


def body():
    top = grid(
        frame("1 Balanced, the start", rule("photo", "Medium · 4,452 files", "balanced", "Two scores made into one. Finds the most.", "Would tag 3,180 files now."),
              "The choice is under the percentage, for photo and illustration only.") +
        frame("2 Extra sure", rule("photo", "Medium · 4,452 files", "sure", "The same, and each of the two scores has to be at least 80%. Finds fewer, and is wrong less often.", "Would tag 2,190 files now."),
              "The count follows the choice, as it follows the percentage.") +
        frame("3 Any other tag", head("watercolour", "Style · 212 files") + setting(True, "95", "On. New files are tagged as they are read.") + small("Would tag 96 files now."),
              "As built today: no choice, because a tag you teach has one score."), 3, gap=8)
    low = grid(numbered("Rules", [
        "The app comes with both scores already taught. You teach nothing, and no other model is downloaded.",
        "From five examples of yours, they are counted beside the two scores and the choice is not shown. Where you describe a medium in your own words, all the media go by their descriptions.",
        "The percentage shown on a suggestion is the one the rule reads.",
        "Changing the choice does not take off what is already tagged. Taking back a run works as it does today.",
        "A picture whose file says it was made by AI is still never tagged photo."]) +
        questions([
            ("Which one to start with?", "Balanced. It finds clearly more, and about 2 tags in 100 are wrong."),
            ("Should the photo tagger help too?", "not now. It finds 2 to 4 more files in 100 and needs about 2 GB more graphics memory."),
            ("Is Extra sure worth having?", "yes, with one limit: it halves the wrong tags over all the media, but for photo alone it hardly helps (2.1% wrong, then 1.9%).")]), 2, gap=8)
    return col(top + measured() + low + small("The file counts are examples."), gap=8)


def write(out):
    board(out, "UiHowSure", "How sure a rule is before it tags a photo", 1000, OWNER, "2026-12-22: agreed (\"looks good for now\") and built (ADR 0085)", body, tone="ok", state="Built")


if __name__ == "__main__":
    write(sys.argv[1])
