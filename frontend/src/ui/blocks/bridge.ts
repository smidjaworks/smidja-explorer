// The bridge between an extension's own component and the app (stage 6;
// smidja-extensions' docs/core/canvas.md §3; board 199): the messages a
// closed frame may send, each checked for its shape before anything is done
// with it, and the limits: at most 8 asks in flight and 20 messages a
// second; a toast at most one every 2 seconds and 5 a minute, the rest
// dropped; an open only right after the owner's own click or key in the
// frame. What an ask may do is decided in Go, against the extension's
// permissions at the moment of the call; here only the shapes, the limits
// and the replies. Nothing a component sends is trusted, and a message that
// fits no shape does nothing.

import type { CanvasAnswer, Values } from "./host";

/** The asks in flight at once, and the messages a second (canvas.md §3). */
export const MAX_IN_FLIGHT = 8;
export const MAX_A_SECOND = 20;

/** A component's toasts: at most one in this long, and this many a minute; one past either is dropped, never queued (board 199). */
export const TOAST_GAP_MS = 2000;
export const MAX_TOASTS_A_MINUTE = 5;

/** The most a tool call's payload, and a call's arguments, may weigh as JSON: what Go takes (internal/extensions/canvas). */
export const MAX_PAYLOAD = 1 << 20;
export const MAX_ARGS = 64 << 10;

/** The most characters of a component's toast (the schema's text), of a tool call's name and of an ask's id. */
export const MAX_TOAST = 500;
export const MAX_NAME = 60;
export const MAX_ID = 64;

/** The heights a component may be (the block's own limits); the place's limit comes on top. */
export const MIN_HEIGHT = 40;
export const MAX_HEIGHT = 2000;

/** The operations a component may call (the explorer profile §8); Go checks the name again. */
export const OPS = [
  "file.thumbnail",
  "file.preview",
  "file.detail",
  "search",
  "similar",
  "tags.list",
  "tags.add",
  "tags.remove",
  "sources.claim",
] as const;
export type BridgeOp = (typeof OPS)[number];

/** The codes a reply's error is one of. */
export type BridgeError = "denied" | "not_found" | "limit" | "invalid" | "failed" | "cancelled";

/** What names an ask in its reply: the component's own string or whole number. */
export type AskId = string | number;

/** A message from a component, checked. escape is the app's own, from the lines it adds to every component. */
export type FromComponent =
  | { type: "call"; id: AskId; op: BridgeOp; args: Readonly<Record<string, unknown>> }
  | { type: "tool"; id: AskId; name: string; payload: unknown }
  | { type: "action"; id: string; values: Values }
  | { type: "open"; ref: number }
  | { type: "resize"; height: number }
  | { type: "toast"; text: string }
  | { type: "escape" };

/** A message to a component. */
export type ToComponent =
  | { type: "reply"; id: AskId; value: unknown }
  | { type: "reply"; id: AskId; error: BridgeError }
  | { type: "data"; data: unknown }
  | { type: "theme"; mode: "light" | "dark" }
  | { type: "selection"; data: { files: readonly number[] } }
  | { type: "item.changed"; data: { ref: number } };

/** A message read: one that fits, or not, and then the ask to answer with a code when it named one. */
export type Read = { ok: true; message: FromComponent } | { ok: false; id?: AskId; error?: BridgeError };

const ACTION_ID = /^[a-z0-9][a-z0-9-]{0,39}$/;

const isRecord = (v: unknown): v is Readonly<Record<string, unknown>> =>
  typeof v === "object" && v !== null && !Array.isArray(v) && Object.getPrototypeOf(v) === Object.prototype;

const isOp = (v: unknown): v is BridgeOp => OPS.some((op) => op === v);

/** An ask's id: a string of 1 to 64 characters or a whole number. */
const isAskId = (v: unknown): v is AskId =>
  typeof v === "string" ? v.length > 0 && v.length <= MAX_ID : typeof v === "number" && Number.isSafeInteger(v);

/** Whether a value is JSON of at most max bytes, as Go counts them: "limit" past it, "invalid" for what JSON cannot say. */
export function weighed(value: unknown, max: number): "ok" | "limit" | "invalid" {
  try {
    const text: unknown = JSON.stringify(value ?? null);
    if (typeof text !== "string") return "invalid";
    return new TextEncoder().encode(text).length > max ? "limit" : "ok";
  } catch {
    return "invalid";
  }
}

