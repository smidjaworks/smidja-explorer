// The dialogs of Settings › Extensions: Add by a folder, a file or an
// address (boards 189, 194), a file's or a folder's path chosen with the
// system's dialog too (board 205), the review before an extension is switched on
// (board 190, long lists folded as board 201), and Remove (board 191, 9).
// The only markup written here is layout.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import type { Extension } from "../api";
import * as x from "../extensions";
import type { AddDialog, RemoveDialog, ReviewDialog } from "../extensions";
import { groupedKey, trustOf } from "../extensionstate";
import * as m from "../market";
import { t } from "../i18n";
import {
  Banner,
  Button,
  Checkbox,
  Dialog,
  ExtensionIcon,
  Field,
  Heading,
  PermissionList,
  PropertyList,
  Switch,
} from "../ui";
import {
  addErrorText,
  FOLD_AT,
  permissionGroups,
  permissionSummary,
  permissionWords,
  reviewTitle,
} from "./extensionText";
import { BelowReview } from "./ExtensionBelow";
import { Contacts, ExtensionTrust, iconOf, WhatItStarts } from "./ExtensionParts";

/** The dialog open in the section, if any; one of an extension gone from the list closes. */
export function ExtensionDialogs(): JSX.Element | null {
  const d = x.dialog.value;
  const e = d === null || d.kind === "add" || d.kind === "below" ? undefined : x.byId(d.id);
  const lost = d !== null && d.kind !== "add" && d.kind !== "below" && e === undefined;
  useEffect(() => {
    if (lost) void x.dropLost();
  }, [lost, d]);
  if (d === null) return null;
  if (d.kind === "add") return <AddDialogView d={d} />;
  if (d.kind === "below") return <BelowReview r={d.review} />;
  if (!e) return null;
  return d.kind === "review" ? <ReviewDialogView d={d} e={e} /> : <RemoveDialogView d={d} e={e} />;
}

export interface AddDialogViewProps {
  d: AddDialog;
}

/** The path's field of Add from a file or a folder (board 205): the path typed or pasted, and Choose… after it, which opens the system's dialog; a refusal under both. */
function AddPath({ d }: AddDialogViewProps): JSX.Element {
  const label = t(`ext.add.${d.way}.label`);
  return (
    <Field
      label={label}
      hint={t(`ext.add.${d.way}.hint`)}
      {...(d.error !== null ? { error: addErrorText(d.error) } : {})}
      control={
        <div class="extensions__path">
          <Field aria-label={label} value={d.value} spellcheck={false} onChange={x.typeAdd} />
          <Button icon="folder" disabled={d.busy} onClick={() => void x.chooseAdd()}>
            {t("ext.add.choose")}
          </Button>
        </div>
      }
    />
  );
}

/** Add by one way in: the folder, the file or the address typed (a path chosen too), then Review; a refusal under the field. */
function AddDialogView({ d }: AddDialogViewProps): JSX.Element {
  return (
    <Dialog
      title={t(`ext.add.${d.way}.title`)}
      confirm={t("ext.add.review")}
      confirmDisabled={d.busy || d.value.trim() === ""}
      cancel={t("ext.cancel")}
      onConfirm={() => void x.confirmAdd()}
      onCancel={x.closeDialog}
    >
      <p>{t(`ext.add.${d.way}.lead`)}</p>
      {d.way === "address" ? (
        <Field
          label={t("ext.add.address.label")}
          value={d.value}
          spellcheck={false}
          hint={t("ext.add.address.hint")}
          {...(d.error !== null ? { error: addErrorText(d.error) } : {})}
          onChange={x.typeAdd}
        />
      ) : (
        <AddPath d={d} />
      )}
    </Dialog>
  );
}

export interface ReviewDialogViewProps {
  d: ReviewDialog;
  e: Extension;
}

export interface ReviewHeadProps {
  e: Extension;
}

/** The head of the review: the mark, the name with its version, its trust. */
function ReviewHead({ e }: ReviewHeadProps): JSX.Element {
  return (
    <div class="extensions__head">
      <ExtensionIcon name={iconOf(e)} size={32} />
      <Heading level={2} title={x.nameOf(e)} meta={e.version} />
      <ExtensionTrust e={e} />
    </div>
  );
}

/** The review: what it is, the notice, what it asks for (tickable), the services it names, Switch on after. */
function ReviewDialogView({ d, e }: ReviewDialogViewProps): JSX.Element {
  return (
    <Dialog
      title={reviewTitle(e, d.fresh)}
      confirm={t(d.fresh ? "ext.review.install" : "ext.review.agree")}
      cancel={t("ext.cancel")}
      width={820}
      onConfirm={() => void x.confirmReview()}
      onCancel={() => void x.cancelReview()}
    >
      <ReviewHead e={e} />
      <p>{x.ownText(e.about)}</p>
      {trustOf(e) === "unsigned" ? (
        <Banner tone="warn" title={t("ext.review.unsigned.title")}>
          {t("ext.review.unsigned")}
        </Banner>
      ) : (
        <Banner tone="info">{t("ext.review.notice")}</Banner>
      )}
      <Heading level={3} flush title={t("ext.review.asks")} />
      <PermissionList
        groups={permissionGroups(e, d.ticked)}
        words={permissionWords()}
        foldAt={FOLD_AT}
        {...permissionSummary(e, d.ticked)}
        findLabel={t("ext.perm.find")}
        aria-label={t("ext.review.asksLabel", { name: x.nameOf(e) })}
        onChange={x.tickReview}
      />
      <p class="hint">{t("ext.review.untick")}</p>
      <CameFrom e={e} />
      {d.run !== null ? <WhatItStarts run={d.run} /> : null}
      <Heading level={3} flush title={t("ext.review.contacts")} />
      <p>
        <Contacts e={e} />
      </p>
      <Switch
        label={t("ext.review.switchOn")}
        checked={d.switchOn && x.runReady(d.run)}
        disabled={!x.runReady(d.run)}
        onChange={x.setSwitchOn}
      />
    </Dialog>
  );
}

/** Where one installed from a source came from (board 209): who lists it, and the key that signed it; nothing for a file. */
function CameFrom({ e }: ReviewHeadProps): JSX.Element | null {
  if (e.source === "") return null;
  const src = m.state.value?.sources.find((s) => s.id === e.source);
  const facts = [
    {
      label: t("market.item.listedBy"),
      value: t(src?.kind === "marketplace" ? "market.item.listedBy.marketplace" : "market.item.listedBy.static", {
        source: src?.name ?? e.source,
      }),
    },
    { label: t("market.review.signedBy"), value: groupedKey(e.signer), mono: true },
  ];
  return (
    <>
      <Heading level={3} flush title={t("market.review.cameFrom")} />
      <PropertyList items={facts} />
    </>
  );
}

export interface RemoveDialogViewProps {
  d: RemoveDialog;
  e: Extension;
}

/** Remove: its own files go, the owner's folder stays; what it found stays unless ticked. */
function RemoveDialogView({ d, e }: RemoveDialogViewProps): JSX.Element {
  const name = x.nameOf(e);
  return (
    <Dialog
      title={t("ext.remove.title", { name })}
      confirm={t("ext.remove.confirm")}
      cancel={t("ext.cancel")}
      onConfirm={() => void x.confirmRemove()}
      onCancel={x.closeDialog}
    >
      <p>{t(e.form === "archive" ? "ext.remove.archive" : "ext.remove.kept")}</p>
      <Checkbox label={t("ext.remove.drop")} checked={d.drop} onChange={x.setDrop} />
    </Dialog>
  );
}
