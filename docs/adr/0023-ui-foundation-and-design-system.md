# 0023: The UI is built from the Atelier Paper design system

Status: Accepted. The look is the owner's choice; how the system is carried into the app is a proposal.

## Context

The owner chose the "Atelier" direction in the "Paper" palette. A design system with tokens for two themes and coded components was made, and the screens rebuilt from it. Both live outside the repository as published design documents linked from [AGENTS.md](../../AGENTS.md#design) and [design/README.md](../../design/README.md). The app is Preact 11; the design system's components are React 18.

## Decision

### The look

- A grey ground carrying white rounded panels with an 8 pixel gap; no borders or shadows on panels.
- No hue in the chrome. Emphasis is a black fill; the images are the only colour.
- Three steps of depth: panel, raised (fields and wells), chip (tags and the selected item).
- 13 pixel text, 32 pixel controls and rows. Geist for text, Geist Mono for counts and key hints.
- Warning, success and failure colour a word or a dot and never stand alone.

### Two themes, one set of names

Paper (light) is the default; Graphite (dark) has the same token names with other values. The app follows the Windows setting unless the owner picks one. Components name only tokens, never a colour.

### What is carried into the repository

| Part       | How                                                                                                                                 |
|------------|-------------------------------------------------------------------------------------------------------------------------------------|
| Tokens     | Copied as `tokens.json`; a build step writes them as CSS variables for both themes. The repository copy is what the app builds from |
| Stylesheet | The design system's component stylesheet, copied unchanged                                                                          |
| Components | Ported to Preact by hand, one file each, same names, props and class names, so the stylesheet applies unchanged                     |
| Fonts      | Geist and Geist Mono shipped as font files, licence in the notices. No font is loaded from the network                              |
| Icons      | The design system's stroke icons, as one module                                                                                     |

Porting a few dozen small components beats a React compatibility layer and keeps plain Preact and signals ([0002](0002-go-wails-preact.md)).

### Rules for UI code

- Use a component wherever one exists; screen layout is the only hand-written markup.
- A new control is added to the design system first, then ported.
- Sizes are the component sizes.
- Every state in the plan's states table has a drawn design before it is built.

### One pattern, one component

The same thing looks and behaves the same everywhere. Where the system had two components for one pattern, one is kept and the other is merged into it. The merged names are gone: `SectionLabel`, `GroupHeader` and `StatusPill` were removed from the system, the app and every board once the screens were moved off them (2026-12-02).

| Pattern                                 | Kept                                 | Merged into it                                                                                  | How                                                                                                                                                                                                                                                                                     |
|-----------------------------------------|--------------------------------------|-------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| A heading                               | `Heading`, four levels               | `SectionLabel` (level 3), `GroupHeader` (level 4), raw `section-label` spans and `h2`s in views | Level 1: a tab's page title, 20 px. Level 2: what a panel shows, 15 px, with meta, count and a line under it. Level 3: the label over a group of a sidebar or a panel, 12 px in `mute`. Level 4: the header over a group of items, with a count and a line under it, sticky or a button |
| Folding a section                       | The fold of `Heading`                | `SectionLabel`'s own fold button; `Disclosure` is now a folding `Heading` plus its body         | At every level the chevron and the title are one button with `aria-expanded`. A screen that draws the group itself uses the folding heading alone                                                                                                                                       |
| A state                                 | `Status`                             | `StatusPill` (`shape: 'pill'`)                                                                  | A dot, or an icon, in the tone and a word; an optional detail and one small button. The pill is the window's one summary of background work. A `Badge` only counts or names a key; it never shows a state                                                                               |
| Something that floats and is not a menu | `Popover` (new)                      | `views/Popover.tsx`                                                                             | A panel with the menu's shadow, a title and close button, a footer; Escape or a press outside closes it; its keys stay in it                                                                                                                                                            |
| A menu opened from a button             | `MenuButton` (new)                   | `Picker` + `Menu` opened by hand                                                                | With a value it looks like a Picker, without like a Button or an icon button. `Picker` stays as the look of a button that opens something else                                                                                                                                          |
| A toast                                 | `Toast` inside one `ToastHost` (new) | The app's two hosts, `Notice` and the export's toast                                            | Bottom centre, at most three, newest at the bottom. A toast has at most two actions, Undo first, and a close button; a failure keeps its toast                                                                                                                                          |

Two components were added for design round A: `MediumBadge` (Photo, Art, AI-generated, Screenshot; filled when confirmed, dashed when suggested; a `GridTile` shows it top right through its `medium` prop) and `SourceChip` (where a suggestion came from: the source in words, the model or format, its own score; never filled or dashed, so it never reads as a tag). Design round B added `JobCard` (one kind of background work on the Queue: its name, its state as a Status, a count and a bar, what it does now, at most three small buttons; paused by the owner and failed carry a 3px bar at the left) and a `tone` on `ListRow` (a row that must stand out, such as a failed entry of the file log, and a tone per cell for a result in words). Design round 4d added `action` on `GridTile` (the Find similar button left of the corner control, shown on hover and focus only) and the icon `find-similar`. Later rounds added more; the system now has 53 components and 56 icons, listed in [frontend/src/ui/README.md](../../frontend/src/ui/README.md).

### Keeping design and code in step

The design system is the source; a change starts there and is copied in, recording the version it came from. Nothing is fetched from the design documents at build or run time.

## Consequences

- A screen can be tested against the fake API with real components and no Go code ([0019](0019-ui-to-app-communication.md)).
- React and Preact copies of the components can drift; the shared stylesheet and class names keep drift visible.
- Screen-reader support is not planned, but components carry roles and labels.
