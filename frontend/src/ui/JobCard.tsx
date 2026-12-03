import type { ComponentChildren, JSX } from "preact";
import type { UiAction } from "./action";
import { Button } from "./Button";
import { cx, has } from "./cx";
import type { IconName } from "./Icon";
import { Progress } from "./Progress";
import { Status, type Tone } from "./Status";

/** The state of one kind of background work. */
export type JobState = "working" | "waiting" | "held" | "paused" | "failed" | "idle";

export interface JobCardProps {
  /** The kind of work in words: Thumbnails and embedded metadata, Tags. */
  name: string;
  /** A few words beside the name, in mute, such as the model that does it. */
  detail?: string;
  /** Sets the Status's tone and icon and the bar's tone. Default idle. */
  state?: JobState;
  /** The state in words: Working, Waiting for image similarity, Paused by you. */
  status: string;
  /** The Status's detail, in mute: since when, or until when. */
  reason?: string;
  /** At the right in count type: 380 of 2,410, Last finished 12:40. */
  count?: string;
  /** How far, from 0 to max; the bar is drawn while it has both and is not idle or failed. */
  value?: number;
  max?: number;
  /** What the work is doing now, in mute: the folder, the batch. */
  now?: string;
  /** Its own buttons at the right of the name, small: the pause toggle (Pause or a pressed Resume), Run now, 9 failed. At most three. */
  actions?: readonly UiAction[];
  /** A line under it: what failed, what happens next; in danger on a failed card. */
  children?: ComponentChildren;
}

const TONES = {
  working: "ok",
  waiting: "idle",
  held: "warn",
  paused: "warn",
  failed: "danger",
  idle: "idle",
} as const satisfies Record<JobState, Tone>;

/** The icon in place of the Status's dot: the pause sign for the owner's pause, the warning mark for a failure. */
function iconOf(state: JobState): { icon: IconName } | Record<string, never> {
  if (state === "paused") return { icon: "pause" };
  return state === "failed" ? { icon: "alert" } : {};
}

/** The most buttons a card has. */
const MOST_ACTIONS = 3;

export interface JobActionsProps {
  actions: readonly UiAction[];
}

/** The card's own small buttons, at most three. */
function JobActions({ actions }: JobActionsProps): JSX.Element | null {
  if (actions.length === 0) return null;
  return (
    <span class="ap-job__actions">
      {actions.slice(0, MOST_ACTIONS).map((a) => (
        <Button
          key={a.label}
          size="sm"
          variant={a.variant ?? "quiet"}
          {...(a.icon ? { icon: a.icon } : {})}
          {...(a.pressed === undefined ? {} : { pressed: a.pressed })}
          {...(a.title ? { title: a.title } : {})}
          onClick={a.onClick}
        >
          {a.label}
        </Button>
      ))}
    </span>
  );
}

/** How far, while the work moves or waits; null with nothing to count, idle or failed. */
function barOf(
  state: JobState,
  value: number | undefined,
  max: number | undefined,
): { value: number; max: number } | null {
  if (value === undefined || max === undefined || max <= 0) return null;
  return state === "idle" || state === "failed" ? null : { value, max };
}

/** One kind of background work: its name, its state as a Status, how far, what it does now, and its own buttons. Paused by the owner and failed stand out with a bar at the left. */
export function JobCard({
  name,
  detail,
  state = "idle",
  status,
  reason,
  count,
  value,
  max,
  now,
  actions = [],
  children,
}: JobCardProps): JSX.Element {
  const shown = barOf(state, value, max);
  return (
    <section class={cx("ap-job", `ap-job--${state}`)} aria-label={name}>
      <div class="ap-job__line">
        <span class="ap-job__name">{name}</span>
        {has(detail) ? <span class="ap-job__detail">{detail}</span> : null}
        <JobActions actions={actions} />
      </div>
      <div class="ap-job__line">
        <Status tone={TONES[state]} {...iconOf(state)} {...(has(reason) ? { detail: reason } : {})}>
          {status}
        </Status>
        {has(count) ? <span class="ap-job__count">{count}</span> : null}
      </div>
      {shown ? (
        <Progress
          value={shown.value}
          max={shown.max}
          tone={state === "working" ? "accent" : "warn"}
          aria-label={name}
        />
      ) : null}
      {has(now) ? <span class="ap-job__now">{now}</span> : null}
      {children === undefined || children === null ? null : <div class="ap-job__body">{children}</div>}
    </section>
  );
}
