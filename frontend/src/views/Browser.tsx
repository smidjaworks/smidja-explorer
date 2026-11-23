// The base browser: a toolbar, then the places or the open folder, then the
// status line. Views connect state.ts to the components of ui/; the only
// markup written here is layout.

import type { JSX } from "preact";
import { errorText } from "../i18n";
import * as s from "../state";
import { Banner } from "../ui";
import { Folder } from "./Folder";
import { Places } from "./Places";
import { StatusLine } from "./StatusLine";
import { Toolbar } from "./Toolbar";

/** The one screen: the toolbar, the places or the open folder, the status line. */
export function Browser(): JSX.Element {
  const loc = s.location.value;
  return (
    <div class="window">
      <Toolbar />
      <Problem />
      {loc ? <Folder loc={loc} /> : <Places />}
      <StatusLine />
    </div>
  );
}

/** The last thing that went wrong, until the next navigation clears it. */
function Problem(): JSX.Element | null {
  const err = s.problem.value;
  if (!err) return null;
  return (
    <div class="panel notice">
      <Banner tone="danger">{errorText(err)}</Banner>
    </div>
  );
}
