// A place shown (step 4.7; core hooks §2, views §2 to §4; boards 196 and
// 197, the settings place of 191): a part of the viewer's panel, a tool tab
// or the extension's settings. Its view is asked of the tool while it is
// shown: when it opens, when the viewer's file changes (the call before it
// given up), by Refresh and Try again, and by the view's own refresh while
// the window is in view. Its presses go through extensionplace.ts, as the
// dialog's do. A file the never-send rules hold back, or one outside the
// extension's folders, is not asked about: the place says so in the app's
// words. Hidden, Go forgets it and a press waiting is dropped.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";
import type { ApiError, Extension, ExtensionPlace, ExtensionShown, ShowWhy } from "./api";
import { openReplied, place, toastReplied, type Place } from "./extensionplace";
import { nameById, sentText } from "./extensionlist";
import { failureWords } from "./extensionstate";
import { errorText, t } from "./i18n";
import * as problem from "./problem";
import type { ExtensionTabOf } from "./tabs";
import type { View } from "./ui/blocks/types";

/** The kinds of place shown (the dialog is extensiondialog.ts's). */
export type ShownKind = "viewer" | "tab" | "settings";

/** Where a place shown is: not asked yet, asking, its view, the file not given, or the call's failure in its words. */
export type ShownState =
  | { kind: "idle" }
  | { kind: "loading" }
  | { kind: "ready" }
  | { kind: "held" }
  | { kind: "outside" }
  | { kind: "failed"; reason: string }
  | { kind: "unreachable"; reason: string }
  | { kind: "off" };

/** Which place: the extension, the place's id in its manifest, its kind, a tab's aim, and the names its toasts say. */
export interface ShownSpec {
  extension: string;
  place: string;
  in: ShownKind;
  aim: string;
  /** The extension's name and the place's title, as the owner reads them now. */
  names: () => { name: string; title: string };
}

/** A place shown: its view and presses, where it is, the file its view is of, and asking and forgetting it. */
export interface ShownPlace {
  spec: ShownSpec;
  place: Place;
  state: ReadonlySignal<ShownState>;
  /** The viewer's file the view is of; 0 for another place. */
  file: ReadonlySignal<number>;
  /** Asks the view; the viewer's file with it. */
  show: (why: ShowWhy, file?: number) => void;
  /** The place is hidden: the call under way given up, Go forgets the view. */
  hide: () => void;
}

/** The width of each kind in CSS pixels, as the core's places give them: panel-side, measure, measure-text. */
const WIDTHS: Readonly<Record<ShownKind, number>> = { viewer: 360, tab: 820, settings: 680 };

