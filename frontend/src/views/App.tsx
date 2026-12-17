// The whole window: the strip at the top, and under it the browser with
// what lies over it: the settings, the
// queue, the tag manager, the history of undo, the batches, the question before a delete,
// and those of closing the window and quitting; the viewer while a file is
// open, over the browser or over the screen it was opened from (board 57);
// the toast over every tab. One extension dragged in from Explorer makes the
// whole window a drop target with its veil (board 189, 3).

import type { JSX } from "preact";
import { windowDrop } from "../extensiondrop";
import { t } from "../i18n";
import { DropTarget, ToastHost } from "../ui";
import { Batches } from "./Batches";
import { Descriptions } from "./Descriptions";
import { DescribeAsk } from "./DescribeAsk";
import { MetadataDialog } from "./MetadataFiles";
import { Browser } from "./Browser";
import { NewCollectionDialog, SaveViewDialog } from "./CollectDialogs";
import { CloseDialog, QuitDialog } from "./ClosingDialogs";
import { DeleteDialog } from "./DeleteDialog";
import { SequencePick } from "./SequencePick";
import { SequenceExplain } from "./SequenceExplain";
import { GroupDialog, GroupFiles } from "./FileGroups";
import { SequenceAddTo } from "./SequenceAddTo";
import { SequenceRename } from "./SequenceRename";
import { DragLabel } from "./DragHint";
import { FileLogBanner } from "./FileLogSettings";
import { ExchangeDialogs } from "./Exchange";
import { ExtensionChooser } from "./ExtensionChooser";
import { ExtensionDialog } from "./ExtensionDialog";
import { ImportDialogs } from "./ImportDialogs";
import { CopyUpDialogs } from "./CopyUp";
import { FolderImportDialogs } from "./FolderImport";
import { ImportUndoDialog } from "./ImportResult";
import { Duplicates } from "./Duplicates";
import { History } from "./History";
import { FileLog } from "./FileLog";
import { Guide } from "./Guide";
import { Faces } from "./Faces";
import { Lookalikes } from "./Lookalikes";
import { Sequences } from "./Sequences";
import { Similar } from "./Similar";
import { ExtensionTab } from "./ExtensionTab";
import { ExtensionsTab } from "./ExtensionsTab";
import { KeysHelp } from "./KeysHelp";
import { Notice } from "./Notice";
import { UpdateDialogs } from "./UpdateDialogs";
import { PictureMenu } from "./PictureMenu";
import { Queue } from "./Queue";
import { EndingDialog } from "./RenameNotices";
import { Review } from "./Review";
import { TagEditor } from "./TagEditor";
import { TagManager } from "./TagManager";
import { TagMatch } from "./TagMatch";
import { DescribeTag, MediaQuestion, TagMenu } from "./TagMenu";
import { TagAbout } from "./TagAbout";
import { TagPictureAsk } from "./TagPictureAsk";
import { TagPictureDialog } from "./TagPictureDialog";
import { Settings } from "./Settings";
import { DamagedBanner } from "./StopBanner";
import { ClashDialog, TransferDialog } from "./Transfers";
import { LeaveUnsaved } from "./LeaveUnsaved";
import { LeavingDialogs } from "./LeavingDialogs";
import { Compare } from "./Compare";
import { Viewer } from "./Viewer";
import { WindowStatus } from "./WindowStatus";
import { WindowStrip } from "./WindowStrip";

/** The dialogs, menus and labels that float over the window, each drawn only while it is asked for. */
function Overlays(): JSX.Element {
  return (
    <>
      <DeleteDialog />
      <GroupFiles />
      <GroupDialog />
      <SequencePick />
      <SequenceExplain />
      <SequenceAddTo />
      <SequenceRename />
      <EndingDialog />
      <TransferDialog />
      <ClashDialog />
      <NewCollectionDialog />
      <SaveViewDialog />
      <ExchangeDialogs />
      <ExtensionDialog />
      <ExtensionChooser />
      <ImportDialogs />
      <CopyUpDialogs />
      <FolderImportDialogs />
      <ImportUndoDialog />
      <DragLabel />
      <TagEditor />
      <TagMenu />
      <TagAbout />
      <PictureMenu />
      <TagPictureAsk />
      <TagPictureDialog />
      <DescribeTag />
      <DescribeAsk />
      <MetadataDialog />
      <MediaQuestion />
      <KeysHelp />
      <CloseDialog />
      <QuitDialog />
      <LeaveUnsaved />
      <LeavingDialogs />
      <UpdateDialogs />
    </>
  );
}

/** The strip, and under it the browser with the viewer, the settings, the queue, the tag manager, the duplicates or the review over it; the question before a delete over all. */
export function App(): JSX.Element {
  return (
    <DropTarget class="frame" files={windowDrop()} veil={t("ext.drop.veil")} how={t("ext.drop.how")}>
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
        <Lookalikes />
        <Faces />
        <Sequences />
        <Similar />
        <ExtensionsTab />
        <ExtensionTab />
        <Guide />
        <Compare />
        <Viewer />
      </div>
      <WindowStatus />
      <ToastHost>
        <Notice />
      </ToastHost>
      <Overlays />
    </DropTarget>
  );
}
