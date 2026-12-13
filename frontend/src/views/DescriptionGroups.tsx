// The side of the Descriptions tab (board 241): the description groups as
// Look-alikes lists its groups (GroupSide), All descriptions first; while
// the groups are first made, without the text model, and with none at this
// likeness, the side says so. Only layout is written here.

import type { JSX } from "preact";
import * as api from "../api";
import * as dg from "../descriptiongroups";
import * as dv from "../descriptionsview";
import { formatNumber, t } from "../i18n";
import { openModels } from "../tabs";
import { Button, Heading, Icon, Status } from "../ui";
import { GroupRow, GroupSide, type TauBar } from "./GroupSide";
import { alikeText } from "./similarText";

/** The side at the left of the tab. */
export function DescriptionGroupSide(): JSX.Element {
  if (dg.failed.value === api.REASON_NO_TEXT_MODEL) return <NoTextModel />;
  const list = dg.groups.value;
  if (list === null) return <SideNote>{dg.loadFailed.value ? null : <Reading />}</SideNote>;
  return (
    <GroupSide
      title={t("descgroups.title")}
      count={t("lookalikes.count", {
        groups: t("lookalikes.groups", { count: dg.total.value }),
        files: t("descgroups.pictures", { count: dg.filesInGroups.value }),
      })}
      lead={t("descgroups.body")}
      bar={bar()}
      order={dg.order.value}
      onOrder={(o) => void dg.setOrder(o)}
      listLabel={t("descgroups.list")}
      left={dg.total.value - list.length}
      page={dg.PAGE}
      onMore={() => void dg.more()}
      foot={
        list.length === 0 ? <span class="hint">{t("descgroups.none", { alike: alikeText(dg.tau.value) })}</span> : null
      }
    >
      <AllRow />
      {list.map((g) => (
        <DescriptionGroupRow key={g.id} group={g} />
      ))}
    </GroupSide>
  );
}

/** Tighter and Looser on the description groups. */
const bar = (): TauBar => ({
  tau: dg.tau.value,
  moving: dg.moving.value,
  tightest: dg.atTightest(),
  loosest: dg.atLoosest(),
  onTighter: () => void dg.tighter(),
  onLooser: () => void dg.looser(),
});

/** All descriptions: the list without a group. */
function AllRow(): JSX.Element {
  const described = dv.counts.value?.described ?? 0;
  return (
    <GroupRow
      lead={
        <span class="groupside__all">
          <Icon name="layers" />
        </span>
      }
      count={t("descgroups.all.count", { count: described, described: formatNumber(described) })}
      hint={t("descgroups.all")}
      selected={dg.chosen() === 0}
      label={t("descgroups.all")}
      onChoose={() => void dg.choose(null)}
    />
  );
}

export interface DescriptionGroupRowProps {
  group: api.DescriptionGroup;
}

/** One group: three of its pictures, how many and how alike, and the description it is named by. */
function DescriptionGroupRow({ group }: DescriptionGroupRowProps): JSX.Element {
  return (
    <GroupRow
      files={[group.show, ...group.others]}
      count={t("descgroups.row", { count: group.size, alike: alikeText(group.alike) })}
      hint={group.text}
      selected={dg.chosen() === group.id}
      label={t("descgroups.choose", { text: group.text })}
      onChoose={() => void dg.choose(group)}
    />
  );
}

/** While the groups are read: the note, and that the list at the right works all along (board 241). */
function Reading(): JSX.Element {
  return (
    <div class="groupside__note">
      <Status tone="warn">{t("descgroups.reading")}</Status>
      <span class="hint">{t("descgroups.reading.hint")}</span>
    </div>
  );
}

export interface SideNoteProps {
  children: JSX.Element | null;
}

/** The side's heading over a note in place of the groups. */
function SideNote({ children }: SideNoteProps): JSX.Element {
  return (
    <section class="panel tool__side groupside" aria-label={t("descgroups.title")}>
      <Heading title={t("descgroups.title")}>{t("descgroups.body")}</Heading>
      {children}
    </section>
  );
}

/** Without the text model: what the groups need, and the way to Models. */
function NoTextModel(): JSX.Element {
  return (
    <SideNote>
      <div class="groupside__note">
        <span>{t("descgroups.needs")}</span>
        <Button size="sm" onClick={openModels}>
          {t("tabstate.openModels")}
        </Button>
      </div>
    </SideNote>
  );
}
