// Settings › Extensions (board 189): what an extension is, the switch for
// all, Add (from a file, a folder or an address, each typed in the app's own
// dialog), the filters and the list, one Table; a row opens the extension's
// page (board 191). Go checks every rule; the only markup written here is
// layout.

import type { JSX } from "preact";
import { useEffect, useState } from "preact/hooks";
import type { Extension } from "../api";
import * as x from "../extensions";
import { FILTERS, attentionCount, shownBy, type Filter } from "../extensionstate";
import { compareText, formatNumber, t } from "../i18n";
import * as s from "../state";
import { Banner, EmptyState, Heading, MenuButton, SegmentedControl, SettingRow, Switch, Table } from "../ui";
import type { ChooseHow, MenuEntry, Point, TableColumn, TableRow } from "../ui";
import * as m from "../market";
import * as mu from "../marketupdates";
import { ExtensionDialogs } from "./ExtensionDialogs";
import { MarketBrowse } from "./MarketBrowse";
import { MarketUpdates } from "./MarketUpdates";
import { ExtensionPage } from "./ExtensionPage";
import { LeastLevel } from "./LeastLevel";
import { VersionDialogs } from "./ExtensionVersions";
import { ExtensionName, ExtensionStatus, ExtensionTrust } from "./ExtensionParts";
import { MenuAt } from "./MenuAt";
import { RefusedBanner } from "./RefusedBanner";

/** The section: the list, or an extension's page in its place; the list is kept up to date app-wide (extensions.ts). */
export function ExtensionsSection(): JSX.Element {
  const e = x.byId(x.shown.value);
  useEffect(() => x.leave, []); // left, no page is shown: its calls are not read while Settings is away
  return (
    <section class="settings__section">
      {e ? <ExtensionPage key={e.id} e={e} /> : <ExtensionList />}
      <ExtensionDialogs />
      <VersionDialogs />
    </section>
  );
}

/** The section's head and its segments (board 207): Installed, Browse, Updates with its count. */
function ExtensionList(): JSX.Element {
  const seg = m.segment.value;
  const updates = mu.updates.value?.updates.length ?? 0;
  return (
    <>
      <div class="extensions__top">
        <Heading level={1} title={t("settings.section.extensions")}>
          {t("ext.lead")}
        </Heading>
        <SegmentedControl
          aria-label={t("settings.section.extensions")}
          options={SEGMENTS.map((value) => ({
            value,
            label:
              value === "updates" && updates > 0
                ? t("market.segment.updatesCount", { count: updates })
                : t(`market.segment.${value}`),
          }))}
          value={seg}
          onChange={(next) => void openSegment(next)}
        />
      </div>
      {seg === "installed" ? <InstalledPart /> : seg === "browse" ? <MarketBrowse /> : <MarketUpdates />}
    </>
  );
}

/** The segments, in their order. */
const SEGMENTS: readonly m.Segment[] = ["installed", "browse", "updates"];

/** Opens a segment; Updates reads the sources the installed extensions came from. */
async function openSegment(next: m.Segment): Promise<void> {
  await m.openSegment(next);
  if (next === "updates") await mu.checkUpdates();
}

/** Installed: the refusals, the switch for all, and the list once it is read. */
function InstalledPart(): JSX.Element {
  const l = x.list.value;
  return (
    <>
      <RefusedBanner title={t("ext.refused")} error={x.refused.value} onDismiss={x.dismiss} />
      <RefusedBanner title={t("ext.failed")} error={x.failed.value} onDismiss={() => void x.load()} />
      {l !== null ? <AllSwitch on={l.on} /> : null}
      {l !== null && !l.on ? (
        <Banner tone="info" action={t("ext.all.switchOn")} onAction={() => void x.switchAll(true)}>
          {t("ext.all.offBanner")}
        </Banner>
      ) : null}
      {l !== null ? <Installed list={l.extensions} /> : null}
      {l !== null && l.extensions.length > 0 ? <LeastLevel least={l.minLevel} list={l.extensions} /> : null}
    </>
  );
}

export interface AllSwitchProps {
  on: boolean;
}

/** Extensions on: the one switch for all, with what off does under it. */
function AllSwitch({ on }: AllSwitchProps): JSX.Element {
  return (
    <SettingRow
      title={t("ext.all")}
      hint={t("ext.all.hint")}
      controlId="ext-all"
      control={<Switch checked={on} onChange={(next) => void x.switchAll(next)} />}
    />
  );
}

/** Add's menu: from a file, from a folder, by address. */
const addItems = (): MenuEntry<x.AddWay>[] => x.ADD_WAYS.map((value) => ({ value, label: t(`ext.add.${value}`) }));

/** Opens Add's dialog; the folder's way starts with the folder open in the browser. */
const startAdd = (way: x.AddWay): void => x.startAdd(way, s.location.value?.dir.path ?? "");

export interface InstalledProps {
  list: readonly Extension[];
}

