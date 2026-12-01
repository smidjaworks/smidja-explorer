// The words of the New name panel (board 4, ADR 0049 §5): where a name came
// from, who stated its kind or why it is a guess, and the kind line's hint
// when the owner picks another kind than the one stated.

import type { ReviewGroup } from "../api";
import { t, textFor } from "../i18n";
import { bracketed } from "../newname";
import { kindA, kindName, kindWord } from "./kindText";

/** Where the name came from on its first file: "the artist field of a .json sidecar", "the account on pixiv". */
export function fromWhere(g: ReviewGroup): string {
  const from = g.from;
  if (!from) return t("review.name.from.other");
  const sidecar = from.format === "" ? "" : t("review.name.sidecarFormat", { format: from.format });
  if (from.from === "account") {
    return g.siteName === "" ? t("review.name.from.accountPlain") : t("review.name.from.account", { site: g.siteName });
  }
  const code = from.from === "" ? from.producer : from.from;
  return textFor(`review.name.from.${code}`, { sidecar }) ?? t("review.name.from.other");
}

/** The heading's meta: "Artist · stated", "Character · a guess", or the kind alone. */
export function nameMeta(g: ReviewGroup): string {
  const kind = kindName(g.type);
  if (g.kindSource === "stated") return t("review.name.meta.stated", { kind });
  if (g.kindSource === "guessed") return t("review.name.meta.guessed", { kind });
  return kind;
}

/** Who stated the kind, or why it is a guess: "— stated by the sidecar", "— a guess: …". Empty when not known. */
export function kindSaid(g: ReviewGroup): string {
  if (g.kindSource === "stated") {
    return textFor(`review.name.statedBy.${g.from?.producer ?? ""}`) ?? t("review.name.statedBy.other");
  }
  if (g.kindSource !== "guessed") return "";
  const reason = textFor(`review.name.guess.${g.kindReason}`, { kind: kindA(g.type), series: bracketed(g.name) });
  return reason ? t("review.name.guess", { reason }) : t("review.name.guessPlain");
}

/** Under the picker when another kind than the stated one is picked: "The sidecar says artist". */
export function statedSays(g: ReviewGroup): string {
  const kind = kindWord(g.type);
  return textFor(`review.name.says.${g.from?.producer ?? ""}`, { kind }) ?? t("review.name.says.other", { kind });
}
