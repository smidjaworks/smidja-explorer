// The base browser: places, an address bar, folders and a grid. It has none
// of the designed screens yet; those arrive with the design system port.

import { useEffect, useState } from "preact/hooks";
import type { DirNode, SortKey } from "./api";
import { Grid } from "./grid";
import * as s from "./state";

export { start } from "./state";

const workerText: Record<string, string> = {
  starting: "Worker starting",
  ready: "Worker ready",
  restarting: "Worker restarting",
  failed: "Worker not running",
};

const sorts: [SortKey, string][] = [
  ["created", "Added"],
  ["modified", "Changed"],
  ["name", "Name"],
  ["size", "Size"],
];

export function App() {
  const loc = s.location.value;
  return (
    <div class="window">
      <AddressBar />
      {s.problem.value ? <div class="problem">{s.problem.value}</div> : null}
      {loc ? <Folder /> : <Places />}
      <footer class="status">
        <span>{loc ? `${s.ids.value.length.toLocaleString()} files` : ""}</span>
        <span class="mute">
          {s.worker.value ? (workerText[s.worker.value.state] ?? s.worker.value.state) : ""}
          {s.info.value ? ` · ${s.info.value.appVersion}` : ""}
        </span>
      </footer>
    </div>
  );
}

function AddressBar() {
  const loc = s.location.value;
  const [text, setText] = useState("");
  useEffect(() => setText(loc ? loc.dir.path : ""), [loc]);
  return (
    <header class="bar">
      <button onClick={s.goHome} disabled={!loc} title="Places">
        Places
      </button>
      <button onClick={s.goUp} disabled={!loc} title="Up one folder">
        Up
      </button>
      <form
        class="address"
        onSubmit={(e) => {
          e.preventDefault();
          if (text.trim()) void s.openPath(text);
        }}
      >
        <input
          value={text}
          onInput={(e) => setText(e.currentTarget.value)}
          placeholder="Type a folder path and press Enter"
          spellcheck={false}
        />
      </form>
      <div class="sorts">
        {sorts.map(([key, label]) => (
          <button key={key} class={s.sort.value === key ? "on" : ""} onClick={() => s.setSort(key)}>
            {label}
            {s.sort.value === key ? (s.ascending.value ? " ↑" : " ↓") : ""}
          </button>
        ))}
      </div>
    </header>
  );
}

function Places() {
  const p = s.places.value;
  if (!p) return <main class="places mute">Loading…</main>;
  return (
    <main class="places">
      <PlaceList title="Folders" dirs={p.known ?? []} />
      <PlaceList title="Drives" dirs={p.drives ?? []} />
    </main>
  );
}

function PlaceList({ title, dirs }: { title: string; dirs: DirNode[] }) {
  if (dirs.length === 0) return null;
  return (
    <section>
      <h2>{title}</h2>
      <div class="folders">
        {dirs.map((d) => (
          <button key={d.id} class="folder" onClick={() => void s.openDir(d.id)} title={d.path}>
            {d.name}
          </button>
        ))}
      </div>
    </section>
  );
}

function Folder() {
  const loc = s.location.value!;
  const dirs = loc.dirs ?? [];
  return (
    <main class="folder-view">
      <nav class="crumbs">
        {(loc.crumbs ?? []).map((c, i, all) => (
          <span key={c.id}>
            <button class="crumb" onClick={() => void s.openDir(c.id)} disabled={i === all.length - 1}>
              {c.name}
            </button>
            {i < all.length - 1 ? <span class="mute"> › </span> : null}
          </span>
        ))}
      </nav>
      {dirs.length > 0 ? (
        <div class="folders">
          {dirs.map((d) => (
            <button key={d.id} class="folder" onClick={() => void s.openDir(d.id)} title={d.path}>
              {d.name}
            </button>
          ))}
        </div>
      ) : null}
      {s.ids.value.length === 0 && !s.busy.value ? (
        <p class="mute empty">{dirs.length > 0 ? "No files here, only folders." : "This folder is empty."}</p>
      ) : (
        <Grid />
      )}
    </main>
  );
}
