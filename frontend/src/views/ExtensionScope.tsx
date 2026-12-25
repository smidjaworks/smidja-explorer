// Which files an extension may see (board 191, 7): every library folder,
// or the folders ticked. A file outside is never given or named. Go keeps
// none as every folder, so Chosen folders with none ticked yet is the
// page's alone, and its hint says it still sees every folder; the last
// folder ticked stays ticked. The boxes show the folders as last wanted,
// while the change is on its way.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as x from "../extensions";
import { formatNumber, t } from "../i18n";
import * as lib from "../library";
import { Checkbox, SegmentedControl, SettingRow } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";

type Which = "all" | "chosen";

/** Which files: the choice, and under Chosen folders a box per library folder with its count. */
export function ExtensionScope({ e }: ExtensionPartProps): JSX.Element {
  const scope = x.scopeNow(e);
  const [choosing, setChoosing] = useState<boolean>(false);
  const which: Which = choosing || scope.length > 0 ? "chosen" : "all";
  const choose = (next: Which): void => {
    setChoosing(next === "chosen");
    if (next === "all") void x.scopeAll(e);
  };
  const noneYet = which === "chosen" && scope.length === 0;
  return (
    <div class="settings__part">
      <SettingRow
        variant="plain"
        title={t("ext.scope")}
        hint={t(noneYet ? "ext.scope.noneYet" : "ext.scope.hint")}
        control={
          <SegmentedControl
            aria-label={t("ext.scope")}
            options={[
              { value: "all", label: t("ext.scope.all") },
              { value: "chosen", label: t("ext.scope.chosen") },
            ]}
            value={which}
            onChange={choose}
          />
        }
      />
      {which === "chosen"
        ? lib.folders.value.map((f) => (
            <div key={f.id} class="extensions__folder">
              <Checkbox
                label={f.path}
                checked={scope.includes(f.id)}
                disabled={scope.length === 1 && scope.includes(f.id)}
                onChange={(on) => void x.scopeFolder(e, f.id, on)}
              />
              <span class="settings__count">{formatNumber(f.files)}</span>
            </div>
          ))
        : null}
    </div>
  );
}
