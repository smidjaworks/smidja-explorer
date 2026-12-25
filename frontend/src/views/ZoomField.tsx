// The zoom field of the viewer's bar (board 35): it says the zoom, takes a
// typed percentage, and while it has the focus offers Fit, Fill, 100% and
// some steps in a list under it. For a picture shown from the file's
// embedded preview, its tooltip says the zoom is of the preview (board 81).

import type { JSX } from "preact";
import { useRef, useState } from "preact/hooks";
import { t } from "../i18n";
import { hintOf } from "../commandtext";
import { Field, Floating, Menu, type MenuEntry } from "../ui";
import { BY_EXTENSION, isStandIn } from "../standin";
import * as v from "../viewer";
import * as vz from "../viewzoom";
import { percentOf } from "../zoom";
import { useFoot } from "./fieldFoot";
import { takeFocusSelected } from "../ui/focus";
import { keepComposing } from "../ui/keys";

/** The steps the list offers, in percent. */
const LISTED = [10, 25, 50, 200, 400, 800, 1600] as const;

type Choice = "fit" | "fill" | "full" | `${(typeof LISTED)[number]}`;

const percentText = (value: number): string => t("viewer.zoom.percent", { value: String(value) });

function choices(): MenuEntry<Choice>[] {
  const mode = vz.mode.value;
  return [
    { value: "fit", label: t("viewer.zoom.fit"), hint: hintOf("viewer", "fit") ?? "", checked: mode === "fit" },
    { value: "fill", label: t("viewer.zoom.fill"), hint: hintOf("viewer", "fill") ?? "", checked: mode === "fill" },
    { value: "full", label: t("viewer.zoom.full"), hint: hintOf("viewer", "full") ?? "", checked: mode === "full" },
    "-",
    ...LISTED.map((p): MenuEntry<Choice> => ({ value: `${p}`, label: percentText(p) })),
  ];
}

/** What the field shows when nothing is typed: the zoom now. */
function current(): string {
  const picture = v.picture();
  return picture ? percentText(percentOf(vz.scale(picture))) : "";
}

/** The tooltip of the zoom for a stand-in: 100% is the preview's own pixels; none for any other picture. */
function previewTitle(): { title?: string } {
  const now = v.standIn.value;
  if (!now || now.file !== v.file() || !isStandIn(now.shown)) return {};
  const of = now.shown.source === BY_EXTENSION ? "viewer.zoom.ofExtension" : "viewer.zoom.ofPreview";
  return { title: t(of, { value: current() }) };
}

/** A choice of the list: a mode, or a step. */
function pick(choice: Choice): void {
  if (choice === "fit" || choice === "fill" || choice === "full") vz.setMode(choice);
  else applyText(choice);
}

/** Applies a typed zoom; false when it is none between 10% and 1600%. */
function applyText(text: string): boolean {
  const picture = v.picture();
  return picture !== null && vz.typed(picture, text);
}

const blur = (target: EventTarget | null): void => {
  if (target instanceof HTMLElement) target.blur();
};

/** A choice of the list is taken: the field gives the keys back to the viewer. */
function chosen(choice: Choice): void {
  pick(choice);
  blur(document.activeElement);
}

/** A press on the list keeps the focus in the field, so the list stays until a choice is taken. */
const keepFocus = (event: MouseEvent): void => {
  if (event.target instanceof Element && event.target.closest(".ap-menu")) event.preventDefault();
};

/** The focus went somewhere outside the field and its list. */
const leftAll = (event: FocusEvent): boolean =>
  !(
    event.relatedTarget instanceof Node &&
    event.currentTarget instanceof Node &&
    event.currentTarget.contains(event.relatedTarget)
  );

/** The field and, while it has the focus, the list under it. Enter applies what was typed; Escape leaves it as it was. */
export function ZoomField(): JSX.Element {
  const [draft, setDraft] = useState<string | null>(null);
  const [wrong, setWrong] = useState(false);
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const foot = useFoot(box);
  const leave = (): void => {
    setDraft(null);
    setWrong(false);
    setOpen(false);
  };
  const onKeyDown = (event: KeyboardEvent): void => {
    if (keepComposing(event) || (event.key !== "Enter" && event.key !== "Escape")) return;
    event.preventDefault(); // not the viewer's Enter or Escape
    if (event.key === "Enter" && draft !== null && !applyText(draft)) return setWrong(true);
    blur(event.target);
  };
  const onFocusIn = (event: FocusEvent): void => {
    if (event.target instanceof HTMLInputElement) takeFocusSelected(event.target);
    setOpen(true);
  };
  const onChange = (text: string): void => {
    setDraft(text);
    setWrong(false);
  };
  return (
    <div
      class="viewer__zoom"
      ref={box}
      onKeyDown={onKeyDown}
      onFocusIn={onFocusIn}
      onFocusOut={(e) => leftAll(e) && leave()}
      onMouseDown={keepFocus}
      {...previewTitle()}
    >
      <Field
        aria-label={t("viewer.zoom.field")}
        below="float"
        value={draft ?? current()}
        onChange={onChange}
        {...(wrong ? { error: t("viewer.zoom.range") } : {})}
      />
      {open ? (
        <Floating at={foot.at} onClose={leave} passThrough>
          <Menu
            aria-label={t("viewer.zoom.field")}
            items={choices()}
            onSelect={chosen}
            onClose={() => blur(document.activeElement)}
          />
        </Floating>
      ) : null}
    </div>
  );
}
