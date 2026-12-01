// Copy files from subfolders on screen (design board 55): the look, shown
// after a second; what will happen, with the answer for taken names chosen
// ahead; and nothing to copy. The copy itself is board 23's transfer.

import type { JSX } from "preact";
import type { CopyUpPlan, TakenChoice } from "../api";
import * as cu from "../copyup";
import { formatSize, t } from "../i18n";
import { Dialog, Progress, PropertyList, SegmentedControl } from "../ui";

const TAKEN: readonly TakenChoice[] = ["ask", "keep_both", "skip"];

/** The dialog of the copy from subfolders that is under way, or nothing. */
export function CopyUpDialogs(): JSX.Element | null {
  const now = cu.now.value;
  if (!now) return null;
  if (now.phase === "looking") {
    if (!now.shown) return null;
    return <CopyUpLook name={now.folder.name} done={now.done} total={now.total} />;
  }
  if (now.phase === "nothing") return <NothingToCopy plan={now.plan} />;
  return <CopyUpConfirm plan={now.plan} />;
}

export interface CopyUpLookProps {
  name: string;
  done: number;
  total: number;
}

/** Go looks through the subfolders: Hide keeps it going, Stop ends it. */
function CopyUpLook({ name, done, total }: CopyUpLookProps): JSX.Element {
  const label = total > 0 ? t("copyUp.looking.count", { done, count: total }) : t("copyUp.looking.counting");
  return (
    <Dialog
      title={t("copyUp.looking.title", { name })}
      confirm={t("transfer.hide")}
      cancel={t("copyUp.stop")}
      onConfirm={cu.hide}
      onCancel={cu.stop}
      onClose={cu.hide}
    >
      <Progress value={done} max={Math.max(total, 1)} label={label} />
      <p class="hint">{t("copyUp.looking.text", { name })}</p>
    </Dialog>
  );
}

export interface CopyUpPlanProps {
  plan: CopyUpPlan;
}

/** What the plan does, line by line. */
function planItems(plan: CopyUpPlan): { label: string; value: string }[] {
  const items = [
    { label: t("copyUp.found"), value: t("copyUp.found.value", { count: plan.found, folders: plan.subfolders }) },
    { label: t("copyUp.copied"), value: t("copyUp.copied.value", { count: plan.copy, size: formatSize(plan.bytes) }) },
  ];
  if (plan.same > 0)
    items.push({ label: t("copyUp.skipped"), value: t("copyUp.skipped.value", { count: plan.same, name: plan.name }) });
  if (plan.taken > 0) items.push({ label: t("copyUp.taken"), value: t("copyUp.taken.value", { count: plan.taken }) });
  if (plan.leftOut > 0)
    items.push({ label: t("copyUp.leftOut"), value: t("copyUp.leftOut.value", { count: plan.leftOut }) });
  return items;
}

/** What will happen, before anything is copied; the answer for taken names is chosen here. */
function CopyUpConfirm({ plan }: CopyUpPlanProps): JSX.Element {
  return (
    <Dialog
      title={t("copyUp.confirm.title", { count: plan.copy, name: plan.name })}
      confirm={t("copyUp.confirm.go", { count: plan.copy })}
      cancel={t("copyUp.cancel")}
      onConfirm={() => void cu.confirm()}
      onCancel={cu.close}
    >
      <PropertyList items={planItems(plan)} />
      <div class="copy-up__taken">
        <span>{t("copyUp.whenTaken")}</span>
        <SegmentedControl<TakenChoice>
          fill
          aria-label={t("copyUp.whenTaken")}
          options={TAKEN.map((value) => ({ value, label: t(`copyUp.taken.${value}`) }))}
          value={cu.taken.value}
          onChange={(next) => (cu.taken.value = next)}
        />
      </div>
      <p class="hint">{t("copyUp.stays")}</p>
    </Dialog>
  );
}

/** Nothing to copy: every file is there already, or the subfolders hold none. */
function NothingToCopy({ plan }: CopyUpPlanProps): JSX.Element {
  const text =
    plan.found > 0 ? t("copyUp.nothing.same", { count: plan.subfolders, name: plan.name }) : t("copyUp.nothing.empty");
  return (
    <Dialog
      title={t("copyUp.nothing.title", { name: plan.name })}
      confirm={t("copyUp.close")}
      onConfirm={cu.close}
      onClose={cu.close}
    >
      {text}
    </Dialog>
  );
}
