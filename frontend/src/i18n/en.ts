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
  "toolbar.sort.label": "Sort by",
  "toolbar.view.label": "View",

  // The three ways to draw a folder
  "view.grid": "Grid",
  "view.list": "List",
  "view.details": "Details",

  // Sort keys, and the chosen one with the direction of its order
  "sort.created": "Added",
  "sort.modified": "Changed",
  "sort.name": "Name",
  "sort.size": "Size",
  "sort.ascending": "{name} ↑",
  "sort.descending": "{name} ↓",

  // The sidebar and its folder tree
  "sidebar.label": "Folders",
  "sidebar.loading": "Loading…",
  "sidebar.library": "Library folders",
  "sidebar.thisPc": "This PC",
  "tree.expand": "Show the folders in {name}",
  "tree.collapse": "Hide the folders in {name}",

  // The open folder
  "folder.path.label": "Folder path",
  "folder.folders": "Folders",
  "folder.files": "Files",
  "folder.loading": "Reading the folder…",
  "folder.empty.title": "This folder is empty",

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
  "menu.entry.label": "Actions for the selection",
  "menu.folder.label": "Actions for this folder",

  // Key hints, as the key map writes them
  "key.open": "Enter",
  "key.copyPath": "Ctrl Shift C",
  "key.refresh": "F5",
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
  "viewer.keys.hint": "Left and Right: previous and next · F: flip · G: grey · Esc: back to the folder",

  // Toasts
  "toast.pathsCopied": { one: "{count} path copied", other: "{count} paths copied" },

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
  "error.search_unavailable": "This search is not available yet",
  "error.not_built": "Not built yet",
  "error.reveal_failed": "Could not show it in Explorer: {detail}",
  "error.open_failed": "Could not open the file: {detail}",
  "error.copy_failed": "Could not copy to the clipboard",
  "error.drives_failed": "Could not list the drives: {detail}",
  "error.busy": "Something else is using this. Try again in a moment.",
});
