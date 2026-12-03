import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { Progress } from "./Progress";
import { Status, type Tone } from "./Status";

/** Where a download is. */
export type DownloadState = "waiting" | "downloading" | "paused" | "checking" | "done" | "failed";

export interface DownloadRowProps {
  /** What is downloaded: a model, the GPU pack, a part of it. */
  name: string;
  /** A few words beside the name that set it apart, such as Recommended: outlined. Never a state: the state is the status. */
  mark?: string;
  /** Its sizes, in mono type. */
  detail?: string;
  /** Sets the colour of the word and the bar. Default waiting. */
  state?: DownloadState;
  /** The state in words, beside the name. */
  status?: string;
  /** How far, from 0 to max; the bar is drawn while downloading, paused or checking. */
  value?: number;
  /** Default 100. */
  max?: number;
  /** Under the bar: how many of how many, and how long. */
  progress?: string;
  /** Label of the pause button, shown while downloading. */
  pauseLabel?: string;
  onPause?: () => void;
  /** Label of the resume button, shown while paused. */
  resumeLabel?: string;
  onResume?: () => void;
  /** Label of one more button, such as Try again. */
  action?: string;
  /** Make that button primary, when it is the one thing to do. */
  primary?: boolean;
  onAction?: () => void;
  /** The row's ground: raised (default), or panel for a row on a raised Card, as a Field's well. */
  ground?: "raised" | "panel";
  /** A line under it: what failed, what happens next. */
  children?: ComponentChildren;
}

const TONES: Record<DownloadState, Tone> = {
  waiting: "idle",
  downloading: "idle",
  paused: "warn",
  checking: "idle",
  done: "ok",
  failed: "danger",
};

/** The bar is drawn only while bytes move, wait to move again, or are checked. */
function showsBar(state: DownloadState): boolean {
  return state === "downloading" || state === "paused" || state === "checking";
}

/** Pause while it downloads, Resume while it is paused, nothing otherwise. */
function toggleButton(
  state: DownloadState,
  { pauseLabel, onPause, resumeLabel, onResume }: DownloadRowProps,
): JSX.Element | null {
  if (state === "downloading" && has(pauseLabel)) {
    return (
      <Button size="sm" icon="pause" onClick={() => onPause?.()}>
        {pauseLabel}
      </Button>
    );
  }
  if (state === "paused" && has(resumeLabel)) {
    return (
      <Button size="sm" icon="download" onClick={() => onResume?.()}>
        {resumeLabel}
      </Button>
    );
  }
  return null;
}

/** Pause or resume, and one more button, at the end of the line; nothing when it has neither. */
function DownloadActions(props: DownloadRowProps): JSX.Element | null {
  const { state = "waiting", action, primary = false, onAction } = props;
  const toggle = toggleButton(state, props);
  if (toggle === null && !has(action)) return null;
  return (
    <span class="ap-download__actions">
      {toggle}
      {has(action) ? (
        <Button size="sm" variant={primary ? "primary" : "quiet"} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </span>
  );
}

/** The bar while bytes move, wait to move again, or are checked, with how far under it. */
function DownloadBar({ name, state = "waiting", value, max, progress }: DownloadRowProps): JSX.Element | null {
  if (value === undefined || !showsBar(state)) return null;
  return (
    <Progress
      value={value}
      max={max ?? 100}
      tone={state === "paused" ? "warn" : "accent"}
      label={progress ?? ""}
      aria-label={progress ?? name}
    />
  );
}

/** One download in a list: its name and sizes, its state in words, a bar while it runs, and pause and resume. */
export function DownloadRow(props: DownloadRowProps): JSX.Element {
  const { name, mark, detail, state = "waiting", status, ground = "raised", children } = props;
  return (
    <div class={cx("ap-download", `ap-download--${state}`, ground === "panel" && "ap-download--panel")}>
      <div class="ap-download__line">
        <span class="ap-download__name">{name}</span>
        {has(mark) ? <span class="ap-download__mark">{mark}</span> : null}
        {has(detail) ? <span class="ap-download__detail">{detail}</span> : null}
        {has(status) ? <Status tone={TONES[state]}>{status}</Status> : null}
        <DownloadActions {...props} />
      </div>
      <DownloadBar {...props} />
      {children === undefined || children === null ? null : <div class="ap-download__body">{children}</div>}
    </div>
  );
}
