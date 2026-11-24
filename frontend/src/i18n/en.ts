// The English catalogue: every string the app writes (ADR 0030). Its keys
// and the values each message takes are the type every other language must
// satisfy. Sentence case; whole sentences; `{name}` marks a value.

import { defineMessages } from "./message";

export const en = defineMessages({
  // Toolbar
  "toolbar.back": "Back",
  "toolbar.forward": "Forward",
  "toolbar.up": "Up one folder",
  "toolbar.address.label": "Folder path",
  "toolbar.address.placeholder": "Type a folder path and press Enter",
  "toolbar.filter.label": "Filter by name",
  "toolbar.filter.placeholder": "Search this folder by name",
  "toolbar.kind.label": "Kind of file",
  "filter.kind.all": "All",
  "filter.kind.image": "Images",
  "filter.kind.video": "Video",
  "filter.kind.other": "Other",
  "toolbar.sort.label": "Sort by",
  "toolbar.view.label": "View",
  "toolbar.settings": "Settings",

  // The three ways to draw a folder
  "view.grid": "Grid",
  "view.list": "List",
  "view.details": "Details",

  // Sort keys, and the chosen one with the direction of its order
  "sort.created": "Added",
  "sort.modified": "Changed",
  "sort.name": "Name",
  "sort.size": "Size",
  "sort.kind": "Kind",
  "sort.ext": "File type",
  "sort.ascending": "{name} ↑",
  "sort.descending": "{name} ↓",
  // A column of the details view while the files are sorted by several keys: Kind 1 ↑.
  "sort.ascendingAt": "{name} {place} ↑",
  "sort.descendingAt": "{name} {place} ↓",
  "sort.two": "{first}, then {second}",
  "sort.three": "{first}, then {second}, then {third}",
  "sort.more": "More",
  "sort.first": "First",
  "sort.then": "Then",
  "sort.way": "Direction",
  "sort.way.az": "A to Z",
  "sort.way.za": "Z to A",
  "sort.way.newest": "Newest first",
  "sort.way.oldest": "Oldest first",
  "sort.way.largest": "Largest first",
  "sort.way.smallest": "Smallest first",
  "sort.add": "Add a key",
  "sort.remove": "Take this key out",
  "sort.oneKey": "Back to one key",
  "sort.useDefault": "Use the default order",

  // The sidebar and its folder tree
  "sidebar.label": "Folders",
  "sidebar.loading": "Loading…",
  "sidebar.library": "Library folders",
  "sidebar.thisPc": "This PC",
  "sidebar.tagsInView": "Tags in this view",
  "tree.expand": "Show the folders in {name}",
  "tree.collapse": "Hide the folders in {name}",

  // The open folder
  "folder.path.label": "Folder path",
  "folder.folders": "Folders",
  "folder.files": "Files",
  "folder.loading": "Reading the folder…",
  "folder.empty.title": "This folder is empty",
  "folder.nomatch.title": "Nothing matches these filters",
  "folder.nomatch.clear": "Clear filters",

  // A folder that cannot be shown, by the reason of its error (api.APIError.Reason)
  "folder.problem.folder_unreadable": "Windows does not allow reading this folder",
  "folder.problem.folder_missing": "This folder does not exist",
  "folder.problem.folder_unknown": "This folder is no longer known",
  "folder.problem.read_failed": "This folder could not be read",
  "folder.problem.retry": "Try again",

  // Files
  "files.label": "Files",
  "files.count": { one: "{count} file", other: "{count} files" },
  "folders.count": { one: "{count} folder", other: "{count} folders" },

  // The details view: its columns, and the kind of a file from its code
  // (contracts.MediaKind) and the extension of its name, or without one
  "details.name": "Name",
  "details.size": "Size",
  "details.kind": "Kind",
  "details.tags": "Tags",
  "details.changed": "Changed",
  "kind.folder": "Folder",
  "kind.image": "{type} image",
  "kind.video": "{type} video",
  "kind.document": "{type} document",
  "kind.text": "{type} text file",
  "kind.other": "{type} file",
  "kind.plain.image": "Image",
  "kind.plain.video": "Video",
  "kind.plain.document": "Document",
  "kind.plain.text": "Text file",
  "kind.plain.other": "File",

  // The selection
  "selection.label": "Selection",
  "selection.count": { one: "{count} selected", other: "{count} selected" },
  "selection.clear": "Clear",

  // What can be done with a file or a folder: the context menus and the selection bar
  "action.open": "Open",
  "action.reveal": "Show in Explorer",
  "action.copyPath": "Copy path",
  "action.copyFolderPath": "Copy path of this folder",
  "action.refresh": "Look for changes now",
  "action.recycle": "Move to the recycle bin",
  "menu.entry.label": "Actions for the selection",
  "menu.folder.label": "Actions for this folder",

  // Key hints, as the key map writes them
  // Tags by hand (boards 24 and 26)
  "tags.title": "Tags",
  "tags.add": "Add a tag",
  "tags.new": 'New tag "{name}"',
  // A tag found by another of its names: prim (also: prim_)
  "tags.alsoNamed": "{name} (also: {alias})",
  "tags.kindAndCount": "{kind} · {count}",
  "tags.kind.general": "General",
  "tags.kind.character": "Character",
  "tags.kind.series": "Series",
  "tags.kind.artist": "Artist",
  "tags.kind.medium": "Medium",
  "tags.kind.subject": "Subject",
  "tags.takeOff": 'Take "{name}" off',
  "tags.takeOffAll": 'Take "{name}" off every file',
  "tags.putOnAll": 'Put "{name}" on every file',
  "tags.editor.title": { one: "Tags of {count} file", other: "Tags of {count} files" },
  "tags.editor.onAll": { one: "On {count} file", other: "On all {count}" },
  "tags.editor.onSome": "On some",
  "tags.editor.add": { one: "Add a tag to {count} file", other: "Add a tag to all {count}" },
  "tags.editor.none": "None of these files has a tag yet.",
  "tags.editor.hint":
    'A click on a tag under "On some" puts it on every file. The cross takes a tag off every file that has it.',
  "tags.editor.done": "Done",
  // The tags of a file in a row of the details view, already joined: dusk, rim light
  "tags.list": "{names}",
  "tags.filter.remove": 'Stop filtering by "{name}"',
  "tags.menu.label": "Tag {name}",
  "tags.menu.filter": "Show files with this tag",
  "tags.menu.unfilter": "Stop filtering by this tag",
  "tags.menu.describe": "Edit description",
  "tags.describe.title": 'Describe "{name}"',
  "tags.describe.label": "Description",
  "tags.describe.hint":
    "Say what an image with this tag shows, in a sentence or two. The description is optional. Later it is what the models are given to find images for the tag.",
  "tags.describe.save": "Save",
  "tags.describe.cancel": "Cancel",

  "key.open": "Enter",
  "key.copyPath": "Ctrl Shift C",
  "key.refresh": "F5",
  "key.delete": "Del",
  "key.tag": "T",
  "key.filter": "Ctrl K",
  "key.views": "Ctrl+1 grid · Ctrl+2 list · Ctrl+3 details",

  // The viewer
  "viewer.back": "Back to {name}",
  "viewer.position": "{index} of {total}",
  "viewer.zoom.label": "Size of the picture",
  "viewer.zoom.fit": "Fit",
  "viewer.zoom.full": "100%",
  "viewer.flip": "Flip",
  "viewer.grey": "Grey",
  "viewer.delete": "Delete",
  "viewer.previous": "Previous file",
  "viewer.next": "Next file",
  "viewer.strip.label": "Files near this one",
  "viewer.file": "File",
  "viewer.fact.name": "Name",
  "viewer.fact.folder": "Folder",
  "viewer.fact.dimensions": "Dimensions",
  "viewer.fact.created": "Created",
  "viewer.dimensions": "{width} × {height}",
  "viewer.openExternal": "Open with the default program",
  "viewer.note": "Note",
  "viewer.note.hint": "Notes are saved as you type.",
  "viewer.keys": "Keys",
  "viewer.keys.hint": "Left and Right: previous and next · F: flip · G: grey · T: add a tag · Esc: back to the folder",

  // The question before a delete (ADR 0033). {names} is the first few names;
  // {count} in "delete.more" is how many files come after them.
  "delete.title": { one: "Move {count} file to the recycle bin?", other: "Move {count} files to the recycle bin?" },
  "delete.more": { one: "{names} and {count} other file", other: "{names} and {count} other files" },
  "delete.body": "You can put them back from the Windows recycle bin. Their notes are kept in case you do.",
  "delete.confirm": { one: "Move {count} file", other: "Move {count} files" },
  "delete.cancel": "Cancel",

  // Settings
  "settings.title": "Settings",
  "settings.back": "Back",
  "settings.sections": "Sections of the settings",
  "settings.section.folders": "Folders",
  "settings.section.files": "Files",
  "settings.library.title": "Library folders",
  "settings.library.add": "Add a folder",
  "settings.library.pick": "Choose a library folder",
  "settings.library.hint":
    "Files in these folders, and everything under them, are tagged and searchable. Any other folder can still be browsed.",
  "settings.library.remove": "Remove",
  "settings.library.refused": "This folder cannot be a library folder",
  "settings.library.dismiss": "Close",
  "settings.library.scanning": { one: "Scanning: {count} file so far", other: "Scanning: {count} files so far" },
  "settings.library.waiting": "Waiting to be scanned",
  "settings.library.watching": "Watching",
  "settings.library.missing": "Folder not found",
  "settings.library.failed": "Could not be scanned",
  "settings.files": "Files",
  "settings.allowDelete": "Allow deleting files",
  "settings.allowDelete.off": "While this is off, the app cannot remove any file.",
  "settings.defaultOrder": "Default order",
  "settings.defaultOrder.hint":
    "Every folder without an order of its own follows it, so a change here shows in all of them at once. An order picked in a folder stays with that folder.",
  "settings.allowDelete.how":
    "When it is on, Delete moves the selected files to the Windows recycle bin, after asking. The app never deletes a file for good and never empties the recycle bin. Folders cannot be deleted here.",

  // Toasts
  "toast.pathsCopied": { one: "{count} path copied", other: "{count} paths copied" },
  "toast.deleted": { one: "{count} file moved to the recycle bin", other: "{count} files moved to the recycle bin" },
  "toast.skipped": {
    one: "{count} file was left where it is: it changed on disk",
    other: "{count} files were left where they are: they changed on disk",
  },

  // The kind of a file, by its code (contracts.MediaKind). Shown in capitals
  // on the tile of a file whose name has no extension.
  "file.kind.image": "IMAGE",
  "file.kind.video": "VIDEO",
  "file.kind.document": "DOCUMENT",
  "file.kind.text": "TEXT",
  "file.kind.other": "OTHER",

  // The worker's state, by its code (api.WorkerState.State)
  "worker.state.starting": "Worker starting",
  "worker.state.ready": "Worker ready",
  "worker.state.restarting": "Worker restarting",
  "worker.state.failed": "Worker not running",

  // The strip at the top of the window (design boards 10 and 11).
  "tabs.label": "Open folders and tools",
  "tabs.starting": "Starting",
  "tabs.new": "New tab",
  "tabs.close": "Close tab",
  "window.minimise": "Minimise",
  "window.maximise": "Maximise",
  "window.close": "Close",

  // The background work's pill (design board 10).
  "jobs.thumbnails": "Thumbnails {done} of {total}",
  "jobs.paused": "Paused by you",
  "jobs.held.game": "Paused: a game is running",
  "jobs.held.battery": "Paused: on battery",
  "jobs.pause": "Pause",
  "jobs.resume": "Resume",
  "jobs.failed": { one: "{count} file could not be processed", other: "{count} files could not be processed" },
  "jobs.stopped.disk_full": "Stopped: the data drive is full",
  "jobs.stopped.write_failed": "Stopped: changes could not be saved",
  "jobs.stopped.worker": "Worker not running",

  // What stops the work until it is dealt with, as a banner at the foot of
  // the open folder (design board 28).
  "stop.disk_full.title": "The data drive is full.",
  "stop.disk_full.text":
    "Background work has stopped. Thumbnails already made still show. Free some space on {drive}, then try again.",
  "stop.disk_full.textNoDrive":
    "Background work has stopped. Thumbnails already made still show. Free some space on the drive of the data folder, then try again.",
  "stop.write_failed.title": "Changes could not be saved.",
  "stop.write_failed.text":
    "Background work has stopped; what you see is still right. The log in the data folder says why.",
  "stop.worker.text": "The worker has stopped. Stored thumbnails still show; new ones cannot be made.",
  "stop.tryAgain": "Try again",
  "stop.restart": "Restart",

  // The queue (design board 29): a tab of its own.
  "queue.title": "Queue",
  "queue.heading.running": "Making thumbnails",
  "queue.text.running":
    "Thumbnails are made in the background for every image in the library folders, so folders open at once. What is on screen is always made first.",
  "queue.heading.paused": "Paused by you",
  "queue.text.paused": "Nothing new is made in the background until you resume.",
  "queue.text.held.game": "A full-screen program is in front. Work resumes by itself 2 minutes after it closes.",
  "queue.text.held.battery": "Work resumes by itself when the power is back.",
  "queue.heading.idle": "Nothing to do",
  "queue.text.idle": "Every image in the library folders has its thumbnail.",
  "queue.work": "Work",
  "queue.work.thumbnails": "Thumbnails",
  "queue.work.running": "Running",
  "queue.work.paused": "Paused",
  "queue.work.stopped": "Stopped",
  "queue.work.done": "Done",
  "queue.work.count": "{done} of {total}",
  "queue.worker": "Worker",
  "queue.worker.state.starting": "Starting",
  "queue.worker.state.ready": "Ready",
  "queue.worker.state.restarting": "Restarting",
  "queue.worker.state.failed": "Not running",
  "queue.worker.restarts": "Restarted since the app started",
  "queue.worker.restartCount": { one: "{count} time", other: "{count} times" },
  "queue.worker.lastStop": "Last stop",
  "queue.worker.stop.hung": "It took too long over a file",
  "queue.worker.stop.exited": "It exited by itself",
  "queue.worker.stop.start_failed": "It could not be started",
  "queue.worker.stop.protocol": "It is from another version of the app",
  "queue.worker.stop.not_found": "It was not found beside the app",
  "queue.worker.priority": "Priority",
  "queue.worker.priority.lowered": "Below normal, so other programs come first",
  "queue.worker.priority.normal": "Normal",
  "queue.failed": "Could not be processed",
  "queue.failed.retryAll": "Retry all",
  "queue.failed.showLog": "Open the log folder",
  "queue.failed.file": "File",
  "queue.failed.folder": "Folder",
  "queue.failed.reason": "Reason",
  "queue.failed.tries": "Tries",
  "queue.failed.none": "Every file was processed.",
  "queue.failed.hint":
    "A damaged or unsupported file is listed at once; any other is tried three times first. Double-click a row to show the file in its folder.",
  "queue.failed.more": "Showing the latest {shown} of {count}.",
  // Why a file could not be processed, by the code its job keeps.
  "queue.reason.decode_failed": "The file is damaged",
  "queue.reason.unsupported": "This format is not supported",
  "queue.reason.not_found": "The file is no longer there",
  "queue.reason.timeout": "It took too long over this file",
  "queue.reason.worker_crashed": "The worker stopped on this file",
  "queue.reason.other": "The file could not be processed",

  // Errors, by their reason (api.APIError.Reason) with the values the Go
  // side sends, then by their code (api.APIError.Code). An error the
  // catalogue knows neither way shows its own English message.
  "error.folder_missing": "This folder does not exist: {path}",
  "error.folder_unreadable": "This folder cannot be read: {path}",
  "error.read_failed": "Could not read {path}: {detail}",
  "error.folder_unknown": "This folder is no longer known",
  "error.file_unknown": "This file is no longer known",
  "error.path_not_full": "Type a full path, such as C:\\Pictures",
  "error.not_local_drive": "Library folders must be on a drive inside this computer",
  "error.network_drive":
    "{path} is on a network drive. Library folders must be on a drive inside this computer. You can still browse the folder.",
  "error.removable_drive":
    "{path} is on a removable drive. Library folders must be on a drive inside this computer. You can still browse the folder.",
  "error.library_in_data": "The app keeps its own data in or under {path}, so it cannot be a library folder.",
  "error.already_library": "{path} is already in the library: it is inside {library}.",
  "error.search_unavailable": "This search is not available yet",
  "error.not_built": "Not built yet",
  "error.reveal_failed": "Could not show it in Explorer: {detail}",
  "error.open_failed": "Could not open the file: {detail}",
  "error.copy_failed": "Could not copy to the clipboard",
  "error.drives_failed": "Could not list the drives: {detail}",
  "error.delete_off": "Deleting files is switched off in Settings",
  "error.no_recycle_bin": "This drive has no recycle bin, so nothing was deleted",
  "error.too_large_for_bin": "A file is too large for the recycle bin, so nothing was deleted",
  "error.delete_failed": "Could not move to the recycle bin: {detail}",
  "error.tag_unknown": "This tag is no longer known",
  "error.tag_name_empty": "A tag needs a name",
  "error.busy": "Something else is using this. Try again in a moment.",
});
