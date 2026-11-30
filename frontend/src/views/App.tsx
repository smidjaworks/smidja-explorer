// The whole window: the strip at the top, and under it the browser with
// what lies over it: the viewer while a file is open, the settings, the
// queue, the tag manager, the question before a delete, and those of
// closing the window and quitting.

import type { JSX } from "preact";
import { Browser } from "./Browser";
import { CloseDialog, QuitDialog } from "./ClosingDialogs";
import { DeleteDialog } from "./DeleteDialog";
import { DragHint } from "./DragHint";
import { ExchangeDialogs, ExchangeToast } from "./Exchange";
import { ImportDialogs } from "./ImportDialogs";
import { Duplicates } from "./Duplicates";
import { KeysHelp } from "./KeysHelp";
import { Queue } from "./Queue";
import { EndingDialog } from "./RenameNotices";
import { Review } from "./Review";
import { TagEditor } from "./TagEditor";
import { TagManager } from "./TagManager";
import { DescribeTag, TagMenu } from "./TagMenu";
import { Settings } from "./Settings";
import { DamagedBanner } from "./StopBanner";
import { ClashDialog, TransferDialog } from "./Transfers";
import { Viewer } from "./Viewer";
import { WindowStrip } from "./WindowStrip";

/** The strip, and under it the browser with the viewer, the settings, the queue, the tag manager, the duplicates or the review over it; the question before a delete over all. */
export function App(): JSX.Element {
  return (
    <div class="frame">
      <WindowStrip />
      <DamagedBanner />
      <div class="stage">
        <Browser />
        <Viewer />
        <Settings />
        <Queue />
        <TagManager />
        <Duplicates />
        <Review />
      </div>
      <DeleteDialog />
      <EndingDialog />
      <TransferDialog />
      <ClashDialog />
      <ExchangeDialogs />
      <ImportDialogs />
      <ExchangeToast />
      <DragHint />
      <TagEditor />
      <TagMenu />
      <DescribeTag />
      <KeysHelp />
      <CloseDialog />
      <QuitDialog />
    </div>
  );
}
