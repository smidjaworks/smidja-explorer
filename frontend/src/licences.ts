// The licences on the page "About and diagnostics": what the app is built
// from that others made, from the list the build embedded in Go. Read once,
// when the page first shows it; the list does not change while the app runs.

import { signal } from "@preact/signals";
import * as api from "./api";
import type { LicensedPart, Licences } from "./api";
import { t } from "./i18n";

/** The list, or null until it is read. */
export const licences = signal<Licences | null>(null);
/** Why it could not be read; null when it was. */
export const failed = signal<api.ApiError | null>(null);

/** The parts of the program a component is in, in the order the page lists them. */
export const parts = ["app", "go", "npm", "font", "worker"] as const;
export type Part = (typeof parts)[number];

/** The components of one part, under its heading. */
export interface LicenceGroup {
  part: Part;
  title: string;
  items: readonly LicensedPart[];
}

/** Reads the list, unless it has been read. */
export async function load(): Promise<void> {
  if (licences.value) return;
  try {
    licences.value = await api.licences();
    failed.value = null;
  } catch (err) {
    failed.value = api.toApiError(err);
  }
}

/** The components by part, each part under its heading; a part with none is left out. */
export function groups(l: Licences): LicenceGroup[] {
  return parts
    .map((part) => ({
      part,
      title: t(`about.licences.part.${part}`),
      items: (l.parts ?? []).filter((p) => p.part === part),
    }))
    .filter((g) => g.items.length > 0);
}

/** The text of a component's licence; empty when the list has none for it. */
export const textOf = (l: Licences, p: LicensedPart): string => l.texts?.[p.text] ?? "";
