# 0060: Selecting several items

Status: Accepted (the owner, 2026-12-03, boards 107 to 109 with every recommendation; 2026-12-04, boards 112 and 113 with every recommendation).

## Context

The owner asked that every screen that holds a list picks several items the same way, and that what each screen does is listed. Batches and the file log are left out at the owner's word.

## Decision

### 1. Two kinds of list, one rule each

- **A selection** (the browse grid, Duplicates' copies, every Table that picks, the look-alikes, Find similar): what is picked is replaced. A click picks the item alone, Ctrl and a click (or Ctrl+Space) adds or takes one out, Shift and a click picks the run from the anchor and nothing else, Ctrl+A picks every item, Escape picks none and the keys stay where they are. It is `selection.ts` over positions in the list's order, or, in a Table, the rows the Table hands over through `onChoose`, `onPick` and `onClear`.
- **Ticks** (Review's files, Images for a tag, People's faces): what is ticked is the owner's answer being made, and some start ticked. Shift and a click, or Shift with the keys, give every item of the run the anchor's state and leave the rest as they are (`reviewTicks.run`); the anchor is the item ticked or unticked last by a click on its box, Ctrl and a click or Space, and a run does not move it. Ctrl+A ticks every item; Escape unticks nothing in Review (board 109, D4).

### 2. Common to both

- A run follows the list's order, across the end of a row, not a rectangle.
- The positions belong to one list in one order: sorting, another filter or another group unpicks; an answer leaves nothing picked.
- Escape on a tab that picks: the first unpicks, wherever the focus is in the tab, the next goes back (`unpickOrClose`, `views/takesKeys.ts`; a Table's `onClear`).
- **Where a click also shows the item** beside the list (a Table's row and its details, a copy's card on Duplicates), the plain arrows choose the item alone, Ctrl and an arrow moves only the focus, Space chooses and Ctrl+Space adds or takes out, and the SelectionBar shows from two items, so it never repeats the item's own buttons. **In a grid of files** (the browse grid, Find similar, Palette like, the look-alikes) the arrows, alone or with Ctrl, move only the cursor (in the browse grid Ctrl+Up and Ctrl+Down step the date groups while they show), Space and Ctrl+Space add or take out the file under it, and the bar shows from one (board 113, D1 to D3); picking with every arrow there would show and hide the bar at each step.
- A grid of files picked has one bar, the browse grid's (`FilesBar`, `views/SelectionActions.tsx`): Tags, Find similar, Add to favourites, Add to a collection, Mark as NSFW, Suggest tags while it is offered, Describe now while a description model is in use, Write metadata files…, Copy path, Show in Explorer for one, the screen's own buttons, Clear; the same buttons in the same order on every screen of files (board 112). The browse grid alone adds Copy to…, Move to… and Move to the recycle bin at the front (board 169), Compare after Tags (board 220), and after Add to a collection the sequence's buttons (boards 117, 127, 128) and Group as one file or Ungroup (board 257). The picture menu on picked files has, after its first lines (board 71), Tags (T), Add to favourites (S), Add to a collection and Mark as NSFW (Shift+N) (`views/fileLines.ts`); T opens the tag editor of board 24 on the picked, and the results, the picked and the scroll stay while tagging.
- Picked tags and new names keep a panel beside the Table, where a merge has room for its names and the one to keep; its words are the bar's (board 113, D4).
- The summary is "N of total selected" on every bar and panel, with the list's noun where it has one ("3 of 6 copies selected"); Review's files keep "ticked". The clear button is Clear, `size="sm"`, last: `variant="plain"` in the files' bar (board 169), `variant="primary"` in the other bars; in the panels beside a Table that picks tags or names (the tag manager's, Review's new names') the panel's own action, Merge or Create, stays the primary button and Clear is quiet, still last. A button that cannot act on what is picked stays, greyed, its reason as its tooltip (board 113, D8).
- A right click on a picked item acts on every picked item; on another it picks that one alone first.
- A bulk change of the owner's data is one step of undo with one toast; a move to the recycle bin is asked first and goes only through `Files.Trash` ([0033](0033-deleting-is-an-option-with-guards.md)).

### 3. What each screen does

| Screen | Built on | Click | Ctrl and a click | Shift and a click | Arrows; with Shift; with Ctrl | Space; Ctrl+Space | Ctrl+A | Escape | Bar |
|---|---|---|---|---|---|---|---|---|---|
| Browse grid, list and details (search results and collections too) | `selection.ts`, `actions.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; as the arrow, but Ctrl+Up and Down step the date group | toggles; toggles | every item | a pending cut first, else picks none; never closes | from 1, `FilesBar` |
| Images for a tag (board 27) | ticks, `tagmatch.ts` | toggles | toggles | run takes the anchor's state (D7) | cursor; ticks as it goes; as the arrow | ticks; not handled | ticks every image | unticks, then closes | from 1; Find similar (Find images like these from two), Confirm N ticked, Reject N ticked (board 134), Clear |
| Review's files (boards 4, 109) | ticks, `review.ts`, `reviewTicks.ts` | cursor only | ticks or unticks, the anchor | run takes the anchor's state | cursor; ticks as it goes; as the arrow | ticks; not handled | ticks every file, focus in the files | unticks nothing; unpicks the new names picked, then closes | none: Confirm and Reject count the ticks |
| Review's new names | Table, `review.picked` | the name alone | adds or takes out | run | choose; run; focus only | choose; toggles | every name | as above | the panel of names selected, from 2, Clear last |
| People's faces (board 163) | ticks, `faceparts.ts` | cursor only | ticks or unticks, the anchor | run takes the anchor's state, inside its part | cursor; ticks as it goes; not handled | ticks; not handled | ticks every face shown of the part under the cursor | unticks nothing; shuts the name field, unpicks the groups, then closes | none: the part's buttons count the ticks |
| People's groups to name (board 163) | Table, `faceview.ts` | shows the group, picks none | adds or takes out, two at most | as a click | choose; choose; focus only | choose; toggles | the faces' Ctrl+A | unpicks, then closes | from 1; Not the same person (greyed but at two), Clear |
| Duplicates' copies (board 107) | `selection.ts`, `duplicates.ts` | alone | adds or takes out | run, replaces | alone; stretch; keys only (Up and Down a row of cards) | toggles; toggles | every copy | unpicks, then closes | from 2 |
| Duplicates' groups | Table, chooses one | the group | the group | the group | choose; choose; focus only | choose | the copies' Ctrl+A | as above | none |
| The Queue's Could not be processed and Processed files (board 108) | Table, `queuepicks.ts` | the row alone | adds or takes out | run | choose; run; focus only | choose; toggles | every row listed | unpicks in either list wherever the focus is in the tab, then closes | from 2 |
| Descriptions (boards 96 and 239) | Table or Cards, one selection, `descriptionsview.ts` | the picture alone | adds or takes out | run | choose; run; focus only | choose; toggles | every row the filter matches, Go handing back their IDs (`DescriptionsService.Files`) | unpicks, then closes | from 2 |
| Tag manager | Table, `tagpicks.ts` | the tag alone | adds or takes out | run | choose; run; focus only | choose; toggles | every tag | unpicks, then closes | the panel of tags selected, from 2, Clear last |
| Look-alike groups | `selection.ts`, `lookalikes.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; as the arrow | toggles; toggles | every file | unpicks, then closes | from 1, `FilesBar` with Take these N out of the group (one step of undo, greyed while the named file is picked); the menu |
| Find similar and Palette like | `selection.ts`, `similar.ts` | alone | adds or takes out | run, replaces | cursor only; stretch; as the arrow | toggles; toggles | every file | unpicks, then closes | from 1, `FilesBar`; the menu |
| Missing | Table, `missing.ts` | alone | adds or takes out | run | alone; run; focus only | alone; toggles | every row | unpicks its own rows | always |

The keyboard help (board 13) lists the keys by kind of list.

## Consequences

- One pattern per kind of list: a new list picks as a selection unless its items start ticked.
- Shift and a click means two things by design: a selection replaces, ticks keep what is outside the run.
- The list above is kept in step with the code; a screen that changes how it picks changes its row.
