import { describe, expect, it } from "vitest";
import {
  batchesCommandFor,
  commandFor,
  dupesCommandFor,
  fileLogCommandFor,
  historyCommandFor,
  lookalikesCommandFor,
  lookup,
  pinNumberFor,
  queueCommandFor,
  reviewCommandFor,
  similarCommandFor,
  tagMatchCommandFor,
  tabCommandAt,
  tabCommandFor,
  tagManagerCommandFor,
  viewerCommandFor,
  type KeyPress,
} from "./keymap";

function press(key: string, held: Partial<Omit<KeyPress, "key">> = {}): KeyPress {
  return { key, ctrlKey: false, altKey: false, shiftKey: false, ...held };
}

const alt = { altKey: true };
const ctrl = { ctrlKey: true };

describe("commandFor", () => {
  it("goes back, forward and up with Alt and an arrow", () => {
    expect(commandFor(press("ArrowLeft", alt))).toBe("back");
    expect(commandFor(press("ArrowRight", alt))).toBe("forward");
    expect(commandFor(press("ArrowUp", alt))).toBe("up");
  });

  it("steps through the date groups with Ctrl and Up or Down, and leaves the plain arrows to the grid", () => {
    expect(commandFor(press("ArrowUp", ctrl))).toBe("groupPrevious");
    expect(commandFor(press("ArrowDown", ctrl))).toBe("groupNext");
    expect(commandFor(press("ArrowDown"))).toBeUndefined();
    expect(commandFor(press("ArrowDown", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
  });

  it("puts the cursor into the address with Ctrl+L", () => {
    expect(commandFor(press("l", ctrl))).toBe("address");
  });

  it("makes the tiles bigger with Ctrl and plus, on either key, and smaller with Ctrl and minus", () => {
    expect(commandFor(press("=", ctrl))).toBe("bigger");
    expect(commandFor(press("+", { ctrlKey: true, shiftKey: true }))).toBe("bigger");
    expect(commandFor(press("+", ctrl))).toBe("bigger");
    expect(commandFor(press("-", ctrl))).toBe("smaller");
  });

  it("goes back with Backspace", () => {
    expect(commandFor(press("Backspace"))).toBe("back");
  });

  it("leaves the plain arrows to the grid", () => {
    expect(commandFor(press("ArrowLeft"))).toBeUndefined();
    expect(commandFor(press("ArrowUp"))).toBeUndefined();
    expect(commandFor(press("ArrowDown", alt))).toBeUndefined();
  });

  it("selects everything with Ctrl+A and clears with Escape", () => {
    expect(commandFor(press("a", ctrl))).toBe("selectAll");
    expect(commandFor(press("Escape"))).toBe("clearSelection");
  });

  it("reads a letter the same with Caps Lock on", () => {
    expect(commandFor(press("A", ctrl))).toBe("selectAll");
    expect(commandFor(press("E", ctrl))).toBe("reveal");
  });

  it("copies the path with Ctrl+Shift+C, and the entries with Ctrl+C", () => {
    expect(commandFor(press("C", { ctrlKey: true, shiftKey: true }))).toBe("copyPath");
    expect(commandFor(press("c", ctrl))).toBe("copy");
    expect(commandFor(press("x", ctrl))).toBe("cut");
    expect(commandFor(press("v", ctrl))).toBe("paste");
  });

  it("switches the view with Ctrl and a digit", () => {
    expect(commandFor(press("1", ctrl))).toBe("view.grid");
    expect(commandFor(press("k", ctrl))).toBe("filter");
    expect(commandFor(press("2", ctrl))).toBe("view.list");
    expect(commandFor(press("3", ctrl))).toBe("view.details");
    expect(commandFor(press("4", ctrl))).toBe("view.cards"); // after the three it had before Cards (board 115)
    expect(commandFor(press("5", ctrl))).toBeUndefined();
  });

  it("asks to delete with Delete, and knows no Shift+Delete", () => {
    expect(commandFor(press("Delete"))).toBe("delete");
    expect(commandFor(press("t"))).toBe("tags");
    expect(commandFor(press("T", { shiftKey: true }))).toBeUndefined();
    expect(commandFor(press("Delete", { shiftKey: true }))).toBeUndefined();
  });

  it("renames with F2 and makes a folder with Ctrl+Shift+N", () => {
    expect(commandFor(press("F2"))).toBe("rename");
    expect(commandFor(press("N", { ctrlKey: true, shiftKey: true }))).toBe("newFolder");
    expect(commandFor(press("n", { ctrlKey: true }))).toBeUndefined();
  });

  it("imports a folder here, with tags, with Ctrl+I (board 90)", () => {
    expect(commandFor(press("i", { ctrlKey: true }))).toBe("importHere");
    expect(commandFor(press("I", { ctrlKey: true }))).toBe("importHere");
    expect(commandFor(press("i"))).toBeUndefined();
  });

  it("looks for changes with F5", () => {
    expect(commandFor(press("F5"))).toBe("refresh");
  });

  it("knows no command for a key held with something the map does not use", () => {
    expect(commandFor(press("a"))).toBeUndefined();
    expect(commandFor(press("a", { ctrlKey: true, altKey: true }))).toBeUndefined();
    expect(commandFor(press("Backspace", ctrl))).toBeUndefined();
    expect(commandFor(press("Escape", { shiftKey: true }))).toBeUndefined();
    expect(commandFor(press("ArrowLeft", { altKey: true, shiftKey: true }))).toBeUndefined();
  });

  it("is not fooled by the name of an object's own method", () => {
    expect(commandFor(press("toString"))).toBeUndefined();
    expect(commandFor(press("constructor"))).toBeUndefined();
  });
});

describe("tabCommandFor", () => {
  it("opens the settings with Ctrl and comma", () => {
    expect(tabCommandFor(press(",", ctrl))).toBe("tab.settings");
  });

  it("opens Review, Tags, Duplicates and History with their keys (board 130), which no other map uses", () => {
    const shift = { ctrlKey: true, shiftKey: true };
    expect(tabCommandFor(press("R", shift))).toBe("tab.review");
    expect(tabCommandFor(press("T", shift))).toBe("tab.tags");
    expect(tabCommandFor(press("U", shift))).toBe("tab.duplicates");
    expect(tabCommandFor(press("h", ctrl))).toBe("tab.history");
    for (const p of [press("R", shift), press("T", shift), press("U", shift), press("h", ctrl)]) {
      expect(commandFor(p)).toBeUndefined();
    }
  });

  it("opens the Queue with Ctrl and J, which no other key of the map uses (board 110)", () => {
    expect(tabCommandFor(press("j", ctrl))).toBe("tab.queue");
    expect(tabCommandFor(press("J", ctrl))).toBe("tab.queue");
    expect(commandFor(press("j", ctrl))).toBeUndefined();
  });

  it("opens, closes and moves between tabs with Ctrl", () => {
    expect(tabCommandFor(press("t", ctrl))).toBe("tab.new");
    expect(tabCommandFor(press("W", ctrl))).toBe("tab.close");
    expect(tabCommandFor(press("Tab", ctrl))).toBe("tab.next");
    expect(tabCommandFor(press("Tab", { ctrlKey: true, shiftKey: true }))).toBe("tab.previous");
  });

  it("quits with Ctrl and Q, which no other key of the map uses", () => {
    expect(tabCommandFor(press("q", ctrl))).toBe("app.quit");
    expect(tabCommandFor(press("Q", ctrl))).toBe("app.quit");
    expect(commandFor(press("q", ctrl))).toBeUndefined();
    expect(tabCommandFor(press("q"))).toBeUndefined();
    expect(commandFor(press("q"))).toBeUndefined();
  });

  it("leaves Tab alone, and the browser's keys to the browser", () => {
    expect(tabCommandFor(press("Tab"))).toBeUndefined();
    expect(tabCommandFor(press("t"))).toBeUndefined();
    expect(tabCommandFor(press("a", ctrl))).toBeUndefined();
    expect(commandFor(press("t", ctrl))).toBeUndefined();
  });
});

describe("the pins' keys (board 34)", () => {
  it("pins or unpins with Ctrl+D", () => {
    expect(commandFor(press("d", ctrl))).toBe("togglePin");
    expect(commandFor(press("D", ctrl))).toBe("togglePin");
  });

  it("opens the first nine pins with Alt and a digit, and nothing else", () => {
    expect(pinNumberFor(press("1", alt))).toBe(1);
    expect(pinNumberFor(press("9", alt))).toBe(9);
    expect(pinNumberFor(press("0", alt))).toBeUndefined();
    expect(pinNumberFor(press("1", ctrl))).toBeUndefined();
    expect(pinNumberFor(press("1"))).toBeUndefined();
    expect(commandFor(press("1", alt))).toBeUndefined();
  });
});

describe("viewerCommandFor", () => {
  it("zooms, turns, flips and goes full screen with the keys of board 35", () => {
    expect(viewerCommandFor(press("0"))).toBe("fit");
    expect(viewerCommandFor(press("F", { shiftKey: true }))).toBe("fill");
    expect(viewerCommandFor(press("+", { shiftKey: true }))).toBe("zoomIn");
    expect(viewerCommandFor(press("="))).toBe("zoomIn");
    expect(viewerCommandFor(press("-"))).toBe("zoomOut");
    expect(viewerCommandFor(press("=", ctrl))).toBe("zoomIn");
    expect(viewerCommandFor(press("-", ctrl))).toBe("zoomOut");
    expect(viewerCommandFor(press("r"))).toBe("turnRight");
    expect(viewerCommandFor(press("R", { shiftKey: true }))).toBe("turnLeft");
    expect(viewerCommandFor(press("v"))).toBe("flipY");
    expect(viewerCommandFor(press("n"))).toBe("navigator");
    expect(viewerCommandFor(press("F11"))).toBe("fullScreen");
    expect(viewerCommandFor(press("Enter"))).toBe("fullScreen");
  });

  it("reads Caps Lock as the plain letter, and Shift with a letter it has no Shift for as the letter", () => {
    expect(viewerCommandFor(press("R"))).toBe("turnRight");
    expect(viewerCommandFor(press("H", { shiftKey: true }))).toBe("flipX");
  });

  it("leaves Alt, Ctrl with a letter, and Shift with a named key alone", () => {
    expect(viewerCommandFor(press("ArrowLeft", alt))).toBeUndefined();
    expect(viewerCommandFor(press("r", ctrl))).toBeUndefined();
    expect(viewerCommandFor(press("Enter", { shiftKey: true }))).toBeUndefined();
    expect(viewerCommandFor(press("Delete", { shiftKey: true }))).toBeUndefined();
  });

  it("confirms all suggested with A, and has no key that rejects (board 39)", () => {
    expect(viewerCommandFor(press("a"))).toBe("confirmAll");
    expect(viewerCommandFor(press("A"))).toBe("confirmAll"); // Caps Lock
    expect(viewerCommandFor(press("a", ctrl))).toBeUndefined(); // Ctrl+A stays the browser's
    expect(viewerCommandFor(press("Delete"))).toBe("delete"); // the file goes to the recycle bin, never a reject
    expect(viewerCommandFor(press("Backspace"))).toBeUndefined(); // a focused chip's
    expect(reviewCommandFor(press("a"))).toBe("confirm"); // the same key in review
  });

  it("takes none of the keys of the tabs, which work over the viewer", () => {
    for (const key of ["t", "w", "Tab", ","]) {
      expect(viewerCommandFor(press(key, ctrl))).toBeUndefined();
      expect(tabCommandFor(press(key, ctrl))).toBeDefined();
    }
  });
});

describe("reviewCommandFor", () => {
  it("answers to the key hints of board 4", () => {
    expect(reviewCommandFor(press(" "))).toBe("tick");
    expect(reviewCommandFor(press("a"))).toBe("confirm");
    expect(reviewCommandFor(press("r"))).toBe("reject");
    expect(reviewCommandFor(press("j"))).toBe("nextGroup");
    expect(reviewCommandFor(press("k"))).toBe("previousGroup");
    expect(reviewCommandFor(press("Enter"))).toBe("open");
  });

  it("reads Caps Lock as the plain letter", () => {
    expect(reviewCommandFor(press("A"))).toBe("confirm");
    expect(reviewCommandFor(press("J"))).toBe("nextGroup");
  });

  it("leaves keys held with Ctrl, Alt or Shift, and the arrows, to others", () => {
    expect(reviewCommandFor(press("a", ctrl))).toBeUndefined();
    expect(reviewCommandFor(press("r", alt))).toBeUndefined();
    expect(reviewCommandFor(press("A", { shiftKey: true }))).toBeUndefined();
    expect(reviewCommandFor(press("ArrowRight"))).toBeUndefined();
    expect(reviewCommandFor(press("t"))).toBeUndefined();
  });
});

describe("undo, redo, favourites and saving a view (boards 40 to 42)", () => {
  const shift = { ctrlKey: true, shiftKey: true };

  it("undoes with Ctrl+Z and does again with Ctrl+Y or Ctrl+Shift+Z, on every tab", () => {
    expect(tabCommandFor(press("z", ctrl))).toBe("edit.undo");
    expect(tabCommandFor(press("Z", ctrl))).toBe("edit.undo"); // Caps Lock
    expect(tabCommandFor(press("y", ctrl))).toBe("edit.redo");
    expect(tabCommandFor(press("Z", shift))).toBe("edit.redo");
    expect(tabCommandFor(press("z"))).toBeUndefined();
    expect(tabCommandFor(press("z", alt))).toBeUndefined();
  });

  it("leaves Ctrl+Z and Ctrl+Y to a text field, but not the other keys of the tabs", () => {
    const input = document.createElement("input");
    const area = document.createElement("textarea");
    const tile = document.createElement("div");
    expect(tabCommandAt(press("z", ctrl), input)).toBeUndefined();
    expect(tabCommandAt(press("y", ctrl), area)).toBeUndefined();
    expect(tabCommandAt(press("Z", shift), input)).toBeUndefined();
    expect(tabCommandAt(press("z", ctrl), tile)).toBe("edit.undo");
    expect(tabCommandAt(press("z", ctrl), null)).toBe("edit.undo");
    expect(tabCommandAt(press("t", ctrl), input)).toBe("tab.new");
  });

  it("toggles favourites with S in the browser and the viewer, and saves a view with Ctrl+S", () => {
    expect(commandFor(press("s"))).toBe("favourite");
    expect(commandFor(press("S"))).toBe("favourite");
    expect(viewerCommandFor(press("s"))).toBe("favourite");
    expect(commandFor(press("s", ctrl))).toBe("saveView");
    expect(viewerCommandFor(press("s", ctrl))).toBeUndefined();
  });
});

describe("find similar's key (board 25)", () => {
  const shift = { shiftKey: true };

  it("is Shift and S in the browser and the viewer; S alone stays favourites", () => {
    expect(commandFor(press("S", shift))).toBe("similar");
    expect(commandFor(press("s"))).toBe("favourite");
    expect(viewerCommandFor(press("S", shift))).toBe("similar");
    expect(viewerCommandFor(press("s"))).toBe("favourite");
  });

  it("gives Shift no other key of the browser", () => {
    expect(commandFor(press("Delete", shift))).toBeUndefined();
    expect(commandFor(press("T", shift))).toBeUndefined();
    expect(commandFor(press("S", { shiftKey: true, altKey: true }))).toBeUndefined();
    expect(tabCommandFor(press("T", shift))).toBeUndefined();
  });
});

describe("lookup", () => {
  const map = { a: 1, "ctrl+a": 2, "alt+shift+Enter": 3 };

  it("names a press as the maps do: the keys held, a letter in lower case", () => {
    expect(lookup(map, press("A"))).toBe(1);
    expect(lookup(map, press("a", ctrl))).toBe(2);
    expect(lookup(map, press("Enter", { altKey: true, shiftKey: true }))).toBe(3);
  });

  it("has nothing for a press the map lacks, nor for Ctrl and Alt together", () => {
    expect(lookup(map, press("b"))).toBeUndefined();
    expect(lookup(map, press("a", { ctrlKey: true, altKey: true }))).toBeUndefined();
    expect(lookup(map, press("toString"))).toBeUndefined();
  });
});

describe("the keys of the tool tabs", () => {
  const shift = { shiftKey: true };
  const win = { metaKey: true };

  it("Batches: Up, Down, Enter and F2 with whatever held; Ctrl+K finds, K alone does not", () => {
    expect(batchesCommandFor(press("ArrowDown", { ctrlKey: true, shiftKey: true }))).toBe("next");
    expect(batchesCommandFor(press("ArrowUp", alt))).toBe("previous");
    expect(batchesCommandFor(press("Enter", ctrl))).toBe("open");
    expect(batchesCommandFor(press("F2", shift))).toBe("rename");
    expect(batchesCommandFor(press("K", { ctrlKey: true, altKey: true }))).toBe("find");
    expect(batchesCommandFor(press("k"))).toBeUndefined();
  });

  it("the file log: Up and Down with whatever held", () => {
    expect(fileLogCommandFor(press("ArrowDown", alt))).toBe("next");
    expect(fileLogCommandFor(press("ArrowUp"))).toBe("previous");
    expect(fileLogCommandFor(press("Enter"))).toBeUndefined();
  });

  it("History: Enter with whatever held", () => {
    expect(historyCommandFor(press("Enter", { ctrlKey: true, altKey: true }))).toBe("showResult");
    expect(historyCommandFor(press("Escape"))).toBeUndefined();
  });

  it("the tag manager: Ctrl+N alone", () => {
    expect(tagManagerCommandFor(press("N", ctrl))).toBe("newTag");
    expect(tagManagerCommandFor(press("n", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
    expect(tagManagerCommandFor(press("n", { ctrlKey: true, ...win }))).toBeUndefined();
    expect(tagManagerCommandFor(press("n"))).toBeUndefined();
  });

  it("the duplicates: a key alone, or Shift+S; nothing with another key held or the Windows key", () => {
    expect(dupesCommandFor(press("ArrowLeft"))).toBe("previousCopy");
    expect(dupesCommandFor(press("ArrowRight"))).toBe("nextCopy");
    expect(dupesCommandFor(press("ArrowUp"))).toBe("copyAbove");
    expect(dupesCommandFor(press("ArrowDown", shift))).toBe("copyBelow");
    expect(dupesCommandFor(press("ArrowLeft", ctrl))).toBe("previousCopy");
    expect(dupesCommandFor(press("a", ctrl))).toBe("pickAll");
    expect(dupesCommandFor(press(" ", ctrl))).toBe("togglePick");
    expect(dupesCommandFor(press(" "))).toBe("togglePick");
    expect(dupesCommandFor(press("K"))).toBe("keep");
    expect(dupesCommandFor(press("Delete"))).toBe("bin");
    expect(dupesCommandFor(press("n"))).toBe("notDuplicate");
    expect(dupesCommandFor(press("Enter"))).toBe("open");
    expect(dupesCommandFor(press("S", shift))).toBe("similar");
    expect(dupesCommandFor(press("k", shift))).toBeUndefined();
    expect(dupesCommandFor(press("Delete", ctrl))).toBeUndefined();
    expect(dupesCommandFor(press("k", win))).toBeUndefined();
    expect(dupesCommandFor(press("S", { shiftKey: true, ...win }))).toBeUndefined();
  });

  it("the review: Shift+S finds similar, not with the Windows key; the key hints take it", () => {
    expect(reviewCommandFor(press("S", shift))).toBe("similar");
    expect(reviewCommandFor(press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(reviewCommandFor(press("a", win))).toBe("confirm");
  });

  it("the look-alikes: Ctrl+A, Enter without Ctrl, Shift+S, and I with or without Shift", () => {
    expect(lookalikesCommandFor(press("A", { ctrlKey: true, ...win }))).toBe("selectAll");
    expect(lookalikesCommandFor(press("a", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
    for (const held of [{}, shift, alt, { altKey: true, shiftKey: true }, win])
      expect(lookalikesCommandFor(press("Enter", held))).toBe("open");
    expect(lookalikesCommandFor(press("Enter", ctrl))).toBeUndefined();
    expect(lookalikesCommandFor(press("S", shift))).toBe("similar");
    expect(lookalikesCommandFor(press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(lookalikesCommandFor(press("i"))).toBe("why");
    expect(lookalikesCommandFor(press("I", shift))).toBe("why");
    expect(lookalikesCommandFor(press("i", alt))).toBeUndefined();
    expect(lookalikesCommandFor(press("i", win))).toBeUndefined();
  });

  it("find similar: Enter without Ctrl or Alt, Ctrl+A, Shift+S; the Windows key changes nothing", () => {
    expect(similarCommandFor(press("Enter", shift))).toBe("open");
    expect(similarCommandFor(press("Enter", alt))).toBeUndefined();
    expect(similarCommandFor(press("a", { ctrlKey: true, ...win }))).toBe("selectAll");
    expect(similarCommandFor(press("a", { ctrlKey: true, altKey: true }))).toBeUndefined();
    expect(similarCommandFor(press("S", { shiftKey: true, ...win }))).toBe("findAgain");
  });

  it("find similar and the look-alikes: Space and Ctrl+Space pick (board 113, D2), T tags and S puts in favourites (board 112)", () => {
    for (const commandFor of [similarCommandFor, lookalikesCommandFor]) {
      expect(commandFor(press(" "))).toBe("toggle");
      expect(commandFor(press(" ", ctrl))).toBe("toggle");
      expect(commandFor(press(" ", alt))).toBeUndefined();
      expect(commandFor(press("t"))).toBe("tags");
      expect(commandFor(press("s"))).toBe("favourite");
      expect(commandFor(press("t", ctrl))).toBeUndefined();
    }
  });

  it("images for a tag: Space ticks, Ctrl+A ticks all, Enter opens, Shift+S finds similar (board 113, D5)", () => {
    expect(tagMatchCommandFor(press(" "))).toBe("tick");
    expect(tagMatchCommandFor(press("A", ctrl))).toBe("tickAll");
    expect(tagMatchCommandFor(press("Enter"))).toBe("open");
    expect(tagMatchCommandFor(press("S", shift))).toBe("similar");
    expect(tagMatchCommandFor(press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(tagMatchCommandFor(press("a"))).toBe("confirm");
    expect(tagMatchCommandFor(press("r"))).toBe("reject");
    expect(tagMatchCommandFor(press("r", ctrl))).toBeUndefined();
  });
});

describe("queueCommandFor", () => {
  it("moves between the Queue's sections with Ctrl and Up or Down, and between its list and page with F6", () => {
    expect(queueCommandFor(press("ArrowUp", ctrl))).toBe("section.previous");
    expect(queueCommandFor(press("ArrowDown", ctrl))).toBe("section.next");
    expect(queueCommandFor(press("F6"))).toBe("section.focus");
    expect(queueCommandFor(press("ArrowDown"))).toBeUndefined();
  });
});
