// The UI's calls to Go: metadata files beside the pictures (ADR 0061 §5,
// board 118). The writing runs as an exchange of kind "metadata": its
// progress, Stop and result come with the export's (exchange.ts).
// Only the files of this folder talk to Go (ADR 0019).

import type {
  MetadataChoices,
  MetadataCounts,
  MetadataFailure,
  MetadataPlan,
  MetadataResult,
  MetadataScope,
} from "../../bindings/reflib/internal/api/models";
import * as MetadataService from "../../bindings/reflib/internal/app/feature/metafiles/metadataservice";

export type { MetadataChoices, MetadataCounts, MetadataFailure, MetadataPlan, MetadataResult, MetadataScope };

/** Why a metadata file was not written (api.MetaReadOnly, ...). */
export type MetadataReason = "read_only" | "disk_full" | "too_long" | "missing" | "changed" | "not_xmp" | "failed";
export const METADATA_REASONS: readonly MetadataReason[] = [
  "read_only",
  "disk_full",
  "too_long",
  "missing",
  "changed",
  "not_xmp",
  "failed",
];
/** A reason Go sent, as one of the list; one the UI does not know is "failed". */
export const metadataReasonOf = (code: string): MetadataReason => METADATA_REASONS.find((r) => r === code) ?? "failed";

/** The scope of the pictures picked. */
export const filesScope = (files: readonly number[]): MetadataScope => ({
  files: [...files],
  dir: 0,
  below: false,
  sequence: 0,
});
/** The scope of a folder, with its subfolders when below. */
export const dirScope = (dir: number, below: boolean): MetadataScope => ({ files: null, dir, below, sequence: 0 });
/** The scope of a confirmed sequence. */
export const sequenceScope = (sequence: number): MetadataScope => ({ files: null, dir: 0, below: false, sequence });

/** What writing metadata files for the scope would meet. */
export const metadataPlan = (scope: MetadataScope): Promise<MetadataPlan> => MetadataService.Plan(scope);
/** Starts writing them; its progress and result arrive with onExchange. */
export const writeMetadata = (scope: MetadataScope, choices: MetadataChoices): Promise<void> =>
  MetadataService.Write(scope, choices);
