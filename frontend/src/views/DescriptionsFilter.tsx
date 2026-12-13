// The filters of the Descriptions tab (board 239) in one Filter menu, each
// a menu of its own with how many it would show: Model, Described, Folder,
// Show. Those that are on are Chips beside the count, each with its way off.

import type { JSX } from "preact";
import * as api from "../api";
import { WHENS, type When } from "../descriptionsquery";
import * as dv from "../descriptionsview";
import { formatNumber, t } from "../i18n";
import { nameOf } from "../modelnames";
import * as s from "../state";
import { Chip, MenuButton, type MenuEntry } from "../ui";

/** A choice of the menu: which filter, and what of it. */
type Choice = `model:${string}` | `when:${When}` | `folder:${"all" | "here" | "pick"}` | `show:${api.Show}`;

/** A model's name in the Model menu: the one in use, "Earlier: …", or yours. */
function modelName(model: string): string {
  const c = dv.counts.value;
  if (model === "") return t("descriptions.model.all");
  if (model === api.MODEL_BY_YOU) return t("descriptions.byYou");
  const current = c?.models.find((m) => m.model === model)?.current ?? model === c?.model;
  return current ? nameOf(model) : t("descriptions.earlierModel", { name: nameOf(model) });
}

/** Model: all, each model that described pictures with its count, and yours. */
function modelItems(): MenuEntry<Choice>[] {
  const c = dv.counts.value;
  const now = dv.query.value.model;
  const item = (model: string, count: number): MenuEntry<Choice> => ({
    value: `model:${model}`,
    label: modelName(model),
    hint: formatNumber(count),
    checked: model === now,
  });
  return [
    { value: "model:", label: modelName(""), checked: now === "" },
    ...(c?.models ?? []).map((m) => item(m.model, m.count)),
    ...((c?.edited ?? 0) > 0 ? [item(api.MODEL_BY_YOU, c?.edited ?? 0)] : []),
  ];
}

/** Described: any time, today, the last 7 or 30 days. */
const whenItems = (): MenuEntry<Choice>[] =>
  WHENS.map((w) => ({
    value: `when:${w}`,
    label: t(`descriptions.when.${w}`),
    checked: w === dv.query.value.when,
  }));

/** Folder: every library folder, the open folder and below, or the one chosen. */
function folderItems(): MenuEntry<Choice>[] {
  const q = dv.query.value;
  const here = s.location.value?.dir;
  const below = (path: string): string => t("descriptions.folder.below", { path });
  return [
    { value: "folder:all", label: t("descriptions.folder.all"), checked: q.dir === 0 },
    ...(here && here.id !== q.dir && here.library ? [{ value: "folder:here" as const, label: below(here.path) }] : []),
    ...(q.dir !== 0 ? [{ value: "folder:pick" as const, label: below(q.dirPath), checked: true }] : []),
  ];
}

/** Show: described, by an earlier model, could not be described, not described yet, each with its count. */
function showItems(): MenuEntry<Choice>[] {
  const c = dv.counts.value;
  return api.SHOWS.map((show) => ({
    value: `show:${show}`,
    label: t(`descriptions.show.${show}`),
    hint: formatNumber(c?.[show] ?? 0),
    checked: show === dv.query.value.show,
  }));
}

/** Filters by what was chosen. */
function choose(choice: Choice): void {
  const [filter, value] = [choice.slice(0, choice.indexOf(":")), choice.slice(choice.indexOf(":") + 1)];
  const here = s.location.value?.dir;
  if (filter === "model") void dv.setModel(value);
  else if (choice === "folder:all") void dv.setFolder(0, "");
  else if (choice === "folder:here" && here) void dv.setFolder(here.id, here.path);
  const when = WHENS.find((w) => choice === `when:${w}`);
  if (when) void dv.setWhen(when);
  const show = api.SHOWS.find((x) => choice === `show:${x}`);
  if (show) void dv.setShow(show);
}

/** The one Filter menu. */
export function FilterMenu(): JSX.Element {
  return (
    <MenuButton<Choice>
      label={t("descriptions.filter")}
      icon="layers"
      items={[
        { label: t("descriptions.model"), items: modelItems() },
        { label: t("descriptions.when"), items: whenItems() },
        { label: t("descriptions.folder"), items: folderItems() },
        { label: t("descriptions.show"), items: showItems() },
      ]}
      onSelect={choose}
    />
  );
}

/** A filter that is on: its words, and how it is taken off. */
interface On {
  label: string;
  off: () => void;
}

/** The filters that are on. */
function filtersOn(): On[] {
  const q = dv.query.value;
  return [
    ...(q.model === "" ? [] : [{ label: modelName(q.model), off: () => void dv.setModel("") }]),
    ...(q.when === "any" ? [] : [{ label: t(`descriptions.when.${q.when}`), off: () => void dv.setWhen("any") }]),
    ...(q.dir === 0
      ? []
      : [{ label: t("descriptions.folder.below", { path: q.dirPath }), off: () => void dv.setFolder(0, "") }]),
    ...(q.show === "described"
      ? []
      : [{ label: t(`descriptions.show.${q.show}`), off: () => void dv.setShow("described") }]),
    ...(q.group === 0 ? [] : [{ label: t("descgroups.chip", { text: q.groupText }), off: () => void dv.setGroup(0) }]),
  ];
}

/** The filters that are on, each a Chip that takes it off. */
export function FilterChips(): JSX.Element {
  return (
    <>
      {filtersOn().map(({ label, off }) => (
        <Chip key={label} variant="filter" removeLabel={t("list.filter.off", { name: label })} onRemove={off}>
          {label}
        </Chip>
      ))}
    </>
  );
}
