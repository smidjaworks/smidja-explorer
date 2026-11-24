// Back, forward and up, the address field, the filter by name and by kind,
// the sort, the view and the way to the settings.

import type { JSX } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { SortKey } from "../api";
import { kindFilters, type KindFilter } from "../filter";
import { canGoBack, canGoForward } from "../history";
import { t } from "../i18n";
import { show as showSettings } from "../settings";
import * as s from "../state";
import { Button, Field, SegmentedControl, type SegmentOption } from "../ui";

const sortKeys: readonly SortKey[] = ["created", "modified", "name", "size"];
const viewModes: readonly s.ViewMode[] = ["grid", "list", "details"];

/** The bar at the top: back, forward and up, the address field, the filter, the sort, the view and the settings. */
export function Toolbar(): JSX.Element {
  return (
    <header class="panel toolbar">
      <History />
      <Address />
      <NameFilter />
      <div class="toolbar__choices">
        <KindFilterControl />
        <Sort />
        <View />
        <Button variant="plain" onClick={showSettings}>
          {t("toolbar.settings")}
        </Button>
      </div>
    </header>
  );
}

/** Back, forward and up. A button that leads nowhere now is mute, as the design draws it. */
function History(): JSX.Element {
  const history = s.history.value;
  const up = Boolean(s.location.value?.dir.parent);
  return (
    <div class="toolbar__nav">
      <Button
        variant="plain"
        icon="arrow-left"
        iconOnly
        muted={!canGoBack(history)}
        aria-label={t("toolbar.back")}
        title={t("toolbar.back")}
        onClick={s.goBack}
      />
      <Button
        variant="plain"
        icon="arrow-right"
        iconOnly
        muted={!canGoForward(history)}
        aria-label={t("toolbar.forward")}
        title={t("toolbar.forward")}
        onClick={s.goForward}
      />
      <Button
        variant="plain"
        icon="arrow-up"
        iconOnly
        muted={!up}
        aria-label={t("toolbar.up")}
        title={t("toolbar.up")}
        onClick={s.goUp}
      />
    </div>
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

/** A part of a name narrows the open folder as it is typed. Ctrl+K puts the cursor here; Escape empties and leaves it. */
function NameFilter(): JSX.Element {
  const box = useRef<HTMLDivElement>(null);
  const asked = s.filterFocus.value;
  useEffect(() => {
    if (asked === 0) return;
    const input = box.current!.querySelector("input");
    input?.focus();
    input?.select();
  }, [asked]);
  const onKeyDown = (e: KeyboardEvent): void => {
    if (e.key !== "Escape") return;
    e.preventDefault();
    if (s.filter.value.text !== "") s.setFilterText("");
    if (e.target instanceof HTMLElement) e.target.blur();
  };
  return (
    <div class="toolbar__filter" ref={box} onKeyDown={onKeyDown}>
      <Field
        search
        aria-label={t("toolbar.filter.label")}
        placeholder={t("toolbar.filter.placeholder")}
        keyHint={t("key.filter")}
        spellcheck={false}
        value={s.filter.value.text}
        onChange={s.setFilterText}
      />
    </div>
  );
}

/** Every kind of file, or one of them. */
function KindFilterControl(): JSX.Element {
  const options = kindFilters.map((kind): SegmentOption<KindFilter> => ({
    value: kind,
    label: t(`filter.kind.${kind}`),
  }));
  return (
    <SegmentedControl
      aria-label={t("toolbar.kind.label")}
      options={options}
      value={s.filter.value.kind}
      onChange={s.setFilterKind}
    />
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

/** Grid, list or details. The open folder keeps the one it is given. */
function View(): JSX.Element {
  const options = viewModes.map((mode): SegmentOption<s.ViewMode> => ({ value: mode, label: t(`view.${mode}`) }));
  return (
    <SegmentedControl
      aria-label={t("toolbar.view.label")}
      options={options}
      value={s.view.value}
      onChange={s.setView}
    />
  );
}
