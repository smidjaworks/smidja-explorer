// Settings › Models, in the description model's card (boards 97, 162): the switch
// "Describe the whole library in the background", off at first. Off, only
// what you ask for is described; its line says so, with the time the rest
// would take at today's pace. On, how far, with the way to the Queue.
// Greyed without a description model, with Open Models. As "Tags with
// a description" (board 93) in Settings › Tags, in the same pattern.

import type { JSX } from "preact";
import { useEffect } from "preact/hooks";
import * as api from "../api";
import * as ask from "../describeask";
import { formatNumber, t } from "../i18n";
import { openModels, openQueue } from "../tabs";
import { Heading, Switch } from "../ui";
import { Line } from "./LibraryChecks";
import { aboutText } from "./workText";

/** The heading, the switch and its line. */
export function DescribeLibrary(): JSX.Element {
  useEffect(() => void ask.readLibrary(), []);
  const lib = ask.library.value;
  const refused = lib?.reason === api.REASON_NO_DESCRIPTION_MODEL;
  return (
    <>
      <Heading level={3} title={t("settings.describe.heading")} />
      <div class="tagcheck tagcheck--column">
        <Switch
          label={t("settings.describe.switch")}
          checked={lib?.on === true}
          disabled={!lib || refused}
          onChange={(on) => void ask.setLibrary(on)}
        />
        {lib ? <DescribeLine library={lib} /> : <span class="hint">{t("settings.tagMatch.reading")}</span>}
      </div>
    </>
  );
}

export interface DescribeLineProps {
  library: api.DescribeLibrary;
}

/** The switch's line: why not; how far while on; else what on would take. */
function DescribeLine({ library: lib }: DescribeLineProps): JSX.Element {
  if (lib.reason === api.REASON_NO_DESCRIPTION_MODEL)
    return (
      <Line text={t("settings.tagMatch.needsModel")} action={t("settings.tagMatch.openModels")} onAction={openModels} />
    );
  const counts = { described: formatNumber(lib.described), count: lib.images };
  if (lib.on)
    return (
      <Line text={t("settings.describe.on", counts)} action={t("settings.tagMatch.openQueue")} onAction={openQueue} />
    );
  const left = lib.images - lib.described;
  return <span class="hint">{t("settings.describe.off", { count: left, time: aboutText(lib.seconds) })}</span>;
}
