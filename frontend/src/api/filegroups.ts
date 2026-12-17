// The UI's calls to Go: file groups, several files shown and handled as one (ADR 0083, board 257).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  FileGroup as FileGroupDTO,
  GroupFile as GroupFileDTO,
  GroupMark,
  NewName,
} from "../../bindings/reflib/internal/api/models";
import * as FileGroupService from "../../bindings/reflib/internal/app/feature/filegrouping/filegroupservice";

// Make and Ungroup are steps of undo; Go sends files.changed after them, and
// the lists are read again.

export type { GroupMark, NewName };

/** What a file of a group is to the one shown (api.GroupLead, ...). */
export type GroupRole = "lead" | "subtitle" | "sidecar" | "raw" | "part";
const roles: readonly GroupRole[] = ["lead", "subtitle", "sidecar", "raw", "part"];

/** A file of a group; a role the UI does not know is one grouped by hand. */
export interface GroupFile extends Omit<GroupFileDTO, "role"> {
  role: GroupRole;
}

/** A group: the file shown first, the others by name. */
export interface FileGroup extends Omit<FileGroupDTO, "files"> {
  files: GroupFile[];
}

const fileOf = (f: GroupFileDTO): GroupFile => ({ ...f, role: roles.find((r) => r === f.role) ?? "part" });

/** The group a file is in; null for none. */
export const groupOfFile = (file: number): Promise<FileGroup | null> =>
  FileGroupService.Of(file).then((g) => (g ? { ...g, files: (g.files ?? []).map(fileOf) } : null));
/** Makes the files one group, lead the one shown. */
export const groupFiles = (lead: number, files: readonly number[]): Promise<void> =>
  FileGroupService.Make(lead, [...files]);
/** Takes the files out of their groups; the group of a file shown for one ends. */
export const ungroupFiles = (files: readonly number[]): Promise<void> => FileGroupService.Ungroup([...files]);
/** How many files go when these do, those of the groups they lead among them. */
export const countWithGroups = (files: readonly number[]): Promise<number> => FileGroupService.Count([...files]);
/** The files a rename of a file to name renames with it. */
export const renamedWith = (file: number, name: string): Promise<NewName[]> =>
  FileGroupService.Renamed(file, name).then((n) => n ?? []);
