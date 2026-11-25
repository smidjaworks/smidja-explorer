// The whole window: the strip at the top, and under it the browser with
// what lies over it: the viewer while a file is open, the settings, the
// queue, the tag manager, and the question before a delete.

import type { JSX } from "preact";
import { Browser } from "./Browser";
import { DeleteDialog } from "./DeleteDialog";
import { DragHint } from "./DragHint";
import { KeysHelp } from "./KeysHelp";
import { Queue } from "./Queue";
import { EndingDialog } from "./RenameNotices";
import { TagEditor } from "./TagEditor";
import { TagManager } from "./TagManager";
import { DescribeTag, TagMenu } from "./TagMenu";
import { Settings } from "./Settings";
import { ClashDialog, TransferDialog } from "./Transfers";
import { Viewer } from "./Viewer";
import { WindowStrip } from "./WindowStrip";

/** The strip, and under it the browser with the viewer, the settings, the queue or the tag manager over it; the question before a delete over all. */
export function App(): JSX.Element {
  return (
    <div class="frame">
      <WindowStrip />
      <div class="stage">
        <Browser />
        <Viewer />
        <Settings />
        <Queue />
        <TagManager />
      </div>
      <DeleteDialog />
      <EndingDialog />
      <TransferDialog />
      <ClashDialog />
      <DragHint />
      <TagEditor />
      <TagMenu />
      <DescribeTag />
      <KeysHelp />
    </div>
  );
}
