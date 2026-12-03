# 0060: Selecting several items

Status: Accepted (the owner, 2026-12-03, boards 107 to 109 with every recommendation). Built on branch `feat/multi-select`.

## Context

The owner asked that every screen that holds a list picks several items the same way, and that what each screen does is listed (plan, 2026-12-03). The browse grid had the full set of keys; Duplicates answered one copy at a time, the Queue's tables picked one row, Review's Shift+click did nothing on the files. Batches and the file log are left out at the owner's word.

## Decision

### 1. Two kinds of list, one rule each

- **A selection** (the browse grid, Duplicates' copies, every Table that picks, the look-alikes, Find similar): what is picked is replaced. A click picks the item alone, Ctrl and a click (or Ctrl+Space) adds or takes one out, Shift and a click picks the run from the anchor and nothing else, Ctrl+A picks every item, Escape picks none and the keys stay where they are. It is `selection.ts` over positions in the list's order, or, in a Table, the rows the Table hands over through `onChoose`, `onPick` and `onClear`.
- **Ticks** (Review's files, Images for a tag): what is ticked is the owner's answer being made, and some start ticked. Shift and a click, or Shift with the keys, give every item of the run the anchor's state and leave the rest as they are (`reviewTicks.run`); the anchor is the item ticked or unticked last by a click on its box, Ctrl and a click or Space, and a run does not move it. Ctrl+A ticks every item; Escape unticks nothing in Review (board 109, D4).

### 2. Common to both

- A run follows the list's order, across the end of a row, not a rectangle.
- The positions belong to one list in one order: sorting, another filter or another group unpicks; an answer leaves nothing picked.
- Escape on a tab that picks: the first unpicks, the next goes back (`unpickOrClose`, `views/takesKeys.ts`; a Table's `onClear`).
- The SelectionBar shows from two items where a click picks one (Duplicates, the Queue, Descriptions), so it never repeats the item's own buttons; from one where a click does not pick (the browse grid, Images for a tag). Its Clear is `size="sm" variant="primary"`. A button that cannot act on what is picked stays, greyed, its reason as its tooltip.
- A right click on a picked item acts on every picked item; on another it picks that one alone first.
- A bulk change of the owner's data is one step of undo with one toast; a move to the recycle bin is asked first and goes only through `Files.Trash` ([0033](0033-deleting-is-an-option-with-guards.md)).

### 3. What each screen does

| Screen | Built on | Click | Ctrl and a click | Shift and a click | Arrows; with Shift; with Ctrl | Space; Ctrl+Space | Ctrl+A | Escape | Bar |
|---|---|---|---|---|---|---|---|---|---|
| Browse grid, list and details (search results and collections too) | `selection.ts`, `actions.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; Ctrl+Up and Down step the date group | toggles; not handled | every item | a pending cut first, else picks none; never closes | from 1 |
| Images for a tag (board 27) | ticks, `tagmatch.ts` | toggles | toggles | run takes the anchor's state (D7) | none (no cursor) | not handled | not handled | unpicks, then closes | from 1 |
| Review's files (boards 4, 109) | ticks, `review.ts`, `reviewTicks.ts` | cursor only | ticks or unticks, the anchor | run takes the anchor's state | cursor; ticks as it goes; not handled | ticks; not handled | ticks every file, focus in the files | unticks nothing; unpicks the new names picked, then closes | none: Confirm and Reject count the ticks |
| Review's new names | Table, `review.picked` | the name alone | adds or takes out | run | choose; run; focus only | choose; toggles | every name | as above | the panel of names picked, from 2 |
| Duplicates' copies (board 107) | `selection.ts`, `duplicates.ts` | alone | adds or takes out | run, replaces | alone; stretch; keys only (Up and Down a row of cards) | toggles; toggles | every copy | unpicks, then closes | from 2 |
| Duplicates' groups | Table, chooses one | the group | the group | the group | choose; choose; focus only | choose | the copies' Ctrl+A | as above | none |
| The Queue's Could not be processed and Processed files (board 108) | Table, `queuepicks.ts` | the row alone | adds or takes out | run | choose; run; focus only | choose; toggles | every row listed | unpicks (with the focus in a row) | from 2 |
| Descriptions (board 96) | Table, `descriptionsview.ts` | the row alone | adds or takes out | run | choose; run; focus only | choose; toggles | the rows read so far | unpicks, then closes | from 2 |
| Tag manager | Table, `tagpicks.ts` | the tag alone | adds or takes out | run | choose; run; focus only | choose; toggles | every tag | unpicks, then closes | the panel of tags picked, from 2 |
| Look-alike groups | `selection.ts`, `lookalikes.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; not handled | not handled | every file | unpicks, then closes | none; the menu |
| Find similar and Palette like | `selection.ts`, `similar.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; not handled | not handled | every file | unpicks, then closes | none; the menu |
| Missing | Table, `missing.ts` | alone | adds or takes out | run | alone; run; focus only | alone; toggles | every row | unpicks its own rows | always |

### 4. Not yet alike

Left for the owner, each needing a board or a decision:

- Plain arrows move only the cursor in the browse grid, the look-alikes, Find similar and Review's files, but pick the item alone in Duplicates and every Table (as Windows Explorer and board 107 have it).
- Space alone toggles in the browse grid and Duplicates, and chooses alone in a Table; Ctrl+Space is not handled in the grids of files.
- Ctrl and the arrows move the keys only in Duplicates and the Tables, and are not handled in the other grids.
- The look-alikes and Find similar have no SelectionBar; the tag manager and Review's new names show a panel instead of one.
- Images for a tag has no cursor, no Ctrl+A, and a plain click toggles; its clear button reads "Pick none" in the plain variant.
- Descriptions' Ctrl+A picks only the rows read so far.
- The Queue has no tab-level Escape, so Escape with nothing picked does nothing there.
- The bar's summary is "N of total" on Duplicates, the Queue and Missing, a count elsewhere.

## Consequences

- One pattern per kind of list: a new list picks as a selection unless its items start ticked.
- Shift and a click means two things by design: a selection replaces, ticks keep what is outside the run.
- The list above is kept in step with the code; a screen that changes how it picks changes its row.
