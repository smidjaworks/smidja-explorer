import { describe, expect, it } from "vitest";
import { commandAt, commandFor, pinNumberFor, type KeyPress } from "./keymap";

function press(key: string, held: Partial<Omit<KeyPress, "key">> = {}): KeyPress {
  return { key, ctrlKey: false, altKey: false, shiftKey: false, ...held };
}

const alt = { altKey: true };
const ctrl = { ctrlKey: true };

describe("commandFor", () => {
  it("goes back, forward and up with Alt and an arrow", () => {
    expect(commandFor("browser", press("ArrowLeft", alt))).toBe("back");
    expect(commandFor("browser", press("ArrowRight", alt))).toBe("forward");
    expect(commandFor("browser", press("ArrowUp", alt))).toBe("up");
  });

  it("steps through the date groups with Ctrl and Up or Down, and leaves the plain arrows to the grid", () => {
    expect(commandFor("browser", press("ArrowUp", ctrl))).toBe("groupPrevious");
    expect(commandFor("browser", press("ArrowDown", ctrl))).toBe("groupNext");
    expect(commandFor("browser", press("ArrowDown"))).toBeUndefined();
    expect(commandFor("browser", press("ArrowDown", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
  });

  it("puts the cursor into the address with Ctrl+L", () => {
    expect(commandFor("browser", press("l", ctrl))).toBe("address");
  });

  it("makes the tiles bigger with Ctrl and plus, on either key, and smaller with Ctrl and minus", () => {
    expect(commandFor("browser", press("=", ctrl))).toBe("bigger");
    expect(commandFor("browser", press("+", { ctrlKey: true, shiftKey: true }))).toBe("bigger");
    expect(commandFor("browser", press("+", ctrl))).toBe("bigger");
    expect(commandFor("browser", press("-", ctrl))).toBe("smaller");
  });

  it("goes back with Backspace", () => {
    expect(commandFor("browser", press("Backspace"))).toBe("back");
  });

  it("leaves the plain arrows to the grid", () => {
    expect(commandFor("browser", press("ArrowLeft"))).toBeUndefined();
    expect(commandFor("browser", press("ArrowUp"))).toBeUndefined();
    expect(commandFor("browser", press("ArrowDown", alt))).toBeUndefined();
  });

  it("selects everything with Ctrl+A and clears with Escape", () => {
    expect(commandFor("browser", press("a", ctrl))).toBe("selectAll");
    expect(commandFor("browser", press("Escape"))).toBe("clearSelection");
  });

  it("reads a letter the same with Caps Lock on", () => {
    expect(commandFor("browser", press("A", ctrl))).toBe("selectAll");
    expect(commandFor("browser", press("E", ctrl))).toBe("reveal");
  });

  it("copies the path with Ctrl+Shift+C, and the entries with Ctrl+C", () => {
    expect(commandFor("browser", press("C", { ctrlKey: true, shiftKey: true }))).toBe("copyPath");
    expect(commandFor("browser", press("c", ctrl))).toBe("copy");
    expect(commandFor("browser", press("x", ctrl))).toBe("cut");
    expect(commandFor("browser", press("v", ctrl))).toBe("paste");
  });

  it("switches the view with Ctrl and a digit", () => {
    expect(commandFor("browser", press("1", ctrl))).toBe("view.grid");
    expect(commandFor("browser", press("k", ctrl))).toBe("filter");
    expect(commandFor("browser", press("2", ctrl))).toBe("view.list");
    expect(commandFor("browser", press("3", ctrl))).toBe("view.details");
    expect(commandFor("browser", press("4", ctrl))).toBe("view.cards"); // after the three it had before Cards (board 115)
    expect(commandFor("browser", press("5", ctrl))).toBeUndefined();
  });

  it("asks to delete with Delete, and knows no Shift+Delete", () => {
    expect(commandFor("browser", press("Delete"))).toBe("delete");
    expect(commandFor("browser", press("t"))).toBe("tags");
    expect(commandFor("browser", press("T", { shiftKey: true }))).toBeUndefined();
    expect(commandFor("browser", press("Delete", { shiftKey: true }))).toBeUndefined();
  });

  it("renames with F2 and makes a folder with Ctrl+Shift+N", () => {
    expect(commandFor("browser", press("F2"))).toBe("rename");
    expect(commandFor("browser", press("N", { ctrlKey: true, shiftKey: true }))).toBe("newFolder");
    expect(commandFor("browser", press("n", { ctrlKey: true }))).toBeUndefined();
  });

  it("imports a folder here, with tags, with Ctrl+I (board 90)", () => {
    expect(commandFor("browser", press("i", { ctrlKey: true }))).toBe("importHere");
    expect(commandFor("browser", press("I", { ctrlKey: true }))).toBe("importHere");
    expect(commandFor("browser", press("i"))).toBeUndefined();
  });

  it("looks for changes with F5", () => {
    expect(commandFor("browser", press("F5"))).toBe("refresh");
  });

  it("knows no command for a key held with something the map does not use", () => {
    expect(commandFor("browser", press("a"))).toBeUndefined();
    expect(commandFor("browser", press("a", { ctrlKey: true, altKey: true }))).toBeUndefined();
    expect(commandFor("browser", press("Backspace", ctrl))).toBeUndefined();
    expect(commandFor("browser", press("Escape", { shiftKey: true }))).toBeUndefined();
    expect(commandFor("browser", press("ArrowLeft", { altKey: true, shiftKey: true }))).toBeUndefined();
  });

  it("is not fooled by the name of an object's own method", () => {
    expect(commandFor("browser", press("toString"))).toBeUndefined();
    expect(commandFor("browser", press("constructor"))).toBeUndefined();
  });
});

describe("tabCommandFor", () => {
  it("opens the settings with Ctrl and comma", () => {
    expect(commandFor("tabs", press(",", ctrl))).toBe("tab.settings");
  });

  it("opens Review, Tags, Duplicates and History with their keys (board 130), which no other map uses", () => {
    const shift = { ctrlKey: true, shiftKey: true };
    expect(commandFor("tabs", press("R", shift))).toBe("tab.review");
    expect(commandFor("tabs", press("T", shift))).toBe("tab.tags");
    expect(commandFor("tabs", press("U", shift))).toBe("tab.duplicates");
    expect(commandFor("tabs", press("h", ctrl))).toBe("tab.history");
    for (const p of [press("R", shift), press("T", shift), press("U", shift), press("h", ctrl)]) {
      expect(commandFor("browser", p)).toBeUndefined();
    }
  });

  it("opens the Queue with Ctrl and J, which no other key of the map uses (board 110)", () => {
    expect(commandFor("tabs", press("j", ctrl))).toBe("tab.queue");
    expect(commandFor("tabs", press("J", ctrl))).toBe("tab.queue");
    expect(commandFor("browser", press("j", ctrl))).toBeUndefined();
  });

  it("opens, closes and moves between tabs with Ctrl", () => {
    expect(commandFor("tabs", press("t", ctrl))).toBe("tab.new");
    expect(commandFor("tabs", press("W", ctrl))).toBe("tab.close");
    expect(commandFor("tabs", press("Tab", ctrl))).toBe("tab.next");
    expect(commandFor("tabs", press("Tab", { ctrlKey: true, shiftKey: true }))).toBe("tab.previous");
  });

  it("quits with Ctrl and Q, which no other key of the map uses", () => {
    expect(commandFor("tabs", press("q", ctrl))).toBe("app.quit");
    expect(commandFor("tabs", press("Q", ctrl))).toBe("app.quit");
    expect(commandFor("browser", press("q", ctrl))).toBeUndefined();
    expect(commandFor("tabs", press("q"))).toBeUndefined();
    expect(commandFor("browser", press("q"))).toBeUndefined();
  });

  it("leaves Tab alone, and the browser's keys to the browser", () => {
    expect(commandFor("tabs", press("Tab"))).toBeUndefined();
    expect(commandFor("tabs", press("t"))).toBeUndefined();
    expect(commandFor("tabs", press("a", ctrl))).toBeUndefined();
    expect(commandFor("browser", press("t", ctrl))).toBeUndefined();
  });
});

describe("the pins' keys (board 34)", () => {
  it("pins or unpins with Ctrl+D", () => {
    expect(commandFor("browser", press("d", ctrl))).toBe("togglePin");
    expect(commandFor("browser", press("D", ctrl))).toBe("togglePin");
  });

  it("opens the first nine pins with Alt and a digit, and nothing else", () => {
    expect(pinNumberFor(press("1", alt))).toBe(1);
    expect(pinNumberFor(press("9", alt))).toBe(9);
    expect(pinNumberFor(press("0", alt))).toBeUndefined();
    expect(pinNumberFor(press("1", ctrl))).toBeUndefined();
    expect(pinNumberFor(press("1"))).toBeUndefined();
    expect(commandFor("browser", press("1", alt))).toBeUndefined();
  });
});

describe("viewerCommandFor", () => {
  it("zooms, turns, flips and goes full screen with the keys of board 35", () => {
    expect(commandFor("viewer", press("0"))).toBe("fit");
    expect(commandFor("viewer", press("F", { shiftKey: true }))).toBe("fill");
    expect(commandFor("viewer", press("+", { shiftKey: true }))).toBe("zoomIn");
    expect(commandFor("viewer", press("="))).toBe("zoomIn");
    expect(commandFor("viewer", press("-"))).toBe("zoomOut");
    expect(commandFor("viewer", press("=", ctrl))).toBe("zoomIn");
    expect(commandFor("viewer", press("-", ctrl))).toBe("zoomOut");
    expect(commandFor("viewer", press("."))).toBe("turnRight");
    expect(commandFor("viewer", press(","))).toBe("turnLeft");
    expect(commandFor("viewer", press("r"))).toBe("faceNot"); // R is the no on the face opened (board 213), never a turn (UX review O2)
    expect(commandFor("viewer", press("v"))).toBe("flipY");
    expect(commandFor("viewer", press("n"))).toBe("navigator");
    expect(commandFor("viewer", press("F11"))).toBe("fullScreen");
    expect(commandFor("viewer", press("Enter"))).toBe("fullScreen");
  });

  it("reads Caps Lock as the plain letter, and Shift with a letter it has no Shift for as the letter", () => {
    expect(commandFor("viewer", press("G"))).toBe("grey");
    expect(commandFor("viewer", press("H", { shiftKey: true }))).toBe("flipX");
  });

  it("leaves Alt, Ctrl with a letter, and Shift with a named key alone", () => {
    expect(commandFor("viewer", press("ArrowLeft", alt))).toBeUndefined();
    expect(commandFor("viewer", press("r", ctrl))).toBeUndefined();
    expect(commandFor("viewer", press("Enter", { shiftKey: true }))).toBeUndefined();
    expect(commandFor("viewer", press("Delete", { shiftKey: true }))).toBeUndefined();
  });

  it("confirms all suggested with A, and has no key that rejects (board 39)", () => {
    expect(commandFor("viewer", press("a"))).toBe("confirmAll");
    expect(commandFor("viewer", press("A"))).toBe("confirmAll"); // Caps Lock
    expect(commandFor("viewer", press("a", ctrl))).toBeUndefined(); // Ctrl+A stays the browser's
    expect(commandFor("viewer", press("Delete"))).toBe("delete"); // the file goes to the recycle bin, never a reject
    expect(commandFor("viewer", press("Backspace"))).toBeUndefined(); // a focused chip's
    expect(commandFor("review", press("a"))).toBe("confirm"); // the same key in review
  });

  it("takes none of the keys of the tabs, which work over the viewer", () => {
    const tabs = { t: "tab.new", w: "tab.close", Tab: "tab.next", ",": "tab.settings" } as const;
    for (const [key, command] of Object.entries(tabs)) {
      expect(commandFor("viewer", press(key, ctrl))).toBeUndefined();
      expect(commandFor("tabs", press(key, ctrl))).toBe(command);
    }
  });
});

describe("reviewCommandFor", () => {
  it("answers to the key hints of board 4", () => {
    expect(commandFor("review", press(" "))).toBe("tick");
    expect(commandFor("review", press("a"))).toBe("confirm");
    expect(commandFor("review", press("r"))).toBe("reject");
    expect(commandFor("review", press("j"))).toBe("nextGroup");
    expect(commandFor("review", press("k"))).toBe("previousGroup");
    expect(commandFor("review", press("Enter"))).toBe("open");
  });

  it("reads Caps Lock as the plain letter", () => {
    expect(commandFor("review", press("A"))).toBe("confirm");
    expect(commandFor("review", press("J"))).toBe("nextGroup");
  });

  it("leaves keys held with Ctrl, Alt or Shift, and the arrows, to others", () => {
    expect(commandFor("review", press("a", ctrl))).toBeUndefined();
    expect(commandFor("review", press("r", alt))).toBeUndefined();
    expect(commandFor("review", press("A", { shiftKey: true }))).toBeUndefined();
    expect(commandFor("review", press("ArrowRight"))).toBeUndefined();
    expect(commandFor("review", press("t"))).toBeUndefined();
  });
});

describe("undo, redo, favourites and saving a view (boards 40 to 42)", () => {
  const shift = { ctrlKey: true, shiftKey: true };

  it("undoes with Ctrl+Z and does again with Ctrl+Y or Ctrl+Shift+Z, on every tab", () => {
    expect(commandFor("tabs", press("z", ctrl))).toBe("edit.undo");
    expect(commandFor("tabs", press("Z", ctrl))).toBe("edit.undo"); // Caps Lock
    expect(commandFor("tabs", press("y", ctrl))).toBe("edit.redo");
    expect(commandFor("tabs", press("Z", shift))).toBe("edit.redo");
    expect(commandFor("tabs", press("z"))).toBeUndefined();
    expect(commandFor("tabs", press("z", alt))).toBeUndefined();
  });

  it("leaves Ctrl+Z and Ctrl+Y to a text field, but not the other keys of the tabs", () => {
    const input = document.createElement("input");
    const area = document.createElement("textarea");
    const tile = document.createElement("div");
    expect(commandAt("tabs", press("z", ctrl), input)).toBeUndefined();
    expect(commandAt("tabs", press("y", ctrl), area)).toBeUndefined();
    expect(commandAt("tabs", press("Z", shift), input)).toBeUndefined();
    expect(commandAt("tabs", press("z", ctrl), tile)).toBe("edit.undo");
    expect(commandAt("tabs", press("z", ctrl), null)).toBe("edit.undo");
    expect(commandAt("tabs", press("t", ctrl), input)).toBe("tab.new");
  });

  it("toggles favourites with S in the browser and the viewer, and saves a view with Ctrl+S", () => {
    expect(commandFor("browser", press("s"))).toBe("favourite");
    expect(commandFor("browser", press("S"))).toBe("favourite");
    expect(commandFor("viewer", press("s"))).toBe("favourite");
    expect(commandFor("browser", press("s", ctrl))).toBe("saveView");
    expect(commandFor("viewer", press("s", ctrl))).toBeUndefined();
  });
});

describe("find similar's key (board 25)", () => {
  const shift = { shiftKey: true };

  it("is Shift and S in the browser and the viewer; S alone stays favourites", () => {
    expect(commandFor("browser", press("S", shift))).toBe("similar");
    expect(commandFor("browser", press("s"))).toBe("favourite");
    expect(commandFor("viewer", press("S", shift))).toBe("similar");
    expect(commandFor("viewer", press("s"))).toBe("favourite");
  });

  it("gives Shift no other key of the browser", () => {
    expect(commandFor("browser", press("Delete", shift))).toBeUndefined();
    expect(commandFor("browser", press("T", shift))).toBeUndefined();
    expect(commandFor("browser", press("S", { shiftKey: true, altKey: true }))).toBeUndefined();
    expect(commandFor("tabs", press("T", shift))).toBeUndefined();
  });
});

describe("commandFor", () => {
  it("knows no command by a name every object has", () => {
    expect(commandFor("browser", press("toString"))).toBeUndefined();
    expect(commandFor("viewer", press("constructor"))).toBeUndefined();
  });
});

describe("the keys of the tool tabs", () => {
  const shift = { shiftKey: true };
  const win = { metaKey: true };

  it("Batches: Up, Down, Enter and F2 with whatever held, Ctrl+Enter in a new tab; Ctrl+K finds, K alone does not", () => {
    expect(commandFor("batches", press("ArrowDown", { ctrlKey: true, shiftKey: true }))).toBe("next");
    expect(commandFor("batches", press("ArrowUp", alt))).toBe("previous");
    expect(commandFor("batches", press("Enter", ctrl))).toBe("openTab");
    expect(commandFor("batches", press("F2", shift))).toBe("rename");
    expect(commandFor("batches", press("K", { ctrlKey: true, altKey: true }))).toBe("find");
    expect(commandFor("batches", press("k"))).toBeUndefined();
  });

  it("the file log: Up and Down with whatever held", () => {
    expect(commandFor("fileLog", press("ArrowDown", alt))).toBe("next");
    expect(commandFor("fileLog", press("ArrowUp"))).toBe("previous");
    expect(commandFor("fileLog", press("Enter"))).toBeUndefined();
  });

  it("History: Enter with whatever held", () => {
    expect(commandFor("history", press("Enter", { ctrlKey: true, altKey: true }))).toBe("showResult");
    expect(commandFor("history", press("Escape"))).toBeUndefined();
  });

  it("the tag manager: Ctrl+N alone", () => {
    expect(commandFor("tagManager", press("N", ctrl))).toBe("newTag");
    expect(commandFor("tagManager", press("n", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
    expect(commandFor("tagManager", press("n", { ctrlKey: true, ...win }))).toBeUndefined();
    expect(commandFor("tagManager", press("n"))).toBeUndefined();
  });

  it("the duplicates: a key alone, an arrow with Shift or Ctrl, or Shift+S; nothing with another key held or the Windows key", () => {
    expect(commandFor("dupes", press("ArrowLeft"))).toBe("previousCopy");
    expect(commandFor("dupes", press("ArrowRight"))).toBe("nextCopy");
    expect(commandFor("dupes", press("ArrowUp"))).toBe("copyAbove");
    expect(commandFor("dupes", press("ArrowDown", shift))).toBe("copyBelow.stretch");
    expect(commandFor("dupes", press("ArrowLeft", ctrl))).toBe("previousCopy.keys");
    expect(commandFor("dupes", press("a", ctrl))).toBe("pickAll");
    expect(commandFor("dupes", press(" ", ctrl))).toBe("togglePick");
    expect(commandFor("dupes", press(" "))).toBe("togglePick");
    expect(commandFor("dupes", press("D"))).toBe("keep");
    expect(commandFor("dupes", press("j"))).toBe("nextGroup");
    expect(commandFor("dupes", press("k"))).toBe("previousGroup"); // as on every answering screen
    expect(commandFor("dupes", press("m"))).toBe("moveOthers");
    expect(commandFor("dupes", press("D", shift))).toBe("keepAll");
    expect(commandFor("dupes", press("Delete"))).toBe("bin");
    expect(commandFor("dupes", press("n"))).toBe("notDuplicate");
    expect(commandFor("dupes", press("Enter"))).toBe("open");
    expect(commandFor("dupes", press("S", shift))).toBe("similar");
    expect(commandFor("dupes", press("k", shift))).toBeUndefined();
    expect(commandFor("dupes", press("Delete", ctrl))).toBeUndefined();
    expect(commandFor("dupes", press("k", win))).toBeUndefined();
    expect(commandFor("dupes", press("S", { shiftKey: true, ...win }))).toBeUndefined();
  });

  it("the review: Shift+S finds similar, not with the Windows key; the key hints take it", () => {
    expect(commandFor("review", press("S", shift))).toBe("similar");
    expect(commandFor("review", press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(commandFor("review", press("a", win))).toBe("confirm");
  });

  it("the look-alikes: Ctrl+A, Enter without Ctrl, Shift+S, and I with or without Shift", () => {
    expect(commandFor("lookalikes", press("A", { ctrlKey: true, ...win }))).toBe("selectAll");
    expect(commandFor("lookalikes", press("a", { ctrlKey: true, shiftKey: true }))).toBeUndefined();
    for (const held of [{}, shift, alt, { altKey: true, shiftKey: true }, win])
      expect(commandFor("lookalikes", press("Enter", held))).toBe("open");
    expect(commandFor("lookalikes", press("Enter", ctrl))).toBeUndefined();
    expect(commandFor("lookalikes", press("S", shift))).toBe("similar");
    expect(commandFor("lookalikes", press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(commandFor("lookalikes", press("i"))).toBe("why");
    expect(commandFor("lookalikes", press("I", shift))).toBe("why");
    expect(commandFor("lookalikes", press("i", alt))).toBeUndefined();
    expect(commandFor("lookalikes", press("i", win))).toBeUndefined();
  });

  it("find similar: Enter without Ctrl or Alt, Ctrl+A, Shift+S; the Windows key changes nothing", () => {
    expect(commandFor("similar", press("Enter", shift))).toBe("open");
    expect(commandFor("similar", press("Enter", alt))).toBeUndefined();
    expect(commandFor("similar", press("a", { ctrlKey: true, ...win }))).toBe("selectAll");
    expect(commandFor("similar", press("a", { ctrlKey: true, altKey: true }))).toBeUndefined();
    expect(commandFor("similar", press("S", { shiftKey: true, ...win }))).toBe("findAgain");
  });

  it("find similar and the look-alikes: Space and Ctrl+Space pick (board 113, D2), T tags and S puts in favourites (board 112)", () => {
    for (const scope of ["similar", "lookalikes"] as const) {
      expect(commandFor(scope, press(" "))).toBe("toggle");
      expect(commandFor(scope, press(" ", ctrl))).toBe("toggle");
      expect(commandFor(scope, press(" ", alt))).toBeUndefined();
      expect(commandFor(scope, press("t"))).toBe("tags");
      expect(commandFor(scope, press("s"))).toBe("favourite");
      expect(commandFor(scope, press("t", ctrl))).toBeUndefined();
    }
  });

  it("what one part of a screen answers while it has the focus: a tree row, a picture of an import, Review's files, the description cards", () => {
    const held = (shiftKey: boolean, ctrlKey: boolean, metaKey = false) => ({
      shiftKey,
      ctrlKey,
      metaKey,
      altKey: false,
    });
    expect(commandFor("treeRow", { key: "F2", ...held(false, false) })).toBe("rename");
    expect(commandFor("treeRow", { key: "F2", ...held(true, false) })).toBeUndefined();
    expect(commandFor("picture", { key: "S", ...held(true, false) })).toBe("similar");
    expect(commandFor("picture", { key: "s", ...held(false, false) })).toBeUndefined(); // favourites elsewhere (board 41)
    expect(commandFor("picture", { key: "S", ...held(true, true) })).toBeUndefined();
    expect(commandFor("picture", { key: "S", ...held(true, false, true) })).toBeUndefined();
    expect(commandFor("reviewFiles", { key: "a", ...held(false, true) })).toBe("tickAll");
    expect(commandFor("descriptionCards", { key: "a", ...held(false, true) })).toBe("selectAll");
  });

  it("images for a tag: Space ticks, Ctrl+A ticks all, Enter opens, Shift+S finds similar (board 113, D5)", () => {
    expect(commandFor("tagMatch", press(" "))).toBe("tick");
    expect(commandFor("tagMatch", press("A", ctrl))).toBe("tickAll");
    expect(commandFor("tagMatch", press("Enter"))).toBe("open");
    expect(commandFor("tagMatch", press("S", shift))).toBe("similar");
    expect(commandFor("tagMatch", press("S", { shiftKey: true, ...win }))).toBeUndefined();
    expect(commandFor("tagMatch", press("a"))).toBe("confirm");
    expect(commandFor("tagMatch", press("r"))).toBe("reject");
    expect(commandFor("tagMatch", press("r", ctrl))).toBeUndefined();
  });
});

describe("queueCommandFor", () => {
  it("moves between the Queue's sections with Ctrl and Up or Down, and between its list and page with F6", () => {
    expect(commandFor("queue", press("ArrowUp", ctrl))).toBe("section.previous");
    expect(commandFor("queue", press("ArrowDown", ctrl))).toBe("section.next");
    expect(commandFor("queue", press("F6"))).toBe("section.focus");
    expect(commandFor("queue", press("ArrowDown"))).toBeUndefined();
  });
});

describe("the digits on a Czech keyboard, read by the key's place", () => {
  /** A press of the number row's key for a digit, typing what the Czech layout types there. */
  const czech = (digit: number, held: Partial<Omit<KeyPress, "key" | "code">> = {}): KeyPress => {
    const typed = ["é", "+", "ě", "š", "č", "ř", "ž", "ý", "á", "í"][digit] ?? "";
    return press(held.shiftKey === true ? String(digit) : typed, { ...held, code: `Digit${digit}` });
  };

  it("fits and shows actual size in the viewer with 0 and 1", () => {
    expect(commandFor("viewer", czech(1))).toBe("full");
    expect(commandFor("viewer", czech(0))).toBe("fit");
    expect(commandFor("viewer", czech(1, { shiftKey: true }))).toBe("full");
    expect(commandFor("viewer", press("+", { code: "NumpadAdd" }))).toBe("zoomIn");
  });

  it("switches the view with Ctrl and a digit, not the tiles' size", () => {
    expect(commandFor("browser", czech(1, ctrl))).toBe("view.grid");
    expect(commandFor("browser", czech(4, ctrl))).toBe("view.cards");
    expect(commandFor("browser", czech(2, { ctrlKey: true, shiftKey: true }))).toBe("view.list");
  });

  it("opens a pin with Alt and a digit", () => {
    expect(pinNumberFor(czech(3, alt))).toBe(3);
    expect(pinNumberFor(czech(0, alt))).toBeUndefined();
  });

  it("answers a conflict with 1 and 2 in Review", () => {
    expect(commandFor("review", czech(1))).toBe("pickFirst");
    expect(commandFor("review", czech(2))).toBe("pickSecond");
  });

  it("keeps Shift and a digit's key as typed where Shift types something else", () => {
    expect(commandFor("viewer", press("!", { shiftKey: true, code: "Digit1" }))).toBeUndefined();
    expect(commandFor("viewer", press("1", { code: "Digit1" }))).toBe("full");
  });
});

describe("the keyboard help's keys", () => {
  it("opens with ?; F1, Windows' key for help, opens the guide (board 138)", () => {
    expect(commandFor("keysHelp", press("?", { shiftKey: true }))).toBe("toggle");
    expect(commandFor("keysHelp", press("F1"))).toBeUndefined();
  });
});
