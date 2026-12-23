// The canvas block (stage 6; board 199): an extension's own component in a
// closed frame, the one block the system does not draw. The frame is the
// app's (CanvasFrame); the document comes only from the app's own route
// (/ext/<id>/component/… or /ext/<id>/canvas/<token>/), into an iframe with
// sandbox="allow-scripts" and nothing more, so its origin is opaque and it
// reaches neither the app's page, its storage nor its bindings. What it
// says, it says by message, taken only from that frame's own window and
// read by bridge.ts before the place does anything. Its action carries the
// view's ticked files and rows as a button's press does; it opens a file
// only right after the owner's own click or key in it.

import type { JSX, RefObject } from "preact";
import { useCallback, useEffect, useRef, useState } from "preact/hooks";
import { t } from "../../i18n";
import { Banner } from "../Banner";
import { CanvasFrame } from "../CanvasFrame";
import { takeFocus } from "../focus";
import { useLatest } from "../latest";
import { bridge, heightWithin, type BridgeWays, type ToComponent } from "./bridge";
import { valuesWithPicks, type BlockProps } from "./env";
import type { CanvasHost, Place } from "./host";
import { NoticeBlockView } from "./StateBlocks";
import type { CanvasBlock } from "./types";

/** The most a component may grow to in each place (board 199, D4): a tab 2,000 px, a panel 720. */
export const PLACE_LIMIT: Readonly<Record<Place, number>> = { tab: 2000, viewer: 720, dialog: 720, settings: 720 };

/** The height of a canvas that names none. */
const START_HEIGHT = 320;

/** Where the app serves a component from, and nowhere else: a component's folder, or an inline document's token. */
const SERVED = /^\/ext\/[a-z0-9][a-z0-9._-]{0,63}\/(component\/[a-z0-9][a-z0-9-]{0,39}|canvas\/[0-9a-f]{32})\/$/;

/** The address a canvas loads: the one Go gave it, if it is on the app's own route; null for any other. */
export function servedSrc(block: CanvasBlock): string | null {
  const src = block.src ?? "";
  return SERVED.test(src) ? src : null;
}

/** Whether the focus is inside the frame: its iframe is the page's active element. */
function useFocusInside(frame: RefObject<HTMLIFrameElement | null>): boolean {
  const [inside, setInside] = useState(false);
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const check = (): void => setInside(document.activeElement === frame.current);
    // The window's blur comes before the iframe is the active element.
    const later = (): void => {
      clearTimeout(timer);
      timer = setTimeout(check, 0);
    };
    window.addEventListener("blur", later);
    window.addEventListener("focus", later);
    document.addEventListener("focusin", check);
    return () => {
      clearTimeout(timer);
      window.removeEventListener("blur", later);
      window.removeEventListener("focus", later);
      document.removeEventListener("focusin", check);
    };
  }, []);
  return inside;
}

/** Tells the component something once it has loaded, and again when its key changes; `first` tells it on load too. */
function useTell(loaded: boolean, key: string, first: boolean, send: () => void): void {
  const last = useRef<string | null>(first ? null : key);
  const latest = useLatest(send);
  useEffect(() => {
    if (!loaded || last.current === key) return;
    last.current = key;
    latest.current?.();
  }, [loaded, key]);
}

/** What the frame's own doings are, besides the place's: its height, where the focus goes back to, the view's ticks an action carries, and whether the owner's activation is in it. */
interface FrameWays {
  host: CanvasHost;
  component: string;
  resize: (height: number) => void;
  escape: () => void;
  files: readonly number[];
  items: readonly string[];
  activated: () => boolean;
}

/** The page's transient user activation (a click or key in the frame activates the page above it too), while the frame holds the focus: only then may the component open a file. */
export function activatedIn(frame: HTMLIFrameElement | null): boolean {
  const { userActivation: activation }: { userActivation?: UserActivation } = navigator;
  return frame !== null && document.activeElement === frame && activation?.isActive === true;
}

/** The bridge's ways over the newest host and frame's doings. */
function waysOf(now: () => FrameWays | null, post: (m: ToComponent) => void): BridgeWays {
  const gone = Promise.resolve({ error: "cancelled" });
  return {
    call: (op, args) => now()?.host.call(op, args) ?? gone,
    tool: (name, payload) => {
      const w = now();
      return w ? w.host.tool(w.component, name, payload) : gone;
    },
    action: (id, values) => {
      const w = now();
      return w ? w.host.action(id, valuesWithPicks(values, w.files, w.items)) : gone;
    },
    open: (ref) => now()?.host.open(ref),
    resize: (height) => now()?.resize(height),
    toast: (text) => now()?.host.toast(text),
    escape: () => now()?.escape(),
    post,
    now: () => performance.now(),
    activated: () => now()?.activated() ?? false,
  };
}

