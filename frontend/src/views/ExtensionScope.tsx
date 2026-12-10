// Which files an extension may see (board 191, 7): every library folder,
// or the folders ticked. A file outside is never given or named. The last
// folder ticked stays ticked: none would be every folder.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import * as x from "../extensions";
import { formatNumber, t } from "../i18n";
import * as lib from "../library";
import { Checkbox, SegmentedControl } from "../ui";
import type { ExtensionPartProps } from "./ExtensionParts";

type Which = "all" | "chosen";

/** Which files: the choice, and under Chosen folders a box per library folder with its count. */
export function ExtensionScope({ e }: ExtensionPartProps): JSX.Element {
  const [which, setWhich] = useState<Which>(e.scope.length > 0 ? "chosen" : "all");
  const choose = (next: Which): void => {
    setWhich(next);
    if (next === "all" && e.scope.length > 0) void x.scope(e.id, []);
  };
  const tick = (dir: number, on: boolean): void => {
    const rest = e.scope.filter((d) => d !== dir);
    void x.scope(e.id, on ? [...rest, dir] : rest);
  };
  return (
    <div class="settings__part">
      <div class="settings__row settings__row--plain">
        <span class="settings__label">
          {t("ext.scope")}
          <span class="hint">{t("ext.scope.hint")}</span>
        </span>
        <SegmentedControl
          aria-label={t("ext.scope")}
          options={[
            { value: "all", label: t("ext.scope.all") },
            { value: "chosen", label: t("ext.scope.chosen") },
          ]}
          value={which}
          onChange={choose}
        />
      </div>
      {which === "chosen"
        ? lib.folders.value.map((f) => (
            <div key={f.id} class="extensions__folder">
              <Checkbox
                label={f.path}
                checked={e.scope.includes(f.id)}
                disabled={e.scope.length === 1 && e.scope.includes(f.id)}
                onChange={(on) => tick(f.id, on)}
              />
              <span class="settings__count">{formatNumber(f.files)}</span>
            </div>
          ))
        : null}
    </div>
  );
}