/** The keys a message of a type may carry besides its type; one more and it fits no shape. */
const KEYS: Readonly<Record<FromComponent["type"], readonly string[]>> = {
  call: ["id", "op", "args"],
  tool: ["id", "name", "payload"],
  action: ["id", "values"],
  open: ["ref"],
  resize: ["height"],
  toast: ["text"],
  escape: [],
};

const isType = (v: unknown): v is FromComponent["type"] => typeof v === "string" && Object.hasOwn(KEYS, v);

const onlyKeys = (m: Readonly<Record<string, unknown>>, keys: readonly string[]): boolean =>
  Object.keys(m).every((k) => k === "type" || keys.includes(k));

const bad = (id: unknown, error: BridgeError = "invalid"): Read =>
  isAskId(id) ? { ok: false, id, error } : { ok: false };

function readCall(m: Readonly<Record<string, unknown>>): Read {
  const { id, op } = m;
  const args = m["args"] ?? {};
  if (!isAskId(id) || !isOp(op) || !isRecord(args)) return bad(id);
  const weight = weighed(args, MAX_ARGS);
  return weight === "ok" ? { ok: true, message: { type: "call", id, op, args } } : bad(id, weight);
}

function readTool(m: Readonly<Record<string, unknown>>): Read {
  const { id, name } = m;
  const payload = m["payload"] ?? null;
  if (!isAskId(id) || typeof name !== "string" || name === "" || name.length > MAX_NAME) return bad(id);
  const weight = weighed(payload, MAX_PAYLOAD);
  return weight === "ok" ? { ok: true, message: { type: "tool", id, name, payload } } : bad(id, weight);
}

function readAction(m: Readonly<Record<string, unknown>>): Read {
  const { id } = m;
  const values = m["values"] ?? {};
  if (typeof id !== "string" || !ACTION_ID.test(id) || !isRecord(values)) return bad(id);
  const weight = weighed(values, MAX_ARGS);
  return weight === "ok" ? { ok: true, message: { type: "action", id, values } } : bad(id, weight);
}

/** The messages that ask nothing back; one that does not fit is dropped. */
function readTold(type: "open" | "resize" | "toast" | "escape", m: Readonly<Record<string, unknown>>): Read {
  const { ref, height, text } = m;
  if (type === "escape") return { ok: true, message: { type } };
  if (type === "open") {
    return typeof ref === "number" && Number.isSafeInteger(ref) && ref > 0
      ? { ok: true, message: { type, ref } }
      : { ok: false };
  }
  if (type === "resize") {
    return typeof height === "number" && Number.isFinite(height) && height > 0
      ? { ok: true, message: { type, height: Math.round(height) } }
      : { ok: false };
  }
  const words = typeof text === "string" ? text.trim() : "";
  return words !== "" && words.length <= MAX_TOAST ? { ok: true, message: { type, text: words } } : { ok: false };
}

/** Reads what a frame sent: a plain object of a known type with that type's keys and nothing else, each of its kind. */
export function read(data: unknown): Read {
  if (!isRecord(data)) return { ok: false };
  const type = data["type"];
  if (!isType(type)) return { ok: false };
  const asks = type === "call" || type === "tool" || type === "action";
  if (!onlyKeys(data, KEYS[type])) return asks ? bad(data["id"]) : { ok: false };
  if (type === "call") return readCall(data);
  if (type === "tool") return readTool(data);
  if (type === "action") return readAction(data);
  return readTold(type, data);
}

/** A height within the block's limits and the place's: the height to draw, and whether more was asked than the place gives. */
export function heightWithin(asked: number, limit: number): { height: number; over: boolean } {
  const most = Math.min(limit, MAX_HEIGHT);
  if (asked > most) return { height: most, over: true };
  return { height: Math.max(asked, MIN_HEIGHT), over: false };
}