/** The frame's bridge while it is drawn: messages are taken only from the iframe's own window, of an opaque origin. */
function useBridge(frame: RefObject<HTMLIFrameElement | null>, ways: FrameWays): (m: ToComponent) => void {
  const latest = useLatest(ways);
  const post = useCallback((m: ToComponent): void => frame.current?.contentWindow?.postMessage(m, "*"), []);
  useEffect(() => {
    const b = bridge(waysOf(() => latest.current, post));
    const heard = (e: MessageEvent): void => {
      const from = frame.current?.contentWindow;
      if (!from || e.source !== from || e.origin !== "null") return;
      b.take(e.data);
    };
    window.addEventListener("message", heard);
    return () => {
      window.removeEventListener("message", heard);
      b.close(); // an ask in flight when the place closes is dropped
    };
  }, []);
  return post;
}

/** What the component is told while it is shown: its data and the theme on load and on a change, an action's data, the files ticked and the place's file when they change. */
function useTold(
  loaded: boolean,
  block: CanvasBlock,
  host: CanvasHost,
  picked: readonly number[],
  post: (m: ToComponent) => void,
): void {
  useTell(loaded, JSON.stringify(block.data ?? null), true, () => post({ type: "data", data: block.data ?? null }));
  useTell(loaded, host.theme, true, () => post({ type: "theme", mode: host.theme }));
  useTell(loaded, String(host.handed?.count ?? 0), false, () =>
    post({ type: "data", data: host.handed?.data ?? null }),
  );
  useTell(loaded, picked.join(","), false, () => post({ type: "selection", data: { files: [...picked] } }));
  useTell(loaded, String(host.item), false, () => post({ type: "item.changed", data: { ref: host.item } }));
}

/** The frame's height: the block's within the place's limit, changed by the component's resize until a patch or a new view gives the block another; past the limit it stops there, told once. */
function useHeight(
  block: CanvasBlock,
  limit: number,
  grew: (height: number) => void,
): [{ height: number; over: boolean }, (height: number) => void] {
  const asked = block.height ?? START_HEIGHT;
  const [size, setSize] = useState(() => heightWithin(asked, limit));
  const taken = useRef(asked);
  const told = useRef(false);
  useEffect(() => {
    if (taken.current === asked) return; // the same height again leaves the component's own
    taken.current = asked;
    setSize(heightWithin(asked, limit));
  }, [asked, limit]);
  const resize = (height: number): void => {
    const next = heightWithin(height, limit);
    setSize(next);
    if (next.over && !told.current) {
      told.current = true;
      grew(height);
    }
  };
  return [size, resize];
}

export interface CanvasProps extends BlockProps<CanvasBlock> {
  host: CanvasHost;
  src: string;
}

/** A component in its frame, its bridge open while it is drawn. */
function Canvas({ block, env, host, src }: CanvasProps): JSX.Element {
  const frame = useRef<HTMLIFrameElement>(null);
  const wrap = useRef<HTMLDivElement>(null);
  const [loads, setLoads] = useState(0);
  const [size, resize] = useHeight(block, PLACE_LIMIT[env.place], host.overgrown);
  const focused = useFocusInside(frame);
  const [address] = useState(() => `${src}?theme=${host.theme}`); // the theme after it is told by message
  // Only while the frame has the focus: a component may send the app's own Escape at any time.
  const escape = (): void => {
    if (frame.current !== null && document.activeElement === frame.current) takeFocus(wrap.current);
  };
  const post = useBridge(frame, {
    host,
    component: block.component ?? "",
    resize,
    escape,
    files: env.pickedFiles,
    items: env.pickedItems,
    activated: () => activatedIn(frame.current),
  });
  useTold(loads === 1, block, host, env.pickedFiles, post);
  // A second load is the frame gone somewhere of its own: it is taken away, and nothing more is told or heard.
  if (loads > 1) return <Banner tone="warn">{t("ext.canvas.left", { name: host.from })}</Banner>;
  return (
    <div ref={wrap} class="xb-canvas" tabIndex={-1}>
      <CanvasFrame
        height={size.height}
        from={host.from}
        hovered={focused}
        focused={focused}
        escapeHint={t("ext.canvas.escape")}
        resizing={size.over}
      >
        <iframe
          ref={frame}
          class="xb-canvas__frame"
          sandbox="allow-scripts"
          referrerpolicy="no-referrer"
          src={address}
          title={t("ext.canvas.title", { name: host.from })}
          onLoad={() => setLoads((n) => n + 1)}
        />
      </CanvasFrame>
    </div>
  );
}

/** An extension's own component (board 199); in a place with no bridge, or with an address that is not the app's own route, the "needs a newer app" notice. */
export function CanvasBlockView({ block, env }: BlockProps<CanvasBlock>): JSX.Element {
  const src = servedSrc(block);
  if (!env.canvas || src === null) return <NoticeBlockView block={{ type: "notice", code: "newer" }} env={env} />;
  return <Canvas key={src} block={block} env={env} host={env.canvas} src={src} />;
}
