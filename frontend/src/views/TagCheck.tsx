// The strip of Find images for this tag (board 91, 6 to 8): what the
// description model's check of the tag's best matches would take, with the
// one button that starts it; why it cannot run; the bar while it runs; the
// Banner after. The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { CheckProgress, SuggestPlan } from "../api";
import { heldFor } from "../holds";
import { t } from "../i18n";
import * as suggesting from "../suggesting";
import * as tagcheck from "../tagcheck";
import * as tagging from "../tagging";
import { openModels } from "../tabs";
import { Banner, Button, Progress } from "../ui";
import { aboutText } from "./workText";

export interface TagCheckProps {
  /** The tag whose images are shown. */
  tag: number;
  /** Its name, as shown. */
  name: string;
}

/** The strip under the heading, by the tag's check: offered, refused, running or done; nothing before its plan is read. */
export function TagCheck({ tag, name }: TagCheckProps): JSX.Element | null {
  useEffect(() => void tagcheck.read(tag), [tag]);
  const shown = tagcheck.shownFor(tag);
  const p = suggesting.progress.value;
  if (shown === "running" && p) return <Checking progress={p} />;
  if (shown === "done") return <Checked tag={tag} name={name} count={tagcheck.started.value?.queued ?? 0} />;
  const plan = tagcheck.plan.value;
  if (!plan || plan.tag !== tag) return null;
  if ("refusal" in plan) return <Refused tag={tag} name={name} refusal={plan.refusal} />;
  return <Offer tag={tag} name={name} plan={plan.plan} />;
}

export interface OfferProps {
  tag: number;
  /** Its name, as shown. */
  name: string;
  plan: SuggestPlan;
}

/** What the check would take, and the button that starts it; when every one was looked at, the way to their suggestions. */
function Offer({ tag, name, plan }: OfferProps): JSX.Element {
  if (plan.files === 0)
    return (
      <Strip
        text={t("tagcheck.allChecked")}
        action={t("tagcheck.review")}
        onAction={() => suggesting.showSuggested(true, tag)}
      />
    );
  return (
    <div class="tagcheck">
      <span class="tagcheck__text">
        {t("tagcheck.offer", { count: plan.files })}{" "}
        <span class="hint">{t("tagcheck.time", { time: aboutText(plan.seconds) })}</span>
      </span>
      <Button size="sm" icon="book" onClick={() => void tagcheck.check(tag)}>
        {t("tagcheck.check", { name })}
      </Button>
    </div>
  );
}

export interface RefusedProps {
  tag: number;
  name: string;
  refusal: tagcheck.Refusal;
}

/** Why the check cannot run, muted, with the one way on. */
function Refused({ tag, name, refusal }: RefusedProps): JSX.Element {
  if (refusal === "noModel")
    return <Strip text={t("tagcheck.noModel")} action={t("tagcheck.models")} onAction={openModels} />;
  const described = tagging.tagById(tag);
  return (
    <Strip
      text={t("tagcheck.notDescribed", { name })}
      action={t("tagcheck.describe")}
      onAction={() => described && tagging.describe(described)}
    />
  );
}

export interface StripProps {
  text: string;
  action: string;
  onAction: () => void;
}

/** One muted line and one plain button on the raised ground. */
function Strip({ text, action, onAction }: StripProps): JSX.Element {
  return (
    <div class="tagcheck">
      <span class="tagcheck__text hint">{text}</span>
      <Button size="sm" variant="plain" onClick={onAction}>
        {action}
      </Button>
    </div>
  );
}

export interface CheckingProps {
  progress: CheckProgress;
}

/** The bar while the checks run: the time left and the models' pause; held, paused or waiting in warn, in the Queue's words. */
function Checking({ progress: p }: CheckingProps): JSX.Element {
  const counts = { done: p.done, total: p.total };
  if (p.state !== "working")
    return (
      <div class="tagcheck tagcheck--column">
        <Progress
          value={p.done}
          max={p.total}
          tone="warn"
          label={t("tagcheck.progressHeld", { ...counts, state: stateWords(p) })}
        />
      </div>
    );
  return (
    <div class="tagcheck tagcheck--column">
      <Progress
        value={p.done}
        max={p.total}
        label={t("tagcheck.progress", { ...counts, time: aboutText(p.seconds) })}
      />
      <div class="tagcheck__actions">
        <Button size="sm" variant="plain" icon="pause" onClick={() => void suggesting.pauseModels()}>
          {t("lines.models.pause")}
        </Button>
      </div>
    </div>
  );
}

/** Why the checks do not run now, in the Queue's words. */
const stateWords = (p: CheckProgress): string => (p.state === "waiting" ? t("lines.state.waiting") : heldFor(p.reason));

export interface CheckedProps {
  tag: number;
  name: string;
  count: number;
}

/** After the check: how many it looked at, and the way to the suggestions. */
function Checked({ tag, name, count }: CheckedProps): JSX.Element {
  return (
    <Banner action={t("tagcheck.review")} onAction={() => suggesting.showSuggested(true, tag)}>
      {t("tagcheck.done", { count, name })}
    </Banner>
  );
}
