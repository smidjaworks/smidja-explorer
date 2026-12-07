// The UI's calls to Go: Settings › Storage (board 70).
// Only the files of this folder talk to Go (ADR 0019).

import { StorageMeasured as StorageMeasuredEvent } from "../../bindings/events";
import type {
  Storage as StorageDTO,
  StorageDrive as StorageDriveDTO,
  StorageDuplicates,
  StorageFolder as StorageFolderDTO,
  StorageFormat,
  StorageItem,
  StorageTable,
} from "../../bindings/reflib/internal/api/models";
import * as StorageService from "../../bindings/reflib/internal/app/feature/datafolder/storageservice";
import { on } from "./internal";

export type { StorageDuplicates, StorageFormat, StorageItem, StorageTable };
/** A library folder with its files by extension, largest first. */
export interface StorageFolder extends Omit<StorageFolderDTO, "exts"> {
  exts: StorageFormat[];
}
/** A drive by its root, with what the library keeps on it: "data", "models", "library". */
export interface StorageDrive extends Omit<StorageDriveDTO, "holds"> {
  holds: string[];
}
/** What the library takes on disk, as last measured. */
export interface Storage extends Omit<StorageDTO, "data" | "models" | "tables" | "folders" | "drives"> {
  data: StorageItem[];
  models: StorageItem[];
  tables: StorageTable[];
  folders: StorageFolder[];
  drives: StorageDrive[];
}
export const storageOf = (s: StorageDTO): Storage => ({
  ...s,
  data: s.data ?? [],
  models: s.models ?? [],
  tables: s.tables ?? [],
  folders: (s.folders ?? []).map((f) => ({ ...f, exts: f.exts ?? [] })),
  drives: (s.drives ?? []).map((d) => ({ ...d, holds: d.holds ?? [] })),
});
/** The last measurement, made now when there is none; its slow part follows with storage.measured. */
export const storage = (): Promise<Storage> => StorageService.Storage().then(storageOf);
/** Measures again: the quick part at once, the slow part in the background. */
export const measureStorage = (): Promise<Storage> => StorageService.MeasureStorage().then(storageOf);
/** Calls back when a measurement's slow part is there. */
export const onStorageMeasured = (fn: () => void): (() => void) => on(StorageMeasuredEvent, () => fn());
