// Installed in the Extensions tab (board 224): the head with its count and
// Add, the trust line, the summary, one ExtensionCard row per extension
// with its own switch and Open, and More to discover under a short list;
// none yet, an EmptyState pointing to Discover with the first extensions
// of the lists read, or to Sources while no source is readable. While the
// list is read a TabState says so; a read that failed is LoadFailed with
// Try again (board 75). While every extension is off a Banner leads the
// list. Up and Down move between the rows, Space switches the row's
// extension. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Extension } from "../api";
import * as x from "../extensions";
import { waitingUpdates } from "../extensionsview";
import { compareText, formatNumber, t } from "../i18n";
import * as m from "../market";
import { readable } from "../marketstate";
import { listedUpdate } from "../marketupdates";
import * as s from "../state";
import { openExtensions } from "../tabs";
import { BREAK_NARROW, Banner, EmptyState, ExtensionCard, Heading, MenuButton, TabState, useNarrow } from "../ui";
import type { MenuEntry, Point } from "../ui";
import { takeFocus } from "../ui/focus";
import { iconOf, pictureOf } from "./ExtensionParts";
import { ExtensionsMore, ExtensionsStarters, startersShown } from "./ExtensionsMore";
import { TrustLine } from "./ExtensionsTrust";
import { installedSummary, rowLine, rowState } from "./installedText";
import { MenuAt } from "./MenuAt";
import { TabFailed } from "./ToolTab";

/** Under this width a row drops its line (board 227). */
const NARROW_PX = BREAK_NARROW;

/** Installed: the head, and the list or the empty state once the list is read. */
export function ExtensionsInstalled(): JSX.Element {
  const l = x.list.value;
  return (
    <>
      {x.failed.value ? (
        <TabFailed title={t("ext.failed")} error={x.failed.value} onRetry={() => void x.load()} />
      ) : null}
      <InstalledHead count={l?.extensions.length ?? 0} />
      <TrustLine />
      {l !== null && !l.on && l.extensions.length > 0 ? (
        <Banner tone="warn" action={t("ext.all.switchOn")} onAction={() => void x.switchAll(true)}>
          {t("ext.all.offBanner")}
        </Banner>
      ) : null}
      <InstalledBody />
    </>
  );
}

/** The list, none yet, or while it is first read, the note; nothing in its place when that read failed. */
function InstalledBody(): JSX.Element | null {
  const l = x.list.value;
  if (l === null) return x.failed.value ? null : <TabState state="loading" title={t("ext.reading")} />;
  return l.extensions.length === 0 ? <InstalledNone /> : <InstalledList list={l.extensions} />;
}

export interface InstalledHeadProps {
  count: number;
}

/** Add's menu: from a file, from a folder, by address. */
const addItems = (): MenuEntry<x.AddWay>[] => x.ADD_WAYS.map((value) => ({ value, label: t(`ext.add.${value}`) }));

/** Opens Add's dialog; the folder's way starts with the folder open in the browser. */
export const startAdd = (way: x.AddWay): void => x.startAdd(way, s.location.value?.dir.path ?? "");

/** Installed with its count, and Add at its end. */
function InstalledHead({ count }: InstalledHeadProps): JSX.Element {
  return (
    <Heading
      level={1}
      title={t("extab.installed")}
      {...(count > 0 ? { count: formatNumber(count) } : {})}
      end={
        <MenuButton
          label={t("ext.add")}
          icon="plus"
          items={addItems()}
          onSelect={startAdd}
          aria-label={t("ext.add.label")}
        />
      }
    />
  );
}

/** The sources were read and none on is readable: Discover has nothing to show. */
function noSource(): boolean {
  const state = m.state.value;
  return state !== null && !state.sources.some(readable);
}

/** The empty state's body and button: the starters below, Discover, or with no source readable, Sources (board 224). */
function noneWays(): { body: string; action: string; onAction: () => void } {
  if (noSource())
    return { body: t("ext.empty.bodyNoSource"), action: t("market.openSources"), onAction: m.openSources };
  const discover = { action: t("extab.openDiscover"), onAction: () => openExtensions("discover") };
  return { body: t(startersShown() ? "ext.empty.body" : "ext.empty.bodyDiscover"), ...discover };
}

/** None installed yet: what an extension is, its way on, and the first ones listed; Add in the head and the column add from a file. */
function InstalledNone(): JSX.Element {
  const { body, action, onAction } = noneWays();
  return (
    <>
      <EmptyState icon="extension" title={t("ext.empty.title")} action={action} onAction={onAction}>
        {body}
      </EmptyState>
      {noSource() ? null : <ExtensionsStarters />}
    </>
  );
}

