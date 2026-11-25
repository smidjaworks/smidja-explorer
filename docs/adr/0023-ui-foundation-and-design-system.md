# 0023: The UI is built from the Atelier Paper design system

Status: Accepted. The look is the owner's choice; how the system is carried into the app is a proposal.

## Context

The owner chose the "Atelier" direction in the "Paper" palette. A design system with tokens for two themes and coded components was made, and the screens rebuilt from it. Both live outside the repository as published design documents linked from the [plan](../plan.md#ui-design). The app is Preact 11; the design system's components are React 18.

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

| Part | How |
|---|---|
| Tokens | Copied as `tokens.json`; a build step writes them as CSS variables for both themes. The repository copy is what the app builds from |
| Stylesheet | The design system's component stylesheet, copied unchanged |
| Components | Ported to Preact by hand, one file each, same names, props and class names, so the stylesheet applies unchanged |
| Fonts | Geist and Geist Mono shipped as font files, licence in the notices. No font is loaded from the network |
| Icons | The design system's stroke icons, as one module |

Porting a few dozen small components beats a React compatibility layer and keeps plain Preact and signals ([0002](0002-go-wails-preact.md)).

### Rules for UI code

- Use a component wherever one exists; screen layout is the only hand-written markup.
- A new control is added to the design system first, then ported.
- Sizes are the component sizes.
- Every state in the plan's states table has a drawn design before it is built.

### Keeping design and code in step

The design system is the source; a change starts there and is copied in, recording the version it came from. Nothing is fetched from the design documents at build or run time.

## Consequences

- A screen can be tested against the fake API with real components and no Go code ([0019](0019-ui-to-app-communication.md)).
- React and Preact copies of the components can drift; the shared stylesheet and class names keep drift visible.
- Screen-reader support is not planned, but components carry roles and labels.
