// Places, up, the address field and the sort.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { SortKey } from "../api";
import { t } from "../i18n";
import * as s from "../state";
import { Button, Field, SegmentedControl, type SegmentOption } from "../ui";

const sortKeys: readonly SortKey[] = ["created", "modified", "name", "size"];

/** The bar at the top: places, up, the address field and the sort. */
export function Toolbar(): JSX.Element {
  const open = s.location.value !== null;
  return (
    <header class="panel toolbar">
      <div class="toolbar__nav">
        <Button variant="plain" disabled={!open} onClick={s.goHome}>
          {t("toolbar.places")}
        </Button>
        <Button
          variant="plain"
          icon="arrow-up"
          iconOnly
          disabled={!open}
          aria-label={t("toolbar.up")}
          onClick={s.goUp}
        />
      </div>
      <Address />
      <Sort />
    </header>
  );
}

/** A typed path; Enter opens it. It shows the open folder's path until edited. */
function Address(): JSX.Element {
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
        aria-label={t("toolbar.address.label")}
        placeholder={t("toolbar.address.placeholder")}
        spellcheck={false}
        value={text}
        onChange={setText}
      />
    </form>
  );
}

/** Choosing the key that is already chosen turns the order around; the arrow shows which way. */
function Sort(): JSX.Element {
  const chosen = s.ascending.value ? "sort.ascending" : "sort.descending";
  const options = sortKeys.map((key): SegmentOption<SortKey> => {
    const name = t(`sort.${key}`);
    return { value: key, label: key === s.sort.value ? t(chosen, { name }) : name };
  });
  return (
    <SegmentedControl
      aria-label={t("toolbar.sort.label")}
      options={options}
      value={s.sort.value}
      onChange={s.setSort}
    />
  );
}
