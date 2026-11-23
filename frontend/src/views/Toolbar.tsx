// Places, up, the address field and the sort.

import { useEffect, useState } from "preact/hooks";
import type { SortKey } from "../api";
import * as s from "../state";
import { Button, Field, SegmentedControl, type SegmentOption } from "../ui";

const sorts: readonly SegmentOption<SortKey>[] = [
  { value: "created", label: "Added" },
  { value: "modified", label: "Changed" },
  { value: "name", label: "Name" },
  { value: "size", label: "Size" },
];

export function Toolbar() {
  const open = s.location.value !== null;
  return (
    <header class="panel toolbar">
      <div class="toolbar__nav">
        <Button variant="plain" disabled={!open} onClick={s.goHome}>
          Places
        </Button>
        <Button variant="plain" icon="arrow-up" iconOnly disabled={!open} aria-label="Up one folder" onClick={s.goUp} />
      </div>
      <Address />
      <Sort />
    </header>
  );
}

/** A typed path; Enter opens it. It shows the open folder's path until edited. */
function Address() {
  const loc = s.location.value;
  const [text, setText] = useState<string>("");
  useEffect(() => setText(loc ? loc.dir.path : ""), [loc]);
  const submit = (e: SubmitEvent): void => {
    e.preventDefault();
    if (text.trim()) void s.openPath(text);
  };
  return (
    <form class="toolbar__address" onSubmit={submit}>
      <Field
        rounded
        aria-label="Folder path"
        placeholder="Type a folder path and press Enter"
        spellcheck={false}
        value={text}
        onChange={setText}
      />
    </form>
  );
}

/** Choosing the key that is already chosen turns the order around; the arrow shows which way. */
function Sort() {
  const arrow = s.ascending.value ? "↑" : "↓";
  const options = sorts.map((o) => (o.value === s.sort.value ? { ...o, label: `${o.label} ${arrow}` } : o));
  return <SegmentedControl aria-label="Sort by" options={options} value={s.sort.value} onChange={s.setSort} />;
}
