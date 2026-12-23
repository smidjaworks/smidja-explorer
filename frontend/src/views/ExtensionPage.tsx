// An installed extension's page in the Extensions tab (board 226, frame
// 3), laid out by ExtensionLayout as Discover's page is: the head with
// Open, the switch and Remove…; the notice of a state that needs the
// owner (board 191, states 1 to 5) under it; what it does, the
// files it draws (board 249) and its permissions and scope at the left; who made it, what it needs and its
// version at the right; then its settings, Activity (its latest calls)
// and Check (Test, board 194) below. The only markup written here is
// layout.

import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import { formatDateTime, t } from "../i18n";
import { groupedKey } from "../extensionstate";
import { Button, Heading, PermissionList, PropertyList, Switch, type PropertyItem } from "../ui";
import { ExtensionActivity, ExtensionCheck } from "./ExtensionActivity";
import {
  Contacts,
  ExtensionStatus,
  ExtensionTrust,
  iconOf,
  pictureOf,
  WhatItStarts,
  type ExtensionPartProps,
} from "./ExtensionParts";
import { ExtensionBackground } from "./ExtensionBackground";
import { ExtensionFormats } from "./ExtensionFormats";
import { ExtensionLayout } from "./ExtensionLayout";
import { ExtensionOpen } from "./ExtensionOpen";
import { ExtensionScope } from "./ExtensionScope";
import { ExtensionSettingsPlace } from "./ExtensionSettingsPlace";
import { ExtensionStateBanner } from "./ExtensionStateBanner";
import { ExtensionVersion } from "./ExtensionVersions";
import { FOLD_AT, permissionGroups, permissionSummary, permissionWords } from "./extensionText";

export interface ExtensionPageProps {
  e: Extension;
}

/** The page of one extension, in place of the list. */
export function ExtensionPage({ e }: ExtensionPageProps): JSX.Element {
  return (
    <>
      <div>
        <Button variant="plain" size="sm" icon="arrow-left" onClick={() => void x.back()}>
          {t("ext.back")}
        </Button>
      </div>
      <ExtensionLayout
        icon={iconOf(e)}
        {...pictureOf(e)}
        title={x.nameOf(e)}
        meta={sourceMeta(e)}
        marks={<Marks e={e} />}
        action={<PageAction e={e} />}
        notices={<Notices e={e} />}
        left={<PageLeft e={e} />}
        right={<PageRight e={e} />}
      />
      <ExtensionSettingsPlace e={e} />
      <ExtensionActivity e={e} />
      <ExtensionCheck e={e} />
    </>
  );
}

/** Its trust and its state. */
function Marks({ e }: ExtensionPartProps): JSX.Element {
  return (
    <div class="extensions__marks">
      <ExtensionTrust e={e} />
      <ExtensionStatus e={e} />
    </div>
  );
}

/** The head's end: Open with the switch On beside it, and Remove… under them. */
function PageAction({ e }: ExtensionPartProps): JSX.Element {
  const allOn = x.allOn.value;
  return (
    <>
      <div class="extensions__marks">
        <ExtensionOpen e={e} />
        <Switch
          label={t("ext.on")}
          checked={e.on}
          disabled={!allOn || e.off === "revoked"}
          onChange={(on) => void x.switchOne(e.id, on)}
        />
      </div>
      <Button size="sm" onClick={() => x.startRemove(e.id)}>
        {t("ext.remove")}
      </Button>
    </>
  );
}

/** Under the head: a call refused, and the state that needs the owner. */
function Notices({ e }: ExtensionPartProps): JSX.Element {
  return (
    <>
      <ExtensionStateBanner e={e} />
    </>
  );
}

/** Where it came from, with its version: the market source by name, else a folder, a file or an address. */
const sourceMeta = (e: Extension): string =>
  e.source !== "" && e.sourceName !== ""
    ? t("ext.source.market", { source: e.sourceName, version: e.version })
    : t(`ext.source.${formOf(e)}`, { version: e.version });

/** Its form as one of the three words: a folder, a file unpacked, an address. */
const formOf = (e: Extension): "folder" | "archive" | "address" =>
  e.form === "address" ? "address" : e.form === "archive" ? "archive" : "folder";

/** What it does, the files it draws, then its permissions and scope. */
function PageLeft({ e }: ExtensionPartProps): JSX.Element {
  return (
    <>
      <Heading level={2} title={t("market.item.about")} />
      <p>{x.ownText(e.about)}</p>
      <ExtensionFormats e={e} />
      <Permissions e={e} />
    </>
  );
}

/** Who made it and where it is, what it needs and starts, and its version. */
function PageRight({ e }: ExtensionPartProps): JSX.Element {
  return (
    <>
      <Heading level={2} title={t("ext.page.who")} />
      <PropertyList items={whoFacts(e)} />
      {e.run.runtime !== "" ? <Heading level={2} title={t("market.item.needs")} /> : null}
      <WhatItStarts run={e.run} />
      <ExtensionVersion e={e} />
    </>
  );
}

/** Its publisher and key, where it is, the services it names, its homepage, and when it was added and last answered. */
function whoFacts(e: Extension): PropertyItem[] {
  const where = e.form === "address" ? e.address : e.path;
  const out: PropertyItem[] = [];
  if (e.publisher.name !== "") out.push({ label: t("market.item.publisher"), value: e.publisher.name });
  if (e.signer !== "") out.push({ label: t("market.fact.key"), value: groupedKey(e.signer), mono: true });
  out.push({ label: t(`ext.fact.where.${formOf(e)}`), value: where === "" ? "—" : where, mono: where !== "" });
  out.push({ label: t("ext.fact.contacts"), value: <Contacts e={e} /> });
  if (e.homepage !== "") out.push({ label: t("ext.fact.homepage"), value: e.homepage });
  out.push({ label: t("ext.fact.added"), value: formatDateTime(e.addedMs) });
  out.push({ label: t("ext.fact.seen"), value: e.seenMs > 0 ? formatDateTime(e.seenMs) : t("ext.fact.seenNever") });
  return out;
}

/** Permissions and scope: what it is given, editable (each change a Grant), which files it may see, and its background line; only read while it awaits the review, which the notice above opens. */
function Permissions({ e }: ExtensionPartProps): JSX.Element {
  const locked = x.awaitsReview(e);
  const granted = x.grantedNow(e);
  return (
    <>
      <Heading level={2} title={t("ext.permissions")}>
        {t("ext.permissions.lead")}
      </Heading>
      <PermissionList
        groups={permissionGroups(e, granted)}
        words={permissionWords()}
        foldAt={FOLD_AT}
        {...permissionSummary(e, granted)}
        findLabel={t("ext.perm.find")}
        aria-label={t("ext.permissions.label", { name: x.nameOf(e) })}
        readOnly={locked}
        {...(locked ? {} : { onChange: (name: string, on: boolean) => void x.grantOne(e, name, on) })}
      />
      <ExtensionScope e={e} />
      <ExtensionBackground e={e} />
    </>
  );
}
