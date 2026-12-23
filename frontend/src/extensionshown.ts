// A place shown (step 4.7; core hooks §2, views §2 to §4; boards 196 and
// 197, the settings place of 191): a part of the viewer's panel, a tool tab
// or the extension's settings. Its view is asked of the tool while it is
// shown: when it opens, when the viewer's file changes (the call before it
// given up), by Refresh and Try again, and by the view's own refresh while
// the window is in view and no press waits (asked again would give the
// press up). A press gives up a refresh on its way, whose view would drop
// it; the view's refresh is planned anew once the press is done. Its
// presses go through extensionplace.ts, as the dialog's do. A file the
// never-send rules hold back, or one outside the extension's folders, is
// not asked about: the place says so in the app's words. Hidden, Go
// forgets it, a press waiting is dropped and a Start again or Switch on
// under way asks nothing more; a tab's or the settings' place is then let
// go here too.

import { computed, signal, type ReadonlySignal } from "@preact/signals";
import * as api from "./api";
import type { ApiError, Extension, ExtensionPlace, ExtensionShown, ShowWhy } from "./api";
import { turns } from "./dialogsession";
import {
  isOffRefusal,
  openReplied,
  place,
  sent,
  toastReplied,
  unreachable,
  type Place,
  type PlaceWays,
} from "./extensionplace";
import { allOn, byId, list, nameById, sentText } from "./extensionlist";
import { failureText } from "./extensionstate";
import { errorText, t } from "./i18n";
import * as meta from "./metadata";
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
  | { kind: "failed"; reason: string; woke?: true }
  | { kind: "unreachable"; reason: string; woke?: true }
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
  /** The view's ID as Go keeps it, "" for none: what its canvases' bridge names (stage 6). */
  id: () => string;
  /** The viewer's file the view shown is of, which an ask under way for another does not change; 0 for another place. */
  file: ReadonlySignal<number>;
  /** Asks the view; the viewer's file with it. */
  show: (why: ShowWhy, file?: number) => void;
  /** The place is hidden: the call under way given up, Go forgets the view. */
  hide: () => void;
  /** Start again (the tool started anew, then asked again) or Switch on (the extension, or all while all are off), the place's own calls: a refusal shows in the place, never in Settings › Extensions. */
  wake: (how: "start" | "switchOn") => void;
  /** Whether Start again or Switch on is under way: a second press does nothing. */
  waking: ReadonlySignal<boolean>;
}

/** The width of each kind in CSS pixels, as the core's places give them: panel-side, measure, measure-text. */
const WIDTHS: Readonly<Record<ShownKind, number>> = { viewer: 360, tab: 820, settings: 680 };

