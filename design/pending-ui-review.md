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
| Worker state's tone | The Queue shows the worker `starting` as `warn` and has no `resting`; the status bar shows both as `idle`. One tone per state (recommended: `idle` for both, as the status bar) | Queue and work page (the worker's card), App page (status bar, board 110) |
| Viewer strip and sequence strip | The viewer's strip and a sequence's strip draw the same thumbnail button twice; one component | Viewer page (the strip), Library and sources (Sequences) |
| `VirtualGrid` | The cursor is told to a screen reader only by a class; with `aria-activedescendant` on the grid the cell under it is announced | Design system note only (not a design-system component) |
