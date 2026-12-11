// The notice under an extension's head when its state needs the owner
// (board 191, 1 to 5 and 12; board 193): one Banner with its one action,
// and what a tool lacks as text to copy, never run.

import type { JSX } from "preact";
import type { Extension } from "../api";
import * as x from "../extensions";
import { failureText, stateOf, type StateCode } from "../extensionstate";
import { startBack } from "../extensionupdates";
import { t } from "../i18n";
import * as m from "../market";
import { Banner, Button, Snippet } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";
import { permissionsText, runtimeName, runtimeText } from "./extensionText";
import { copyWords } from "../ui/blocks/copywords";

/** A notice: its tone, its lead-in, its words, its button and what the button does. */
interface Said {
  tone: "info" | "warn" | "danger";
  title?: string;
  body: string;
  action: string;
  run: () => void;
}

/** The handshake again: Try again. */
const tryAgain = (e: Extension): Pick<Said, "action" | "run"> => ({
  action: t("ext.banner.tryAgain"),
  run: () => void x.reach(e.id),
});

/** The last failure in words, or nothing. */
const lastFailure = (e: Extension): string =>
  e.failure === "" ? "" : t("ext.banner.last", { failure: failureText(e.failure, e.failureCode) });

/** A source revoked it (board 211), its version or the key that signed it: the source's reason, and Go back to the version kept, or Remove when none is. */
function revokedNotice(e: Extension, name: string): Said {
  const source =
    e.revokedBy !== "" ? e.revokedBy : (m.state.value?.sources.find((s) => s.id === e.source)?.name ?? e.source);
  const back = e.previous !== "";
  return {
    tone: "danger",
    title: e.revokedKey
      ? t("ext.banner.revokedKey.title", { name, source })
      : t("ext.banner.revoked.title", { name, version: e.version, source }),
    body: t("ext.banner.revoked", { reason: e.revoked }),
    action: back ? t("ext.goBack.button", { version: e.previous }) : t("ext.menu.remove"),
    run: () => (back ? startBack(e.id, name, e.version, e.previous) : x.startRemove(e.id)),
  };
}

/** What the notice of a state that the owner switched or set says; null for the others. */
function ownerNotice(code: StateCode, e: Extension, name: string): Said | null {
  switch (code) {
    case "revoked":
      return revokedNotice(e, name);
    case "allOff":
      return {
        tone: "info",
        body: t("ext.banner.allOff", { name }),
        action: t("ext.all.switchOn"),
        run: () => void x.switchAll(true),
      };
    case "failures":
      return {
        tone: "danger",
        title: t("ext.banner.failures.title", { name }),
        body: lastFailure(e),
        action: t("ext.banner.switchOnAgain"),
        run: () => void x.switchOne(e.id, true),
      };
    case "changed":
      return {
        tone: "warn",
        title: t("ext.banner.changed.title"),
        body: t("ext.banner.changed", { name }),
        action: t("ext.banner.review"),
        run: () => void x.startReview(e),
      };
    case "review":
      return {
        tone: "warn",
        title: t("ext.banner.review.title"),
        body: t("ext.banner.reviewBody", { name }),
        action: t("ext.banner.review"),
        run: () => void x.startReview(e),
      };
    case "asksMore":
      return {
        tone: "info",
        title: t("ext.banner.asksMore.title", { name }),
        body: t("ext.banner.asksMore", { permissions: permissionsText(e.asksMore) }),
        action: t("ext.banner.review"),
        run: () => void x.startReview(e),
      };
    default:
      return null;
  }
}

/** What the notice of a state of its tool says; null while it is well. */
function toolNotice(code: StateCode, e: Extension, name: string): Said | null {
  switch (code) {
    case "needs":
      return {
        tone: "warn",
        title: t("ext.banner.needs.title", { name }),
        body: "",
        action: t("ext.banner.checkAgain"),
        run: () => void x.reach(e.id),
      };
    case "notReachable":
      return { tone: "warn", body: t("ext.banner.notReachable", { address: e.address }), ...tryAgain(e) };
    case "otherExtension":
    case "needsNewerApp":
    case "tooOld":
      return { tone: "warn", body: t(`ext.banner.${code}`, { name }), ...tryAgain(e) };
    case "failing":
      return { tone: "warn", body: lastFailure(e), ...tryAgain(e) };
    case "needsRuntime":
      return { tone: "warn", title: t("ext.banner.needs.title", { name }), body: runtimeText(e.run), ...tryAgain(e) };
    case "notReady":
      return {
        tone: "warn",
        body: t("ext.banner.notReady", { name }),
        action: t("ext.banner.startAgain"),
        run: () => void x.reach(e.id),
      };
    default:
      return null;
  }
}

/** The notice of the extension's state, and what it needs to copy; nothing while it is on and well, or off. */
export function ExtensionStateBanner({ e }: ExtensionPartProps): JSX.Element | null {
  const code = stateOf(e, x.allOn.value);
  const name = x.nameOf(e);
  const said = ownerNotice(code, e, name) ?? toolNotice(code, e, name);
  if (said === null) return null;
  return (
    <>
      <Banner
        tone={said.tone}
        {...(said.title !== undefined ? { title: said.title } : {})}
        action={said.action}
        onAction={said.run}
      >
        {said.body}
      </Banner>
      {code === "needs" ? <Needs e={e} /> : null}
      {code === "needsRuntime" && e.run.download !== "" ? <GetRuntime e={e} /> : null}
    </>
  );
}

/** The runtime's download page, from the app's own table: Get Node.js. */
function GetRuntime({ e }: ExtensionPartProps): JSX.Element {
  return (
    <Button variant="plain" size="sm" icon="external" onClick={() => void x.openPage(e.run.download)}>
      {t("ext.run.get", { runtime: runtimeName(e.run.runtime) })}
    </Button>
  );
}

/** What the tool said it lacks: each thing, and how to get it as a Snippet. */
function Needs({ e }: ExtensionPartProps): JSX.Element {
  return (
    <>
      {e.needs.map((n) => (
        <Snippet key={n.what} label={n.what} {...copyWords()} onCopy={() => void x.copy(n.how)}>
          {n.how}
        </Snippet>
      ))}
    </>
  );
}
