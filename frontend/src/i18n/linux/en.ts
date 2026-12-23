// The English texts that differ on Linux (ADR 0030): only the keys of en.ts
// that name a thing of Windows's (Explorer, the recycle bin, a drive letter,
// a program's .exe, WebView2, This PC). On Linux each takes the place of
// en.ts's text; every other key reads en.ts. The same values and the same
// plural forms as en.ts (linux.test.ts).

import { defineOverrides } from "../catalogue";

export const linuxEn = defineOverrides({
  "sidebar.thisPc": "Computer",
  "sidebar.hide.pc": "Hide Computer",
  "sidebar.show.pc": "Show Computer",
  "sidebar.name.pc": "Computer",
  "pins.menu.reveal": "Show in the file manager",
  "folder.empty.text":
    "Files you add here appear by themselves. Drop files here from the file manager to copy them in; hold Shift to move them.",
  "folder.empty.libraryText":
    "Files you add here appear by themselves. Drop files here from the file manager to copy them in; hold Shift to move them. Or copy in a folder of pictures, with tags you choose.",
  "folder.problem.folder_unreadable": "The system does not allow reading this folder",
  "dupes.bulk.confirm": { one: "Move {count} copy to the trash", other: "Move {count} copies to the trash" },
  "dupes.bulk.body": {
    one: "In each group the suggested copy stays and takes the others’ tags, notes and sources; the {count} other copy goes to the trash and frees {size}. Groups you have answered, and copies marked Don't remove too, are left as they are. One step: Undo (Ctrl+Z) brings it back with its tags.",
    other:
      "In each group the suggested copy stays and takes the others’ tags, notes and sources; the {count} other copies go to the trash and free {size}. Groups you have answered, and copies marked Don't remove too, are left as they are. One step: Undo (Ctrl+Z) brings them all back with their tags.",
  },
  "dupes.goes": "Goes to the trash",
  "dupes.footer": {
    one: "The other {count} goes to the trash. Undo (Ctrl+Z) brings it back with its tags and note; put back from the trash by hand, it comes back without them: they stay on the copy kept.",
    other:
      "The other {count} go to the trash, one at a time. Undo (Ctrl+Z) brings them back with their tags and notes; put back from the trash by hand, a file comes back without them: they stay on the copy kept.",
  },
  "dupes.move": { one: "Move the other {count} to the trash", other: "Move the other {count} to the trash" },
  "dupes.off":
    "Moving copies to the trash is switched off in Settings. Don't remove, Keep all and Not a duplicate still work.",
  "dupes.off.exact": "Moving copies to the trash is switched off in Settings. Don't remove and Keep all still work.",
  "dupes.ask.title": { one: "Move {count} copy to the trash?", other: "Move {count} copies to the trash?" },
  "dupes.ask.body": {
    one: "Its tags, note and sources move to {name}. Undo (Ctrl+Z) brings the file back with them; put back from the trash by hand, it comes back without them.",
    other:
      "Their tags, notes and sources move to {name}. Undo (Ctrl+Z) brings the files back with them; put back from the trash by hand, they come back without them.",
  },
  "dupes.result.notFolded": {
    one: "{count} copy went to the trash with its tags and note still on it: they did not pass to the copy kept. Undo brings it back.",
    other:
      "{count} copies went to the trash with their tags and notes still on them: they did not pass to the copy kept. Undo brings them back.",
  },
  "dupes.result.moved": "In the trash",
  "dupes.result.fold_failed": "In the trash, but its tags and note stayed with it",
  "dupes.result.no_recycle_bin": "Not moved: its drive has no trash",
  "dupes.result.too_large_for_bin": "Not moved: it is too large for the trash",
  "dupes.result.too_long_for_bin": "Not moved: its path is too long for the trash",
  "dupes.result.delete_failed": "Not moved: the system could not move it",
  "dupes.keys.bin": "Move the selected to the trash",
  "dupes.keys.moveOthers": "Move the others to the trash",
  "dupes.pick.bin": { one: "Move this {count} to the trash", other: "Move these {count} to the trash" },
  "dupes.pick.binBody": {
    one: "Its tags, notes and sources go to {name}. Undo (Ctrl+Z) brings the file back with them; put back from the trash by hand, it comes back without them.",
    other:
      "Their tags, notes and sources go to {name}. Undo (Ctrl+Z) brings the files back with them; put back from the trash by hand, they come back without them.",
  },
  "dupes.copy.bin": "To the trash",
  "dupes.copy.binned": "In the trash",
  "dupes.bin.title": "Move {name} to the trash?",
  "dupes.bin.body":
    "Its tags, note and sources go to {name}. Undo (Ctrl+Z) brings the file back with them; put back from the trash by hand, it comes back without them.",
  "dupes.bin.confirm": "Move to the trash",
  "action.reveal": "Show in the file manager",
  "action.recycle": "Move to the trash",
  "key.dragIn": "Drag from the file manager",
  "key.dragInMove": "Shift Drag from the file manager",
  "viewer.delete": "Move to the trash, or out of the collection shown",
  "viewer.failed.unreadable": "Another program may have it open, or the system denies the app access to it.",
  "help.lead.grid": "In a grid of files, as a file manager picks.",
  "help.note":
    "The keys are fixed in the first version. Most keys of the files are those of a file manager; Ctrl+E here shows the file in the file manager.",
  "help.delete": "Move to the trash",
  "help.reveal": "Show in the file manager",
  "delete.title": { one: "Move {count} file to the trash?", other: "Move {count} files to the trash?" },
  "delete.body":
    "You can put them back from the trash. Their tags and notes are kept, and Undo puts the files back with them.",
  "settings.sidebar.hidden.hint":
    "Tick a section to show it again, at the end of the list. A hidden section's places still open from elsewhere: a folder from the address bar, the drives from Computer in a folder's path.",
  "settings.theme.system": "Same as the system",
  "settings.language.choice.system": "Same as the system",
  "settings.language.windows.same": "The system is in {name}, so the app is too.",
  "settings.language.windows.other":
    "The system is in {name}, which the app has no translation for, so it is in English.",
  "settings.language.windows.unknown": "The system's language could not be read, so the app is in English.",
  "settings.window.startWithWindows": "Start when you sign in, in the tray",
  "settings.window.tray":
    "Kept running, the app waits by the clock with the work going on; Quit in the tray icon's menu ends it. Starting when you sign in is off until you turn it on.",
  "settings.allowDelete.how":
    "When it is on, Delete moves the selected files to the trash, after asking. The app never deletes a file for good and never empties the trash. Folders cannot be deleted here.",
  "settings.fileLog.text":
    "Every change the app makes to your files is written down: each copy, move, rename, new folder and trip to the trash, with when, what asked for it and how it ended. Changes are always written; reading is up to you.",
  "rename.problem.name_reserved": "The system keeps this name for itself",
  "transfer.clash.replaceNote":
    "Replace sends the one in the folder to the trash; put it back from there if you need it.",
  "transfer.code.denied": "The system does not allow this",
  "transfer.code.too_long": "The path would be longer than the system allows",
  "transfer.code.not_recycled": "The file there could not go to the trash",
  "folderImport.result.undoneText":
    "The copies went to the trash and the tags came off; the numbers are what the import did.",
  "folderImport.undo.go": "Move them to the trash",
  "folderImport.undo.text":
    "The copies go to the trash and their tags go with them. The folders the import made are removed once empty. {name}, the folder imported from, was never changed.",
  "toast.deleted": { one: "Moved {count} file to the trash", other: "Moved {count} files to the trash" },
  "toast.duplicates": { one: "Moved {count} copy to the trash", other: "Moved {count} copies to the trash" },
  "toast.bulkKept": {
    one: "{count} copy moved to the trash from {groups}",
    other: "{count} copies moved to the trash from {groups}",
  },
  "toast.bulkKept.left": {
    one: "{moved}; {count} stayed where it was: the trash refused it, or it changed on disk",
    other: "{moved}; {count} stayed where they were: the trash refused them, or they changed on disk",
  },
  "toast.bulkKept.none": {
    one: "Nothing was moved: {count} copy stayed where it was, as the trash refused it or it changed on disk",
    other:
      "Nothing was moved: {count} copies stayed where they were, as the trash refused them or they changed on disk",
  },
  "error.path_not_full": "Type a full path, such as /home/you/Pictures",
  "error.reveal_failed": "Could not show it in the file manager: {detail}",
  "error.autostart_failed": "The system did not change starting the app when you sign in: {detail}",
  "error.open_too_long":
    "The system cannot open a file whose path is this long. Show it in the file manager, or move it to a shorter path",
  "error.no_recycle_bin": "This drive has no trash, so nothing was deleted",
  "error.too_large_for_bin": "A file is too large for the trash, so nothing was deleted",
  "error.too_long_for_bin": "A file's path is too long for the trash, so nothing was deleted",
  "error.delete_failed": "Could not move to the trash: {detail}",
  "error.rename_denied": 'The system did not allow renaming "{name}".',
  "error.file_system": "The system did not allow reading or changing a file. The log in the data folder says which.",
  "about.app.windows": "System",
  "about.app.webView": "WebKitGTK",
  "measured.figure.total_bytes": "Memory from the system",
  "filelog.op.trash": "To the trash",
  "filelog.op.restore": "Back from the trash",
  "filelog.op.reveal": "Shown in the file manager",
  "filelog.err.no_recycle_bin": "the drive has no trash",
  "filelog.err.too_large_for_bin": "too large for the trash",
  "filelog.err.too_long_for_bin": "the path is too long for the trash",
  "filelog.err.not_in_bin": "it is not in the trash",
  "filelog.err.not_recycled": "The system did not take it into the trash",
  "filelog.err.not_restored": "The system did not bring it back",
  "filelog.entry.reveal": "Show the file in the file manager",
  "filelog.entry.revealFolder": "Show the folder in the file manager",
  "undo.refused.delete_off": "Couldn't undo: undoing a copy sends it to the trash, and deleting is switched off",
  "undo.partly.done.file.delete": {
    one: "Put {done} of {count} file back from the trash",
    other: "Put {done} of {count} files back from the trash",
  },
  "undo.partly.done.file.copy": {
    one: "Sent {done} of {count} copy to the trash",
    other: "Sent {done} of {count} copies to the trash",
  },
  "undo.partly.why.not_in_bin": {
    one: "{turned}. {count} is no longer in the trash.",
    other: "{turned}. {count} are no longer in the trash.",
  },
  "undo.partly.why.failed": {
    one: "{turned}. The system refused {count}.",
    other: "{turned}. The system refused {count}.",
  },
  "undo.left.not_in_bin": "No longer in the trash",
  "undo.left.failed": "The system refused",
  "undo.step.file.delete": { one: "Moved {count} file to the trash", other: "Moved {count} files to the trash" },
  "undo.step.duplicates.keep_only": {
    one: "Kept the copies picked and moved {count} other to the trash; its tags went to {name}",
    other: "Kept the copies picked and moved {count} others to the trash; their tags went to {name}",
  },
  "undo.step.duplicates.keep_suggested": {
    one: "Moved {count} copy to the trash from {groups} exact groups",
    other: "Moved {count} copies to the trash from {groups} exact groups",
  },
  "undo.step.duplicates.remove": {
    one: "Moved {count} copy to the trash; its tags went to {name}",
    other: "Moved {count} copies to the trash; their tags went to {name}",
  },
  "exchange.showInExplorer": "Show in the file manager",
  "metafiles.files.xmpMergeHint": "Their file goes to the trash and the merged one takes its place.",
  "metafiles.reason.failed": "The system refused; the app's log says why",
  "bg.gpu.source.counters":
    "Read every 2 seconds from the system's counters. Held at {hold} or more over {window}; goes on after {wait} under {quiet}.",
  "models.folder.reveal": "Show in the file manager",
  "models.about.llama-server-b12774":
    "llama.cpp's server, the program the description model and the text model run in, built for CUDA 13 on Linux: release b12774 (v1.1.0). The app runs it on this computer only, one process per model, started when there is work and stopped when it is done. It loads cuBLAS from the GPU pack, which it needs.",
  "models.action.showFiles": "Show in the file manager",
  "models.byHand.show": "Show in the file manager",
  "models.removeAsk.bin": "Its files ({size}) go to the trash.",
  "models.removeAsk.binTagger":
    "Its files ({size}) go to the trash. Its tags stay on your files as suggestions until another tagger reads them.",
  "models.off.vc.body":
    "A system library the models need is missing ({files}). Install it with your system's package manager, then check again.",
  "models.move.oldToBin":
    '"Allow deleting files" is on, so the old copies then go to the trash. Model work waits until it is done.',
  "settings.video.renew.bin": "Then the old one's files ({size}) go to the trash.",
  "toast.modelsMovedBinned": "Moved the models to {path}. The old copies are in the trash.",
  "toast.filesClipped.copy": {
    one: "Copied {count} item: paste it here or in the file manager",
    other: "Copied {count} items: paste them here or in the file manager",
  },
  "outside.popover.hint": "Drop from the file manager, or paste from a browser or a screenshot with Ctrl+V",
  "lookalikes.vs.toDo.duplicates": "Keep one, send the others to the trash",
  "toast.deletingOff": "Moving files to the trash is switched off in Settings › Files.",
  "toast.hint.nothingToPaste":
    "The clipboard holds no files or picture. Copy files here or in the file manager, or drag them in from the file manager.",
  "toast.hint.foldersKept": "Only files go to the trash; the folders selected stay where they are.",
  "assistants.connect.missing": "smidja is not beside the app in this build, so no program can connect.",
  "assistants.commandLine":
    "smidja is also your own command-line tool. Its commands, such as smidja find and smidja tag add, are yours at a terminal: Access, Tools and Never send do not govern them, only smidja mcp.",
  "assistants.calls.reveal": "Show in the file manager",
  "ext.perm.file.sources.line": "The origin recorded with the file, the settled sources, the sidecars' facts",
});
