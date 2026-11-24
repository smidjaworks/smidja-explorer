// The whole window: the strip at the top, and under it the browser with
// what lies over it: the viewer while a file is open, the settings, and the
// question before a delete.

import type { JSX } from "preact";
import { Browser } from "./Browser";
import { DeleteDialog } from "./DeleteDialog";
import { TagEditor } from "./TagEditor";
import { DescribeTag, TagMenu } from "./TagMenu";
import { Settings } from "./Settings";
import { Viewer } from "./Viewer";
import { WindowStrip } from "./WindowStrip";

/** The strip, and under it the browser with the viewer or the settings over it; the question before a delete over all. */
export function App(): JSX.Element {
  return (
    <div class="frame">
      <WindowStrip />
      <div class="stage">
        <Browser />
        <Viewer />
        <Settings />
      </div>
      <DeleteDialog />
      <TagEditor />
      <TagMenu />
      <DescribeTag />
    </div>
  );
}
