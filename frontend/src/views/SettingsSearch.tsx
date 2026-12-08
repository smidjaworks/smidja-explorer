// The search over the settings' sections (board 176): a field at the top of
// the section list, Ctrl+F to it; while it holds text the list shows the
// settings found, each with its section as the note. A hit opens its
// section, scrolled to the row, the row marked for a moment. The only
// markup written here is layout.

import type { JSX } from "preact";
import { useEffect, useRef } from "preact/hooks";
import { hintOf } from "../commandtext";
import { t } from "../i18n";
import * as sf from "../settingsfind";
import { Field, Heading, SidebarRow } from "../ui";
import { useFocusOn } from "./focusOn";

/** How long a row found stays marked. */
const MARKED_MS = 2000;

/** The field that finds a setting by what it says. */
export function SettingsSearchField(): JSX.Element {
  const box = useFocusOn(sf.focus.value);
  return (
    <div class="settings__search" ref={box}>
      <Field
        search
        aria-label={t("settings.search")}
        placeholder={t("settings.search")}
        keyHint={hintOf("settings", "find") ?? ""}
        value={sf.search.value}
        onChange={(text) => (sf.search.value = text)}
      />
    </div>
  );
}

/** The settings found: how many, then each as a row with its section as the note. */
export function SettingsFound(): JSX.Element {
  const hits = sf.find(sf.search.value);
  return (
    <div class="settings__group">
      <Heading
        level={4}
        title={
          hits.length > 0
            ? t("settings.search.found", { count: hits.length })
            : t("settings.search.none", { search: sf.search.value.trim() })
        }
      />
      {hits.map((hit) => (
        <SidebarRow
          key={`${hit.row.section}:${hit.row.label}`}
          label={hit.label}
          note={hit.note}
          onClick={() => sf.openHit(hit)}
        />
      ))}
    </div>
  );
}

/** Whether an element's text starts with a label. */
const shows = (el: Element, label: string): boolean => el.textContent?.trim().startsWith(label) ?? false;

/** The first child of an element whose text starts with a label. */
const childShowing = (el: Element, label: string): HTMLElement | undefined =>
  [...el.children].find((c): c is HTMLElement => c instanceof HTMLElement && shows(c, label));

/** The element of the section that shows a label: the first whose text starts with it, then down while a child does too. */
function rowOf(root: HTMLElement, label: string): HTMLElement | undefined {
  let found = [...root.querySelectorAll<HTMLElement>("*")].find((el) => shows(el, label));
  for (let inner = found; inner; inner = childShowing(inner, label)) found = inner;
  return found;
}

/** Scrolls the section to the row a hit named and marks it for a moment; the ref goes on the section's box. */
export function useMarkHit(): (el: HTMLDivElement | null) => void {
  const box = useRef<HTMLDivElement | null>(null);
  const label = sf.marking.value;
  useEffect(() => {
    const root = box.current;
    if (label === null || !root) return;
    sf.marking.value = null;
    const row = rowOf(root, label);
    if (!row) return;
    row.scrollIntoView({ block: "center" });
    row.classList.add("settings__hit");
    setTimeout(() => row.classList.remove("settings__hit"), MARKED_MS);
  });
  return (el) => (box.current = el);
}