/** Installed: its count, Add, the filters and the Table; the first time, the empty state with Add from a file. */
function Installed({ list }: InstalledProps): JSX.Element {
  if (list.length === 0) {
    return (
      <EmptyState
        icon="extension"
        title={t("ext.empty.title")}
        action={t("ext.add.file")}
        onAction={() => startAdd("file")}
      >
        {t("ext.empty.body")}
      </EmptyState>
    );
  }
  return (
    <div class="settings__part">
      <Heading level={2} title={t("ext.installed")} count={formatNumber(list.length)} />
      <div class="extensions__bar">
        <MenuButton
          label={t("ext.add")}
          icon="plus"
          items={addItems()}
          onSelect={startAdd}
          aria-label={t("ext.add.label")}
        />
        <SegmentedControl
          aria-label={t("ext.filter.label")}
          options={FILTERS.map((value) => ({ value, label: filterLabel(value, list) }))}
          value={x.filter.value}
          onChange={(next) => (x.filter.value = next)}
        />
      </div>
      <ExtensionTable list={list} />
      <p class="hint">{t("ext.privacy")}</p>
    </div>
  );
}

/** A filter's words; Needs attention with its count. */
function filterLabel(f: Filter, list: readonly Extension[]): string {
  if (f !== "attention") return t(`ext.filter.${f}`);
  const n = attentionCount(list, x.allOn.value);
  return n > 0 ? t("ext.filter.attentionCount", { count: n }) : t("ext.filter.attention");
}

type Column = "name" | "version" | "trust" | "state";

const columns = (): readonly TableColumn<Column>[] => [
  { key: "name", label: t("ext.col.name"), width: "minmax(0, 1.3fr)" },
  { key: "version", label: t("ext.col.version"), width: "12ch", mono: true },
  { key: "trust", label: t("ext.col.trust"), width: "minmax(0, 1.2fr)" },
  { key: "state", label: t("ext.col.state"), width: "minmax(0, 1.7fr)" },
];

/** A row: the icon and name, the version, the trust, the state; the danger bar after failures, warn when it changed. */
function draw(e: Extension): TableRow {
  const off = e.off === "failures" || e.off === "revoked" ? "danger" : e.off === "changed" ? "warn" : undefined;
  return {
    key: e.id,
    ...(off !== undefined ? { tone: off } : {}),
    cells: [
      { text: <ExtensionName e={e} /> },
      { text: e.version, mono: true },
      { text: <ExtensionTrust e={e} /> },
      { text: <ExtensionStatus e={e} /> },
    ],
  };
}

/** The menu of a row, where it was asked for. */
interface RowMenu {
  e: Extension;
  at: Point;
}

export interface ExtensionTableProps {
  list: readonly Extension[];
}

/** The Table of the extensions the filter shows, by name; a click or Enter opens one, not the arrow keys; its menu switches or removes it. */
function ExtensionTable({ list }: ExtensionTableProps): JSX.Element {
  const [menu, setMenu] = useState<RowMenu | null>(null);
  const allOn = x.allOn.value;
  const rows = list
    .filter((e) => shownBy(x.filter.value, e, allOn))
    .sort((a, b) => compareText(x.nameOf(a), x.nameOf(b)));
  const choose = (e: Extension, _extend: boolean, how: ChooseHow): void => {
    if (how === "press") x.open(e.id);
  };
  return (
    <>
      <Table
        aria-label={t("ext.table")}
        columns={columns()}
        rows={rows}
        draw={draw}
        sort={{ key: "name", dir: "ascending" }}
        onChoose={choose}
        onOpen={(e) => x.open(e.id)}
        onContextMenu={(e, at) => setMenu({ e, at })}
        empty={{ title: t("ext.filter.none") }}
        sticky
      />
      {menu ? <RowMenuView menu={menu} onClose={() => setMenu(null)} /> : null}
    </>
  );
}

type RowAction = "open" | "switch" | "remove";

export interface RowMenuViewProps {
  menu: RowMenu;
  onClose: () => void;
}

/** A row's menu (board 189, 8): Open, Switch on or off (greyed while all are off, as the page's switch), Remove…. */
function RowMenuView({ menu, onClose }: RowMenuViewProps): JSX.Element {
  const { e } = menu;
  const items: MenuEntry<RowAction>[] = [
    { value: "open", label: t("ext.menu.open") },
    {
      value: "switch",
      label: t(e.on ? "ext.menu.switchOff" : "ext.menu.switchOn"),
      ...(x.allOn.value ? {} : { disabled: true }),
    },
    "-",
    { value: "remove", label: t("ext.menu.remove"), danger: true },
  ];
  const act = (a: RowAction): void => {
    if (a === "open") x.open(e.id);
    else if (a === "switch" && x.allOn.value) void x.switchOne(e.id, !e.on);
    else x.startRemove(e.id);
  };
  return <MenuAt at={menu.at} label={x.nameOf(e)} items={items} onSelect={act} onClose={onClose} />;
}
