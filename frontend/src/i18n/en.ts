// The English catalogue: every string the app writes (ADR 0030). Its keys
// and the values each message takes are the type every other language must
// satisfy. Sentence case; whole sentences; `{name}` marks a value.

import { defineMessages } from "./message";

export const en = defineMessages({
  // Toolbar
  "toolbar.places": "Places",
  "toolbar.up": "Up one folder",
  "toolbar.address.label": "Folder path",
  "toolbar.address.placeholder": "Type a folder path and press Enter",
  "toolbar.sort.label": "Sort by",

  // Sort keys, and the chosen one with the direction of its order
  "sort.created": "Added",
  "sort.modified": "Changed",
  "sort.name": "Name",
  "sort.size": "Size",
  "sort.ascending": "{name} ↑",
  "sort.descending": "{name} ↓",

  // Places
  "places.loading": "Loading…",
  "places.folders": "Folders",
  "places.drives": "Drives",

  // The open folder
  "folder.path.label": "Folder path",
  "folder.empty.title": "This folder is empty",
  "folder.empty.onlyFolders": "No files here, only folders",

  // Files
  "files.label": "Files",
  "files.count": { one: "{count} file", other: "{count} files" },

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
  "error.reveal_failed": "Could not show the file: {detail}",
  "error.drives_failed": "Could not list the drives: {detail}",
  "error.busy": "Something else is using this. Try again in a moment.",
});
