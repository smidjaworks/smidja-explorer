// Installed in the Extensions tab (board 224): the head with its count and
// Add, the trust line, the summary, one ExtensionCard row per extension
// with its own switch and Open, and More to discover under a short list;
// none yet, an EmptyState pointing to Discover with the first extensions
// of the lists read. While every extension is off a Banner leads the
// list. Up and Down move between the rows, Space switches the row's
// extension. The only markup written here is layout.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { Extension } from "../api";
import * as x from "../extensions";
import { waitingUpdates } from "../extensionsview";
import { compareText, formatNumber, t } from "../i18n";
import { listedUpdate } from "../marketupdates";
import * as s from "../state";
import { openExtensions } from "../tabs";
import { Banner, Button, EmptyState, ExtensionCard, Heading, MenuButton, useNarrow } from "../ui";
import type { MenuEntry, Point } from "../ui";
import { takeFocus } from "../ui/focus";
import { iconOf } from "./ExtensionParts";
import { ExtensionsMore, ExtensionsStarters } from "./ExtensionsMore";
import { TrustLine } from "./ExtensionsTrust";
import { installedSummary, rowLine, rowState } from "./installedText";
import { MenuAt } from "./MenuAt";
import { RefusedBanner } from "./RefusedBanner";

/** Under this width a row drops its line (board 227). */
const NARROW_PX = 720;

/** Installed: the refusals, the head, and the list or the empty state once the list is read. */
export function ExtensionsInstalled(): JSX.Element {
  const l = x.list.value;
  return (
    <>
      <RefusedBanner title={t("ext.refused")} error={x.refused.value} onDismiss={x.dismiss} />
      <RefusedBanner title={t("ext.failed")} error={x.failed.value} onDismiss={() => void x.load()} />
      <InstalledHead count={l?.extensions.length ?? 0} />
      <TrustLine />
      {l !== null && !l.on && l.extensions.length > 0 ? (
        <Banner tone="warn" action={t("ext.all.switchOn")} onAction={() => void x.switchAll(true)}>
          {t("ext.all.offBanner")}
        </Banner>
      ) : null}
      {l === null ? null : l.extensions.length === 0 ? <InstalledNone /> : <InstalledList list={l.extensions} />}
    </>
  );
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

/** None installed yet: what an extension is, Open Discover, the first ones listed, and Add from a file. */
function InstalledNone(): JSX.Element {
  return (
    <>
      <EmptyState
        icon="extension"
        title={t("ext.empty.title")}
        action={t("extab.openDiscover")}
        onAction={() => openExtensions("discover")}
      >
        {t("ext.empty.body")}
      </EmptyState>
      <ExtensionsStarters />
      <div class="extensions__bar">
        <span class="hint">{t("extab.empty.fromFile")}</span>
        <Button variant="plain" size="sm" icon="plus" onClick={() => startAdd("file")}>
          {t("extab.addFile")}
        </Button>
      </div>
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
  /** Under 720 px: no line. */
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
      {...(narrow ? {} : { summary: rowLine(e, allOn) })}
      state={status.state}
      stateLabel={status.label}
      toggle={{
        checked: e.on,
        label: t("extab.row.switch", { name }),
        onChange: (on) => void x.switchOne(e.id, on),
        ...(allOn && e.off !== "revoked" ? {} : { disabled: true, reason: t("extab.row.switchLocked") }),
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

/** A row's menu (board 189, 8): Open, Switch on or off (greyed while all are off), Remove…. */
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
