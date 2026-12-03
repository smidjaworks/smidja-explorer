// The whole window: the strip at the top, and under it the browser with
// what lies over it: the settings, the
// queue, the tag manager, the history of undo, the batches, the question before a delete,
// and those of closing the window and quitting; the viewer while a file is
// open, over the browser or over the screen it was opened from (board 57);
// the toast over every tab.

import type { JSX } from "preact";
import { ToastHost } from "../ui";
import { Batches } from "./Batches";
import { Descriptions } from "./Descriptions";
import { DescribeAsk } from "./DescribeAsk";
import { Browser } from "./Browser";
import { NewCollectionDialog, SaveViewDialog } from "./CollectDialogs";
import { CloseDialog, QuitDialog } from "./ClosingDialogs";
import { DeleteDialog } from "./DeleteDialog";
import { DragHint } from "./DragHint";
import { FileLogBanner } from "./FileLogSettings";
import { ExchangeDialogs } from "./Exchange";
import { ImportDialogs } from "./ImportDialogs";
import { CopyUpDialogs } from "./CopyUp";
import { FolderImportDialogs } from "./FolderImport";
import { ImportUndoDialog } from "./ImportResult";
import { Duplicates } from "./Duplicates";
import { History } from "./History";
import { FileLog } from "./FileLog";
import { Lookalikes } from "./Lookalikes";
import { Similar } from "./Similar";
import { KeysHelp } from "./KeysHelp";
import { Notice } from "./Notice";
import { Models } from "./Models";
import { PictureMenu } from "./PictureMenu";
import { TaggerCompare } from "./TaggerCompare";
import { Queue } from "./Queue";
import { EndingDialog } from "./RenameNotices";
import { Review } from "./Review";
import { TagEditor } from "./TagEditor";
import { TagManager } from "./TagManager";
import { TagMatch } from "./TagMatch";
import { DescribeTag, MediaQuestion, TagMenu } from "./TagMenu";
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
      <FileLogBanner />
      <div class="stage">
        <Browser />
        <Settings />
        <Queue />
        <TagManager />
        <Duplicates />
        <Review />
        <History />
        <FileLog />
        <Batches />
        <Descriptions />
        <TagMatch />
        <Models />
        <TaggerCompare />
        <Lookalikes />
        <Similar />
        <Viewer />
      </div>
      <ToastHost>
        <Notice />
      </ToastHost>
      <DeleteDialog />
      <EndingDialog />
      <TransferDialog />
      <ClashDialog />
      <NewCollectionDialog />
      <SaveViewDialog />
      <ExchangeDialogs />
      <ImportDialogs />
      <CopyUpDialogs />
      <FolderImportDialogs />
      <ImportUndoDialog />
      <DragHint />
      <TagEditor />
      <TagMenu />
      <PictureMenu />
      <DescribeTag />
      <DescribeAsk />
      <MediaQuestion />
      <KeysHelp />
      <CloseDialog />
      <QuitDialog />
    </div>
  );
}
