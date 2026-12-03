// The tag manager's group Taggers (design boards 38 and 48): after Needs
// attention in the left column, a row per tagging role, its model and its
// state; a press opens Models. A missing photo tagger is said here, once,
// with the whole sentence in the row's tooltip, never in the viewer's panel
// or in Review. The only markup written here is layout.

import type { JSX } from "preact";
import * as api from "../api";
import { t } from "../i18n";
import * as models from "../models";
import { openModels } from "../tabs";
import { SidebarRow, type IconName } from "../ui";
import { RailSection } from "./TagManagerRail";

/** A tagging role as the group shows it: its icon, its name while no model holds it, and the tooltips. */
interface TaggerRole {
  role: string;
  icon: IconName;
  name: () => string;
  inUse: () => string;
  missing: () => string;
}

/** The tagging roles, the main tagger first. */
const ROLES: readonly TaggerRole[] = [
  {
    role: api.ROLE_TAGGER,
    icon: "sparkle",
    name: () => t("tagman.taggers.main"),
    inUse: () => t("tagman.taggers.main.inUse"),
    missing: () => t("tagman.taggers.main.missing"),
  },
  {
    role: api.ROLE_PHOTO,
    icon: "camera",
    name: () => t("tagman.taggers.photo"),
    inUse: () => t("tagman.taggers.photo.inUse"),
    missing: () => t("tagman.taggers.photo.missing"),
  },
];

export interface TaggerRowProps {
  tagger: TaggerRole;
}

/** One role: its model's name and In use, or the role's name and Not installed, with why in the tooltip. */
function TaggerRow({ tagger }: TaggerRowProps): JSX.Element {
  const { role, icon } = tagger;
  const held = models.list().find((m) => m.active.includes(role));
  const label = held ? held.name : tagger.name();
  const title = held ? tagger.inUse() : tagger.missing();
  return (
    <SidebarRow
      icon={icon}
      label={label}
      note={held ? t("tagman.taggers.inUse") : t("tagman.taggers.missing")}
      title={title}
      onClick={openModels}
    />
  );
}

/** The group Taggers, once the models are read. */
export function TagManagerTaggers(): JSX.Element | null {
  if (!models.state.value) return null;
  return (
    <RailSection part="taggers">
      {ROLES.map((r) => (
        <TaggerRow key={r.role} tagger={r} />
      ))}
    </RailSection>
  );
}
