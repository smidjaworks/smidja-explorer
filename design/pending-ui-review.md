# Pending design changes from the UI review (refactor/ui-review)

What the review of the UI components found that touches the look and is not
built. The "Done in code" rows are drawn: boards 4, 39, 47, 91, 110, 152 and
the design system (RelationList's static row, Button's `expanded`, ListRow's
`grid`, and the notes of Toast, Menu, Heading and Table). The rows below are
drawn, each with today, the proposal and a recommendation, on board 167 (UI
review: proposals, Components page); they wait for the owner's answer, then
the code and the boards they name.

## Proposed: not built, a board first

| Component or screen | Change | Boards and pages |
| --- | --- | --- |
| `SegmentedControl` | A radio group (`role="radiogroup"`, each choice `role="radio"` with `aria-checked`, one tab stop, arrows move) in place of toggles with `aria-pressed`. The design system's `components.css` keys the chosen look on `aria-pressed=true`, so the stylesheet must key on `aria-checked=true` first | Design system, `SegmentedControl`; every board that uses it |
| `Toast`, `Status` pill | Their action and close buttons are hand-written `button`s; draw them as `Button` (`xs`, plain) as `Banner`, `InlineError` and `JobCard` do, or say in the design system why they differ | Design system, `Toast`, `Status` |
| `ReorderList` and `SidebarRow` | `ReorderList`'s row press redraws `SidebarRow`'s row (icon, tint, label, note, count or alert badge, current or pressed); one row component for both | Design system, `ReorderList`, `SidebarRow` |
| Worker state's tone | The Queue shows the worker `starting` as `warn` and has no `resting`; the status bar shows both as `idle`. One tone per state (recommended: `idle` for both, as the status bar) | Queue and work page (the worker's card), App page (status bar, board 110) |
| Tool tabs' lead | The line under a tool tab's title is drawn three ways: `Heading` children (Look-alikes, History), `p.hint` (Duplicates, Faces) and a `__lead` span (Batches, Descriptions); Descriptions' title is level 1 where the others are 2. One form: the lead as `Heading` children, level 2 | Duplicates and look-alikes, Library and sources, Queue and work pages |
| Heading with buttons at its right | Models, the Queue's failures, a review group and the tagger comparison each wrap `Heading` in a layout of their own to put two or three buttons beside it; `Heading`'s `end` holds one control. A `Heading` end that holds a row of buttons, once, in the design system | Models, Queue and work, Tags and review pages |
| Popover and column widths | Popovers take widths typed in px (400, 392, 380, 360, 320, 260, 620) and tables' columns too (160px, 140px, 72px, 40px...), where tokens exist for some (`column-xs` 160, `column-md` 320, `column-lg` 400, `thumb-xs`). Name the sizes as tokens and use them | Design system tokens; every page with a popover or a table |
| Tick tiles | Review's group tiles and Tag match's tiles are the same tile with a tick over it (`review__tile`, `review__over`); one tile with a tick in the design system (as `FaceCutout` has its `children` control) | Tags and review page (Review, Tag match) |
| Viewer strip and sequence strip | The viewer's strip and a sequence's strip draw the same thumbnail button twice; one component | Viewer page (the strip), Library and sources (Sequences) |
| `VirtualGrid` | The cursor is told to a screen reader only by a class; with `aria-activedescendant` on the grid the cell under it is announced | Design system note only (not a design-system component) |