export interface InstalledListProps {
  list: readonly Extension[];
}

/** The menu of a row, where it was asked for. */
interface RowMenu {
  e: Extension;
  at: Point;
}

/** The summary, the rows by name, and More to discover. */
function InstalledList({ list }: InstalledListProps): JSX.Element {
  const [menu, setMenu] = useState<RowMenu | null>(null);
  const [ref, narrow] = useNarrow<HTMLDivElement>(NARROW_PX);
  const rows = [...list].sort((a, b) => compareText(x.nameOf(a), x.nameOf(b)));
  return (
    <>
      <p class="hint">{installedSummary(list, waitingUpdates.value)}</p>
      <div ref={ref} class="extab__rows" role="list" aria-label={t("ext.table")} onKeyDown={rowKeys}>
        {rows.map((e) => (
          <div
            key={e.id}
            role="listitem"
            onContextMenu={(ev) => {
              ev.preventDefault();
              setMenu({ e, at: { x: ev.clientX, y: ev.clientY } });
            }}
          >
            <InstalledRow e={e} narrow={narrow} />
          </div>
        ))}
      </div>
      {menu ? <RowMenuView menu={menu} onClose={() => setMenu(null)} /> : null}
      <ExtensionsMore />
    </>
  );
}

export interface InstalledRowProps {
  e: Extension;
  /** Under the narrow breakpoint: no line. */
  narrow: boolean;
}

/** One extension: its mark, name, publisher and version, the line, its one Status, its switch and Open. */
function InstalledRow({ e, narrow }: InstalledRowProps): JSX.Element {
  const allOn = x.allOn.value;
  const name = x.nameOf(e);
  const status = rowState(e, allOn, listedUpdate(e.id));
  return (
    <ExtensionCard
      layout="list"
      name={name}
      {...(e.publisher.name !== "" ? { publisher: e.publisher.name } : {})}
      version={e.version}
      icon={iconOf(e)}
      {...pictureOf(e)}
      {...(narrow ? {} : { summary: rowLine(e, allOn) })}
      state={status.state}
      stateLabel={status.label}
      toggle={{
        checked: e.on,
        label: t("extab.row.switch", { name }),
        onChange: (on) => void x.switchOne(e.id, on),
        ...(switchable(e) ? {} : { disabled: true, reason: t("extab.row.switchLocked") }),
      }}
      action={t("extab.row.open")}
      onAction={() => x.open(e.id)}
      onOpen={() => x.open(e.id)}
      muted={!e.on || !allOn}
    />
  );
}

/** The rows' presses: Up and Down move between them, Space switches the one with the focus. */
function rowKeys(event: KeyboardEvent): void {
  const row = event.target instanceof HTMLElement ? event.target.closest<HTMLElement>("[role=listitem]") : null;
  if (!row || event.ctrlKey || event.altKey || event.metaKey) return;
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    const next = event.key === "ArrowDown" ? row.nextElementSibling : row.previousElementSibling;
    takeFocus(next?.querySelector<HTMLElement>(".ap-extcard__open"));
    event.preventDefault();
  } else if (event.key === " " && event.target instanceof HTMLElement && event.target.matches(".ap-extcard__open")) {
    row.querySelector<HTMLElement>("[role=switch]")?.click();
    event.preventDefault();
  }
}

type RowAction = "open" | "switch" | "remove";

export interface RowMenuViewProps {
  menu: RowMenu;
  onClose: () => void;
}

/** Whether an extension's own switch may be used: not while all are off, nor once its version or its key was revoked. */
const switchable = (e: Extension): boolean => x.allOn.value && e.off !== "revoked";

/** A row's menu (board 189, 8): Open, Switch on or off (greyed as the row's switch is), Remove…. */
function RowMenuView({ menu, onClose }: RowMenuViewProps): JSX.Element {
  const { e } = menu;
  const items: MenuEntry<RowAction>[] = [
    { value: "open", label: t("ext.menu.open") },
    {
      value: "switch",
      label: t(e.on ? "ext.menu.switchOff" : "ext.menu.switchOn"),
      ...(switchable(e) ? {} : { disabled: true }),
    },
    "-",
    { value: "remove", label: t("ext.menu.remove"), danger: true },
  ];
  const act = (a: RowAction): void => {
    if (a === "open") x.open(e.id);
    else if (a === "switch") void x.switchOne(e.id, !e.on);
    else x.startRemove(e.id);
  };
  return <MenuAt at={menu.at} label={x.nameOf(e)} items={items} onSelect={act} onClose={onClose} />;
}
