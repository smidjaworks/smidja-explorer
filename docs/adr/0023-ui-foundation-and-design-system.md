# 0023: The UI is built from the Atelier Paper design system

Status: Accepted (2026-11-23). The owner chose the Atelier direction and the Paper palette, and asked for a design system and components. How the system is carried into the app is a proposal.

## Context

Six directions and six palettes were drawn; the owner chose "Atelier" in "Paper". A design system was then made with tokens for two themes and coded components, and the screens were rebuilt from those components. The design system and the screens live outside the repository, as two published design documents linked from the [plan](../plan.md#ui-design). The app is Preact 11; the design system's components are React 18.

## Decision

### What the look is

- A grey ground carrying white rounded panels with an 8 pixel gap. No borders or shadows on panels.
- No hue in the chrome. Emphasis is a black fill; the images are the only colour.
- Three steps of depth: panel, raised (fields and wells), chip (tags and the selected item).
- 13 pixel text, 32 pixel controls and rows. Geist for text, Geist Mono for counts and key hints.
- Warning, success and failure colour a word or a dot and never stand alone.

### Two themes, one set of names

Paper (light) is the default; Graphite (dark) has the same token names with other values. The app follows the Windows setting unless the owner picks one in settings. Components never name a colour directly, only a token.

### What is carried into the repository

| Part | How |
|---|---|
| Tokens | Copied as `tokens.json`; a small build step writes them as CSS variables for both themes. The repository copy is what the app builds from |
| Stylesheet | The design system's component stylesheet, copied unchanged |
| Components | Ported to Preact by hand, one file each, same names, same props, same class names, so the stylesheet applies without change |
| Fonts | Geist and Geist Mono shipped inside the app as font files, with their licence in the notices. The app never loads a font from the network |
| Icons | The design system's stroke icons, as one module |

The components are ported, not imported through a React compatibility layer: a few dozen small components are cheaper to own than a compatibility dependency is to carry, and the app stays on plain Preact and signals ([0002](0002-go-wails-preact.md)).

### Rules for UI code

- Use a component wherever one exists. Screen layout is the only hand-written markup.
- A new control is added to the design system first, with its rules, then ported.
- Sizes are the component sizes. A screen does not make a field 34 pixels tall because it looks better there.
- Every state in the plan's states table has a drawn design before it is built.

### Keeping design and code in step

The design system is the source for tokens and component rules. A change starts there and is copied into the repository; the copy records the design system version it came from. The app does not fetch anything from the design documents at build time or at run time.

## Consequences

- Phase 1a starts with the UI foundation: tokens, themes, fonts and the ported components, before any screen.
- A screen can be tested against the fake API with real components and no Go code, in the unit tests ([0019](0019-ui-to-app-communication.md), amended 2026-11-25).
- Two copies of the components exist, React in the design system and Preact in the app. They can drift; the shared stylesheet and class names keep the drift visible.
- Screen-reader support is still not planned, but the components carry roles and labels, so it is not ruled out.
