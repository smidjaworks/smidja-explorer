# frontend

The Preact UI (Vite). `CLAUDE.md` is a link to this file. Every screen is designed in Claude Design first (the root `AGENTS.md`, Design).

## Where things are

- `src/api/`: the only modules that call Go.
- `src/*.ts`: screen state in small tested modules, one per topic.
  - The open folder: `state.ts` (where the browser is and its list: opening, history, reading again), `boot.ts` (the app's start values and the roots), `rows.ts` (the rows held), `sorting.ts`, `filtering.ts`, `viewmode.ts`, `problem.ts` (the error shown), `shellcalls.ts`; `relisting.ts` is the seam by which sorting and filtering ask `state.ts` to list again, and `tabstate.ts` what a tab keeps of them.
  - `tabs.ts` holds the tabs and imports no screen: a screen registers what its tab does (`tabs.screen`, `tabs.over`), and `tabscreens.ts` loads the screens.
  - `live.ts` is the one list of the modules kept up to date with Go (`live(name, { early, booted, listen, readAgain, after, onThumbs, onTags, onCounts, onSources, onHiding, onNsfw, onMarked })`); `liveparts.ts` loads them, `liveevents.ts` alone listens to the events several follow and tells each in the list's order, and `app.tsx` walks it.
  - Drags: `dragging.ts` (what a drop on a folder does and the label by the pointer), `filedrag.ts` (Explorer's files, relayed by Go), `pagedrag.ts` (a drag inside the page, by the pointer, never the system's: ADR 0022), both sending their events through `dragevents.ts`.
  - `commands.ts` and `commands/`: the one registry of commands (id, scope, label, keys; a scope's module registers what they do with `handle`), which `keymap.ts`, the menus, the toolbar and the key help (`keyhelp.ts`) read. A screen asks `commandFor(scope, event)`, never the key itself (ESLint); what only one part of a screen answers while it has the focus is a small scope of its own (`reviewFiles`, `treeRow`). The design system's components keep their own keys.
  - The rest by name (`selection.ts`, `viewer.ts`, `notice.ts` with `noticetext.ts`, `faceview.ts`, `facecrop.ts`, ...).
- `src/views/`: the screens; they connect the state modules to the components and write only layout.
- `src/ui/`: the design system ported to Preact; `README.md` lists the components.
- `src/i18n/`: the message catalogue (`en.ts`, `t()`, `format.ts`); `README.md` has the rules.

No import cycles: ESLint's `import-x/no-cycle` holds it.

## UI code

- **Preact components are strictly typed.** Every component has a named, exported props type (`ButtonProps`), an `interface`, with each prop typed exactly: unions of literals for variants, typed callbacks (`onSelect: (id: number) => void`), `ComponentChildren` for children, `readonly` arrays for lists. A component over a list is generic over its item type (`VirtualGrid<T>`). Props are destructured in the signature with their defaults (`{ variant = "count", children }: BadgeProps`); a prop whose name is not an identifier is renamed there (`"aria-label": ariaLabel`). Every component has an explicit return type, `JSX.Element` from `preact` (`| null` when it can draw nothing), and a one-line doc comment saying what it is. Only a component that hands all its props on to a part of itself takes `props`, destructuring what it reads in its first statement (`Field`, `GridTile`).
- No `any`, no `as` casts to get past the checker, no `// @ts-ignore` (`// @ts-expect-error` only in a test of types), no non-null `!` except on a ref read inside an effect. A value of unknown shape is `unknown` and narrowed before use. Signals, hooks and handlers carry explicit types where not inferred exactly.
- `strict` stays on in `tsconfig.json`; the type check and ESLint (`eslint.config.js`: the typing rules, the rules of hooks, and the size limits of the root guide for every function and component outside the tests) are part of `wails3 task lint`.
- A `ui/` component with behaviour (keyboard, selection, windowing) gets a test beside it (`Name.test.tsx`, Vitest) in the same change.
- The tests load happy-dom and the testing library as one file each (`scripts/testbundles.mjs`, kept in `node_modules/.cache`), since every test file loads them again. **The type check takes seconds**; when it takes minutes, one line of a test is the cause (`tsc --generateTrace` names it): a call over the union of every API call's type (`Object.values(spies).forEach((s) => s.mockClear())`), or `t` with a key the catalogue does not have.
- **No interface text in components or views.** Every string the app writes is in `src/i18n`, read with `t(key, values)`; `ui/` components take labels through props. Whole sentences with named values, never joined pieces; counts through plural forms; dates, numbers and sizes through the one formatting module. Go and the worker send codes and data, not sentences ([ADR 0030](../docs/adr/0030-interface-languages.md)).
- **A text that names a thing of Windows's** (Windows, Explorer, the recycle bin, `C:\`, an `.exe`, WebView2, This PC) gets its Linux text in the same change, in `src/i18n/linux/en.ts` and `linux/cs.ts` under the same key: the whole sentence again, said the Linux way (the file manager, the trash, `/home/you/Pictures`, the system), with the same values and plural forms. `t` picks it by the system Go names at boot; nothing else changes. `src/i18n/linux.test.ts` fails on a text without one; a text that only Windows ever shows goes in its list with the reason instead.
- UI code uses the design system's tokens and components, no values typed into a stylesheet.

```tsx
import type { ComponentChildren, JSX } from "preact";
/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children }: BadgeProps): JSX.Element {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
```
