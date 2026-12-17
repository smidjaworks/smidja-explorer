// The viewer's Files in this group (board 258): the files that go as one
// with the file shown, a part of the panel like every other. A press opens
// one with its own program.

import type { JSX } from "preact";
import * as groups from "../filegroups";
import { partShort } from "../grouptext";
import { formatNumber, t } from "../i18n";
import * as meta from "../metadata";
import { Disclosure, SidebarRow } from "../ui";
import { GroupActions } from "./FileGroups";

export interface ViewerGroupProps {
  /** The file shown. */
  id: number;
}

/** The files of the group, a part that folds; nothing for a file in none. */
export function ViewerGroup({ id }: ViewerGroupProps): JSX.Element | null {
  const shown = groups.shown.value;
  const group = shown?.file === id ? shown.data : null;
  if (!group) return null;
  return (
    <Disclosure
      title={t("group.title")}
      open={meta.isOpen("group")}
      onToggle={(open) => meta.setOpen("group", open)}
      summary={formatNumber(group.files.length)}
    >
      <div>
        {group.files.map((f) => (
          <SidebarRow
            key={f.id}
            icon={f.kind === "video" ? "film" : f.kind === "image" ? "image" : "file"}
            label={f.name}
            count={partShort(f)}
            current={f.id === id}
            title={f.name}
            {...(f.id === id ? {} : { onClick: () => void groups.openFile(f.id) })}
          />
        ))}
      </div>
      <div class="viewer__actions">
        <GroupActions lead={group.lead} />
      </div>
    </Disclosure>
  );
}