/** The theme shown, light or dark, for a picture the tool draws. */
function themeNow(): "light" | "dark" {
  const named = document.documentElement.dataset["theme"];
  if (named === "graphite") return "dark";
  if (named === "paper") return "light";
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** What a call's failure says: the tool's message, or the app's words for its kind. */
function failureReason(got: ExtensionShown): string {
  if (got.failure === "error" && got.message !== "") return got.message;
  const { key, values } = failureWords(got.failure, got.code);
  return values.code === "" ? t(key) : t("ext.failure.withCode", { failure: t(key), code: values.code });
}

/** Where a place is after a refusal before the call: off, or not reachable with the app's words. */
export function refusedState(err: ApiError): ShownState {
  if (err.reason === "extension_off" || err.reason === "extensions_off") return { kind: "off" };
  if (err.reason === "extension_runtime" || err.reason === "extension_start" || err.reason === "extension_no_address") {
    return { kind: "unreachable", reason: errorText(err) };
  }
  return { kind: "failed", reason: errorText(err) };
}

/** Where a place is after an ask that did not give a view; null for a view, or a call given up. */
export function stateAfter(got: ExtensionShown): ShownState | null {
  if (got.held) return { kind: "held" };
  if (got.outside) return { kind: "outside" };
  if (got.misfit) return { kind: "failed", reason: t("ext.dialog.misfit") };
  if (got.failure === "refused") return { kind: "unreachable", reason: failureReason(got) };
  if (got.failure !== "" && got.failure !== "cancelled") return { kind: "failed", reason: failureReason(got) };
  return null;
}

/** The seconds a view asks to be asked again after, while shown; none below 5. */
const refreshOf = (view: View | undefined): number =>
  view?.refresh !== undefined && view.refresh >= 5 ? view.refresh : 0;

/** One call at a time: a new one gives up the one under way, whose answer is then not taken. */
function oneAtATime(): {
  run: <T>(
    call: { done: Promise<T>; cancel: () => void },
    took: (v: T) => void,
    failed: (err: unknown) => void,
  ) => void;
  stop: () => void;
} {
  let giveUp: (() => void) | null = null;
  const stop = (): void => {
    giveUp?.();
    giveUp = null;
  };
  const run = <T>(
    call: { done: Promise<T>; cancel: () => void },
    took: (v: T) => void,
    failed: (err: unknown) => void,
  ): void => {
    stop();
    const mine = call.cancel;
    giveUp = mine;
    const current = (): boolean => {
      if (giveUp !== mine) return false;
      giveUp = null;
      return true;
    };
    call.done.then(
      (v) => current() && took(v),
      (err: unknown) => current() && failed(err),
    );
  };
  return { run, stop };
}

/** The view's own refresh: `again` after its seconds while the window is in view, planned anew after each view. */
function refresher(again: () => void): { plan: (view: View | undefined) => void; stop: () => void } {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const stop = (): void => clearTimeout(timer);
  const plan = (view: View | undefined): void => {
    stop();
    const every = refreshOf(view);
    if (every > 0) timer = setTimeout(() => (document.hidden ? plan(view) : again()), every * 1000);
  };
  return { plan, stop };
}

/** A place shown, its view asked of its tool. */
export function shownPlace(spec: ShownSpec): ShownPlace {
  const state = signal<ShownState>({ kind: "idle" });
  const file = signal(0);
  let id = ""; // the view kept in Go
  const calls = oneAtATime();
  const view = (): View | undefined => p.shown.value?.view;
  const refresh = refresher(() => show("refresh"));
  const forget = (): void => {
    if (id !== "") void problem.attempt(() => api.closeExtensionDialog(id));
    id = "";
    p.clear();
  };
  const take = (got: ExtensionShown): void => {
    const after = stateAfter(got);
    if (after?.kind === "held" || after?.kind === "outside") forget();
    if (after) state.value = after;
    if (after || !got.view) return;
    id = got.shown;
    p.show(got.view);
    state.value = { kind: "ready" };
    refresh.plan(got.view);
  };
  const show = (why: ShowWhy, f = file.value): void => {
    refresh.stop();
    file.value = f;
    state.value = { kind: "loading" };
    const ask = { extension: spec.extension, place: spec.place, file: f, aim: spec.aim, why };
    const call = api.showExtensionPlace({ ...ask, width: WIDTHS[spec.in], theme: themeNow() });
    calls.run(call, take, (err) => (state.value = refusedState(api.toApiError(err))));
  };
  const p = place({
    send: (press) =>
      api.extensionAct({ dialog: id, view: view()?.id ?? "", action: press.action, values: press.values }),
    replied: (reply) => {
      const { name, title } = spec.names();
      toastReplied(reply, name, title);
      if (reply.failure === "" && reply.misfit === "") openReplied(reply.openSearch, reply.openFile);
      refresh.plan(view());
    },
  });
  const hide = (): void => {
    calls.stop();
    refresh.stop();
    forget();
    state.value = { kind: "idle" };
  };
  return { spec, place: p, state, file, show, hide };
}

const kept = new Map<string, ShownPlace>();

/** The place shown of a key, made once: a part, a tab or a settings place keeps its view across redraws. */
export function shownOf(key: string, spec: () => ShownSpec): ShownPlace {
  let s = kept.get(key);
  if (!s) {
    s = shownPlace(spec());
    kept.set(key, s);
  }
  return s;
}

/** Forgets every place shown: a test's start. */
export function resetShown(): void {
  for (const s of kept.values()) s.hide();
  kept.clear();
}

/** An extension's place of a kind, as its manifest names it. */
export interface PlaceOf {
  e: Extension;
  place: ExtensionPlace;
}

/** Whether a place may be drawn: the extension granted ui.<kind>. */
const granted = (e: Extension, place: ExtensionPlace): boolean => e.granted.includes(`ui.${place.in}`);

/** The places of a kind of every extension granted them, in the list's order; none while every extension is off. A viewer place is for the kinds it names, or every kind. */
export function placesIn(list: readonly Extension[], allOn: boolean, kind: ShownKind, fileKind = ""): PlaceOf[] {
  if (!allOn) return [];
  return list.flatMap((e) =>
    e.places
      .filter((p) => p.in === kind && granted(e, p))
      .filter((p) => kind !== "viewer" || (p.kinds ?? []).length === 0 || (p.kinds ?? []).includes(fileKind))
      .map((place) => ({ e, place })),
  );
}

/** The key of a place shown: its kind, the extension, the place and a tab's aim. */
export const shownKey = (kind: ShownKind, extension: string, place: string, aim = ""): string =>
  `${kind}:${extension}/${place}${aim === "" ? "" : `?${aim}`}`;

/** The viewer's extension parts open, by shownKey; folded at first, kept while the app runs. */
export const partsOpen = signal<ReadonlySet<string>>(new Set());

/** Opens or folds a viewer's part; folded, Go forgets its view. */
export function setPartOpen(key: string, open: boolean): void {
  const next = new Set(partsOpen.value);
  if (open) next.add(key);
  else next.delete(key);
  partsOpen.value = next;
  if (!open) kept.get(key)?.hide();
}

/** The extension and its place an extension's tab is opened on; undefined while the list lacks them (not read yet, or removed). */
export function tabPlace(list: readonly Extension[], on: ExtensionTabOf): PlaceOf | undefined {
  const e = list.find((x) => x.id === on.extension);
  const place = e?.places.find((p) => p.id === on.place && p.in === "tab");
  return e && place ? { e, place } : undefined;
}

/** A place's title as the owner reads it. */
export const placeTitle = (place: ExtensionPlace): string => sentText(place.title, place.id);

/** The place shown of a place of an extension, kept by its kind, place and aim. */
export function shownFor(kind: ShownKind, e: Extension, place: ExtensionPlace, aim = ""): ShownPlace {
  return shownOf(shownKey(kind, e.id, place.id, aim), () => ({
    extension: e.id,
    place: place.id,
    in: kind,
    aim,
    names: () => ({ name: nameById(e.id), title: placeTitle(place) }),
  }));
}
