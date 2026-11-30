// A new name on the review screen (board 4, ADR 0045 §4): found on files,
// but no tag has it. Create the tag (the name as found and the kind
// proposed, both editable), say it is the same as an existing tag (an
// alias), or "Not a tag"; Later goes on. A character a tagger gave comes
// with the series it proposes: "Create the tag and its series". With several names picked: create
// them as their kinds, or "Not tags". An answer settles every file with it.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import type { ReviewGroup, TagKind } from "../api";
import { t } from "../i18n";
import * as review from "../review";
import * as answers from "../reviewAnswers";
import { isKind, KINDS } from "../tagmanager";
import { Button, Field, Heading, Menu, Picker, type MenuEntry } from "../ui";
import { kindName, TagField } from "./TagField";

export interface ReviewNameProps {
  group: ReviewGroup;
}

/** The kind a new name proposes; general when it proposes none. */
const kindOf = (type: string): TagKind => (isKind(type) ? type : "general");

/** One new name, or the names picked together. */
export function ReviewName({ group }: ReviewNameProps): JSX.Element {
  const picked = review.pickedGroups();
  return picked.length > 1 ? <Picked count={picked.length} /> : <OneName key={group.key} group={group} />;
}

export interface PickedProps {
  count: number;
}

/** Several names picked: create them as their kinds, or ignore them all. */
function Picked({ count }: PickedProps): JSX.Element {
  return (
    <div class="review__name">
      <Heading title={t("review.names.picked", { count })}>{t("review.names.pickedBody")}</Heading>
      <div class="review__actions">
        <Button size="sm" variant="primary" onClick={() => void answers.createPicked(kindOf)}>
          {t("review.names.create", { count })}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void answers.notATag()}>
          {t("review.names.not")}
        </Button>
      </div>
    </div>
  );
}

/** One name: the tag it would make, and the answers. */
function OneName({ group }: ReviewNameProps): JSX.Element {
  const [name, setName] = useState(group.name);
  const [kind, setKind] = useState<TagKind>(kindOf(group.type));
  const [mapping, setMapping] = useState(false);
  const series = group.series?.[0] ?? "";
  return (
    <div class="review__name">
      <Heading title={group.name} meta={kindName(group.type)}>
        {t("review.name.body", { count: group.files })}
      </Heading>
      <div class="review__draft">
        <span class="review__field">
          <Field label={t("review.name.tag")} value={name} spellcheck={false} onChange={setName} />
        </span>
        <KindChoice kind={kind} onSelect={setKind} />
      </div>
      {series && kind === "character" ? <p class="hint">{t("review.name.series", { series })}</p> : null}
      <div class="review__actions">
        {series && kind === "character" ? (
          <Button size="sm" variant="primary" onClick={() => void answers.createWithSeries(name.trim(), series)}>
            {t("review.name.createSeries")}
          </Button>
        ) : (
          <Button size="sm" variant="primary" onClick={() => void answers.createTag(name.trim(), kind)}>
            {t("review.name.create")}
          </Button>
        )}
        <Button size="sm" onClick={() => setMapping(!mapping)}>
          {t("review.name.same")}
        </Button>
        <Button size="sm" variant="quiet" onClick={() => void answers.notATag()}>
          {t("review.name.not")}
        </Button>
        <Button size="sm" variant="plain" onClick={() => void review.step(1)}>
          {t("review.later")}
        </Button>
      </div>
      {mapping ? (
        <TagField
          autoFocus
          allowNew={false}
          on={new Set()}
          placeholder={t("review.name.sameField")}
          onAdd={(tag) => typeof tag !== "string" && void answers.mapTo(tag)}
        />
      ) : null}
    </div>
  );
}

export interface KindChoiceProps {
  kind: TagKind;
  onSelect: (kind: TagKind) => void;
}

/** The kind of the tag to make: a picker whose list opens under it. */
function KindChoice({ kind, onSelect }: KindChoiceProps): JSX.Element {
  const [open, setOpen] = useState(false);
  const items = KINDS.map((k): MenuEntry<TagKind> => ({ value: k, label: kindName(k), active: k === kind }));
  const pick = (k: TagKind): void => {
    setOpen(false);
    onSelect(k);
  };
  return (
    <span class="review__kind">
      <Picker label={t("review.name.kind")} value={kindName(kind)} expanded={open} onClick={() => setOpen(!open)} />
      {open ? (
        <Menu
          autoFocus
          aria-label={t("review.name.kind")}
          items={items}
          onSelect={pick}
          onClose={() => setOpen(false)}
        />
      ) : null}
    </span>
  );
}