/** What a bridge does with the messages it took: the place's doings, the way back into the frame, and the clock. */
export interface BridgeWays {
  call: (op: BridgeOp, args: Readonly<Record<string, unknown>>) => Promise<CanvasAnswer>;
  tool: (name: string, payload: unknown) => Promise<CanvasAnswer>;
  action: (id: string, values: Values) => Promise<CanvasAnswer>;
  open: (ref: number) => void;
  resize: (height: number) => void;
  toast: (text: string) => void;
  /** The focus back to the place; the place does it only while the frame has the focus. */
  escape: () => void;
  post: (message: ToComponent) => void;
  now: () => number;
  /** Whether the owner's own click or key in the frame is behind a message now; an open without it is dropped. */
  activated: () => boolean;
}

/** One frame's bridge: what it sent goes in by take; closed, nothing more is done or answered. */
export interface Bridge {
  take: (data: unknown) => void;
  close: () => void;
}

const ERRORS: readonly BridgeError[] = ["denied", "not_found", "limit", "invalid", "failed", "cancelled"];

/** An answer's error as one of the bridge's codes; any other is failed. */
const codeOf = (error: string): BridgeError => ERRORS.find((e) => e === error) ?? "failed";

/** Counts the messages of the last second; false past the limit. */
function rate(now: () => number): () => boolean {
  let times: number[] = [];
  return () => {
    const t = now();
    times = times.filter((at) => t - at < 1000);
    if (times.length >= MAX_A_SECOND) return false;
    times.push(t);
    return true;
  };
}

/** Counts a frame's toasts: false for one within TOAST_GAP_MS of the last, or past MAX_TOASTS_A_MINUTE. */
function toastRate(now: () => number): () => boolean {
  let times: number[] = [];
  return () => {
    const t = now();
    times = times.filter((at) => t - at < 60_000);
    const last = times.at(-1);
    if (times.length >= MAX_TOASTS_A_MINUTE || (last !== undefined && t - last < TOAST_GAP_MS)) return false;
    times.push(t);
    return true;
  };
}

type Ask = Extract<FromComponent, { type: "call" | "tool" | "action" }>;

const run = (ways: BridgeWays, m: Ask): Promise<CanvasAnswer> => {
  if (m.type === "call") return ways.call(m.op, m.args);
  if (m.type === "tool") return ways.tool(m.name, m.payload);
  return ways.action(m.id, m.values);
};

/** What is told, not asked: done at once; an open only with the owner's activation, a toast only within its own limit. */
function tell(ways: BridgeWays, m: Exclude<FromComponent, Ask>, toastAllowed: () => boolean): void {
  if (m.type === "open") {
    if (ways.activated()) ways.open(m.ref);
  } else if (m.type === "resize") ways.resize(m.height);
  else if (m.type === "toast") {
    if (toastAllowed()) ways.toast(m.text);
  } else ways.escape();
}

/** A frame's bridge over the place's ways. */
export function bridge(ways: BridgeWays): Bridge {
  const flying = new Set<AskId>();
  const within = rate(ways.now);
  const toasts = toastRate(ways.now);
  let closed = false;
  const refuse = (id: AskId, error: BridgeError): void => ways.post({ type: "reply", id, error });
  const ask = (m: Ask): void => {
    if (flying.has(m.id)) return; // its reply would answer two asks
    if (flying.size >= MAX_IN_FLIGHT) return refuse(m.id, "limit");
    flying.add(m.id);
    const landed = (answer: CanvasAnswer): void => {
      flying.delete(m.id);
      if (closed) return; // the place closed while it flew: dropped
      if ("error" in answer) refuse(m.id, codeOf(answer.error));
      else ways.post({ type: "reply", id: m.id, value: answer.value });
    };
    run(ways, m).then(landed, () => landed({ error: "failed" }));
  };
  const take = (data: unknown): void => {
    if (closed) return;
    const got = read(data);
    const allowed = within();
    if (!got.ok) {
      if (got.id !== undefined) refuse(got.id, allowed ? (got.error ?? "invalid") : "limit");
      return;
    }
    const m = got.message;
    if (m.type === "escape") return ways.escape(); // the app's own: never held back
    const asks = m.type === "call" || m.type === "tool" || m.type === "action";
    if (!allowed) return asks ? refuse(m.id, "limit") : undefined;
    return asks ? ask(m) : tell(ways, m, toasts);
  };
  return { take, close: () => void (closed = true) };
}
