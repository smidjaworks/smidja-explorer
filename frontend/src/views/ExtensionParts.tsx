// The marks every view of an extension shares (boards 189 to 193): its
// icon and name, its trust, its state as one Status.

import type { JSX } from "preact";
import type { Extension, ExtensionRun } from "../api";
import * as x from "../extensions";
import { groupedKey, trustOf } from "../extensionstate";
import { formatList, t } from "../i18n";
import { ExtensionIcon, Heading, isIconName, PropertyList, Snippet, Status, TrustMark, type IconName } from "../ui";
import { contactsOf, runFacts, runtimeText, stateText } from "./extensionText";
import { copyWords } from "../ui/blocks/copywords";

/** The icon of the system its manifest names; the extension icon for one the system lacks. */
export const iconOf = (e: Extension): IconName => (isIconName(e.icon) ? e.icon : "extension");

export interface ExtensionPartProps {
  e: Extension;
}

/** Its icon and its name, in a row of the list. */
export function ExtensionName({ e }: ExtensionPartProps): JSX.Element {
  return (
    <span class="extensions__name">
      <ExtensionIcon name={iconOf(e)} />
      {x.nameOf(e)}
    </span>
  );
}

/** Its trust: Not signed, Signed with the key's fingerprint, or Revoked with its version (board 211); the tooltip says what the level means. */
export function ExtensionTrust({ e }: ExtensionPartProps): JSX.Element {
  const level = trustOf(e);
  return (
    <TrustMark
      level={level}
      label={t(`ext.trust.${level}`)}
      title={t(`ext.trust.${level}.line`)}
      {...(level === "revoked"
        ? { detail: e.version }
        : e.signer !== ""
          ? { detail: groupedKey(e.signer), mono: true }
          : {})}
    />
  );
}

/** The services it says it contacts, as a list in words, or that it names none (boards 190, 191). */
export function Contacts({ e }: ExtensionPartProps): JSX.Element {
  const contacts = contactsOf(e);
  return <>{contacts.length > 0 ? formatList(contacts) : t("ext.review.contactsNone")}</>;
}

/** Its state as one Status, the switch for all counted. */
export function ExtensionStatus({ e }: ExtensionPartProps): JSX.Element {
  const s = stateText(e, x.allOn.value);
  return (
    <Status tone={s.tone} {...(s.detail !== "" ? { detail: s.detail } : {})}>
      {s.label}
    </Status>
  );
}

export interface WhatItStartsProps {
  run: ExtensionRun;
}

/** What it starts (boards 190, 191): the exact command as a Snippet, the runtime's check as a Status, and the facts. */
export function WhatItStarts({ run }: WhatItStartsProps): JSX.Element | null {
  if (run.runtime === "") return null;
  return (
    <>
      <Heading level={3} flush title={t("ext.run.title")} />
      {run.command !== "" ? (
        <Snippet label={t("ext.run.command")} {...copyWords()} onCopy={() => void x.copy(run.command)}>
          {run.command}
        </Snippet>
      ) : null}
      <Status tone={run.status === "ready" ? "ok" : "warn"}>{runtimeText(run)}</Status>
      <PropertyList items={runFacts(run)} />
    </>
  );
}
