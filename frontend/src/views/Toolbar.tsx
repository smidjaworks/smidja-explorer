// Back, forward and up, the address field, the sort, the view and the way to the settings.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { SortKey } from "../api";
import { canGoBack, canGoForward } from "../history";
import { t } from "../i18n";
import { show as showSettings } from "../settings";
import * as s from "../state";
import { Button, Field, SegmentedControl, type SegmentOption } from "../ui";

const sortKeys: readonly SortKey[] = ["created", "modified", "name", "size"];
const viewModes: readonly s.ViewMode[] = ["grid", "list", "details"];

/** The bar at the top: back, forward and up, the address field, the sort, the view and the settings. */
export function Toolbar(): JSX.Element {
  return (
    <header class="panel toolbar">
      <History />
      <Address />
      <Sort />
      <View />
      <Button variant="plain" onClick={showSettings}>
        {t("toolbar.settings")}
      </Button>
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