/** The theme shown, light or dark, for a picture the tool draws. */
export function themeNow(): "light" | "dark" {
  const named = document.documentElement.dataset["theme"];
  if (named === "graphite") return "dark";
  if (named === "paper") return "light";
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** What a call's failure says, in the one wording of every place. */
const failureReason = (got: ExtensionShown): string => failureText(got.failure, got.code, got.message);

/** Where a place is after a refusal before the call: off, or not reachable with the app's words. */
export function refusedState(err: ApiError): ShownState {
  if (isOffRefusal(err)) return { kind: "off" };
  if (unreachable(err)) return { kind: "unreachable", reason: errorText(err) };
  return { kind: "failed", reason: errorText(err) };
}

/** Where a place is after Start again or Switch on was refused: its failure marked as the place's own, shown before the extension's state. */
export function wokeState(err: ApiError): ShownState {
  const st = refusedState(err);
  return st.kind === "failed" || st.kind === "unreachable" ? { ...st, woke: true } : st;
}

/** Where a place is after an ask that did not give a view; null for a view, or a call given up. */
export function stateAfter(got: ExtensionShown): ShownState | null {
  if (got.held) return { kind: "held" };
  if (got.outside) return { kind: "outside" };
  if (got.misfit && got.missingComponent !== "")
    return {
      kind: "failed",
      reason: t("ext.canvas.missing", { component: got.missingComponent, entry: got.missingEntry }),
    };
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

/** The view's own refresh: `again` after its seconds while the window is in view, planned anew after each view; while a press waits it does nothing, and is planned anew once the press is done. */
function refresher(
  again: () => void,
  busy: () => boolean,
): { plan: (view: View | undefined) => void; stop: () => void } {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const stop = (): void => clearTimeout(timer);
  const due = (view: View | undefined): void => {
    if (busy()) return;
    if (document.hidden) plan(view);
    else again();
  };
  const plan = (view: View | undefined): void => {
    stop();
    const every = refreshOf(view);
    if (every > 0) timer = setTimeout(() => due(view), every * 1000);
  };
  return { plan, stop };
}

/** What the presses of a place shown need of it: the view Go keeps, giving up the refresh under way before a press leaves, planning it anew, asking the view again, and whether the view is another file's. */
interface ShownDoings {
  kept: () => { id: string; view: View | undefined };
  giveUp: () => void;
  replan: () => void;
  again: () => void;
  stale: () => boolean;
}

/** The ways a place shown sends its presses to the view Go keeps, and takes their replies: the toast, what they open, the refresh planned anew once none waits. */
function shownWays(spec: ShownSpec, { kept, giveUp, replan, again, stale }: ShownDoings): PlaceWays {
  return {
    stale,
    send: (press) => {
      giveUp();
      const { id, view } = kept();
      return api.extensionAct({ dialog: id, view: view?.id ?? "", ...sent(press) });
    },
    replied: (reply) => {
      const { name, title } = spec.names();
      toastReplied(reply, name, title);
      if (reply.failure === "" && reply.misfit === "") openReplied(reply.openSearch, reply.openFile);
    },
    settled: replan,
    told: (reply) => {
      const { name, title } = spec.names();
      toastReplied(reply, name, title);
    },
    gone: again,
    kept: () => kept().id,
  };
}

/** Asks a place's view of its tool, for a file, at its kind's width and in the theme shown. */
const askView = (spec: ShownSpec, why: ShowWhy, file: number): ReturnType<typeof api.showExtensionPlace> =>
  api.showExtensionPlace({
    extension: spec.extension,
    place: spec.place,
    file,
    aim: spec.aim,
    why,
    width: WIDTHS[spec.in],
    theme: themeNow(),
  });

/** The view Go keeps of a place, by its ID: kept with the view it shows, forgotten here and in Go. */
function keptView(p: Place): { id: () => string; keep: (id: string, view: View) => void; forget: () => void } {
  let kept = "";
  return {
    id: () => kept,
    keep: (id, view) => {
      kept = id;
      p.show(view);
    },
    forget: () => {
      const id = kept;
      if (id !== "") void problem.attempt(() => api.closeExtensionDialog(id));
      kept = "";
      p.clear();
    },
  };
}

/** A place shown, its view asked of its tool. */
export function shownPlace(spec: ShownSpec): ShownPlace {
  const state = signal<ShownState>({ kind: "idle" });
  const file = signal(0);
  let asked = 0; // the file last asked for: the view shown is still the one before's until its answer
  const calls = oneAtATime();
  const view = (): View | undefined => p.shown.value?.view;
  const busy = (): boolean => p.busy.value.size > 0;
  const refresh = refresher(() => show("refresh"), busy);
  const p = place(
    shownWays(spec, {
      kept: () => ({ id: kept.id(), view: view() }),
      giveUp: () => {
        if (state.value.kind !== "loading") return;
        calls.stop(); // its view would take the press's place
        state.value = { kind: "ready" };
      },
      replan: () => !busy() && refresh.plan(view()),
      again: () => show("again"),
      stale: () => asked !== file.value,
    }),
  );
  const kept = keptView(p);
  const take = (got: ExtensionShown): void => {
    const after = stateAfter(got);
    const givenUp = !after && !got.view;
    if (after?.kind === "held" || after?.kind === "outside" || (givenUp && asked !== file.value)) kept.forget();
    if (after) state.value = after;
    else if (!got.view) state.value = p.shown.peek() ? { kind: "ready" } : { kind: "idle" }; // given up: the view before, or none
    if (after || !got.view) return;
    file.value = asked;
    kept.keep(got.shown, got.view);
    state.value = { kind: "ready" };
    refresh.plan(got.view);
  };
  const show = (why: ShowWhy, f = asked): void => {
    refresh.stop();
    asked = f;
    state.value = { kind: "loading" };
    calls.run(askView(spec, why, f), take, (err) => (state.value = refusedState(api.toApiError(err))));
  };
  const waker = wakerOf(spec.extension, show, (err) => (state.value = wokeState(err)));
  const hide = (): void => {
    waker.end();
    calls.stop();
    refresh.stop();
    kept.forget();
    state.value = { kind: "idle" };
  };
  return { spec, place: p, state, id: kept.id, file, show, hide, wake: waker.wake, waking: waker.waking };
}

/** Whether an extension may be called now, as the list says: it and every extension on. */
const callableNow = (id: string): boolean => byId(id)?.on === true && allOn.value;

/** The call of Start again or Switch on: the tool reached, the extension switched on, or every extension while all are off. */
const wakeCall = (id: string, how: "start" | "switchOn"): Promise<unknown> => {
  if (how === "start") return api.reachExtension(id);
  return allOn.value ? api.switchExtension(id, true) : api.switchAllExtensions(true);
};

/** Start again and Switch on of a place, one at a time: after Start again the place is asked again; after Switch on it is asked again once the list says the extension is on (the frame asks then), at once when it says so already. Ended (the place hidden), one under way neither asks nor says anything more, and another may start. */
function wakerOf(
  id: string,
  show: (why: ShowWhy) => void,
  refused: (err: ApiError) => void,
): { wake: (how: "start" | "switchOn") => void; waking: ReadonlySignal<boolean>; end: () => void } {
  const waking = signal(false);
  const wakes = turns();
  const wake = (how: "start" | "switchOn"): void => {
    if (waking.value) return;
    waking.value = true;
    const mine = wakes.mine();
    wakeCall(id, how)
      .then(
        () => mine() && (how === "start" || callableNow(id)) && show("again"),
        (err: unknown) => mine() && refused(api.toApiError(err)),
      )
      .finally(() => mine() && (waking.value = false));
  };
  const end = (): void => {
    wakes.next();
    waking.value = false;
  };
  return { wake, waking, end };
}

const kept = new Map<string, ShownPlace>();

/** The place shown of a key, made once: a part, a tab or a settings place keeps its view across redraws. A tab's or the settings' place is let go when hidden; a viewer's part stays, folded. */
export function shownOf(key: string, spec: () => ShownSpec): ShownPlace {
  const had = kept.get(key);
  if (had) return had;
  const made = shownPlace(spec());
  const s: ShownPlace =
    made.spec.in === "viewer"
      ? made
      : {
          ...made,
          hide: () => {
            made.hide();
            if (kept.get(key) === s) kept.delete(key);
          },
        };
  kept.set(key, s);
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

/** The key a viewer's part keeps its fold by in the panel's setting (api.Panel.extensions). */
export const partKey = (extension: string, place: string): string => `${extension}/${place}`;

/** The viewer's extension parts open, by partKey; folded at first, kept with the panel's folds between runs (board 196). */
export const partsOpen = computed<ReadonlySet<string>>(() => new Set(meta.panel.value.extensions ?? []));

/** Whether a key's extension is still in the list; every key while the list is not read. */
function present(key: string): boolean {
  if (list.value === null) return true;
  return byId(key.slice(0, key.indexOf("/"))) !== undefined;
}

/** Opens or folds a viewer's part and keeps it, the keys of removed extensions dropped; folded, Go forgets its view. */
export function setPartOpen(extension: string, place: string, open: boolean): void {
  const key = partKey(extension, place);
  const next = [...partsOpen.value].filter((k) => k !== key && present(k));
  meta.change({ extensions: open ? [...next, key] : next });
  if (!open) kept.get(shownKey("viewer", extension, place))?.hide();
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
    names: () => ({
      name: nameById(e.id),
      title: placeTitle(byId(e.id)?.places.find((x) => x.id === place.id) ?? place),
    }),
  }));
}

/** Whether a tab's view asks for the tab's width rather than measure: its first block is an image or a table (board 197, D3). */
export const widensTab = (view: View | undefined): boolean => {
  const first = view?.blocks[0]?.type;
  return first === "image" || first === "table";
};
