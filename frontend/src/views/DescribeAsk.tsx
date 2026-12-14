// The question before pictures are described (board 97): over 100 picked
// pictures, a folder or a tag. How many, how many are described already,
// and the time at today's pace; the boxes change the ask and the count and
// the time follow them. Its button says how many will be described.

import { baseName } from "../folderpath";
import type { JSX } from "preact";
import type * as api from "../api";
import * as ask from "../describeask";
import { formatDuration, formatNumber, t } from "../i18n";
import { Checkbox, Dialog } from "../ui";

/** The pictures the ask would describe: those not described yet, or all of them when asked again. */
const toDescribe = (scope: api.DescribeScope, plan: api.DescribePlan): number =>
  scope.again ? plan.pictures : plan.pictures - plan.described;

/** "About 7 minutes of the graphics card at today's pace"; nothing while nothing is to be described. */
function timeLine(plan: api.DescribePlan, count: number): string {
  if (count === 0) return "";
  return t("describeAsk.time", { time: formatDuration(plan.seconds * 1000, "left") });
}

/** What the question says above its boxes. */
function bodyOf(scope: api.DescribeScope, plan: api.DescribePlan): string {
  const values = { count: plan.pictures, described: formatNumber(plan.described), name: plan.name };
  if (scope.kind === "dir") return t(scope.below ? "describeAsk.dir.below" : "describeAsk.dir", values);
  if (scope.kind === "tag") return t("describeAsk.tag", values);
  return t("describeAsk.files", values);
}

/** The question's title. */
function titleOf(scope: api.DescribeScope, plan: api.DescribePlan | null): string {
  const name = plan?.name ?? "";
  const leaf = baseName(name);
  if (scope.kind === "dir") return t("describeAsk.dir.title", { name: leaf });
  if (scope.kind === "tag") return t("describeAsk.tag.title", { name });
  return t("describeAsk.files.title", { count: scope.files?.length ?? 0 });
}

export interface AskBoxesProps {
  scope: api.DescribeScope;
}

/** The boxes: a folder's subfolders and its new pictures later, a tag's suggestions, and those already described again. */
function AskBoxes({ scope }: AskBoxesProps): JSX.Element {
  return (
    <div class="describe-ask__boxes">
      {scope.kind === "dir" ? (
        <Checkbox checked={scope.below} label={t("describeAsk.below")} onChange={(on) => ask.setOption("below", on)} />
      ) : null}
      {scope.kind === "tag" ? (
        <Checkbox
          checked={scope.suggested}
          label={t("describeAsk.suggested")}
          onChange={(on) => ask.setOption("suggested", on)}
        />
      ) : null}
      <Checkbox checked={scope.again} label={t("describeAsk.again")} onChange={(on) => ask.setOption("again", on)} />
      {scope.kind === "dir" ? (
        <Checkbox
          checked={scope.follow}
          label={t("describeAsk.follow")}
          onChange={(on) => ask.setOption("follow", on)}
        />
      ) : null}
    </div>
  );
}

/** The question before an ask while one is open, or nothing. */
export function DescribeAsk(): JSX.Element | null {
  const now = ask.asking.value;
  if (!now) return null;
  const { scope, plan } = now;
  const count = plan ? toDescribe(scope, plan) : 0;
  const follows = scope.kind === "dir" && scope.follow;
  return (
    <Dialog
      title={titleOf(scope, plan)}
      confirm={count === 0 && follows ? t("describeAsk.followOnly") : t("describeAsk.confirm", { count })}
      confirmDisabled={plan === null || (count === 0 && !follows)}
      cancel={t("describeAsk.cancel")}
      onConfirm={() => void ask.confirm()}
      onCancel={ask.cancel}
    >
      <p>{plan ? bodyOf(scope, plan) : t("describeAsk.counting")}</p>
      {plan && count > 0 ? <p>{timeLine(plan, count)}</p> : null}
      <AskBoxes scope={scope} />
    </Dialog>
  );
}
