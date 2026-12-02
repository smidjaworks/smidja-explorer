// The UI's calls to Go: pins (board 34, ADR 0041).
// Only the files of this folder talk to Go (ADR 0019).

import { PinsChanged as PinsChangedEvent } from "../../bindings/events";
import type { PinDTO, PinList as PinListDTO } from "../../bindings/reflib/internal/api/models";
import * as PinService from "../../bindings/reflib/internal/app/pinservice";
import { on } from "./internal";

/** One pin of the sidebar: a folder or a file, with the owner's name, icon and tint. */
export type Pin = PinDTO;
/** Every pin in the owner's order, and whether one was ever made. */
export type PinList = PinListDTO;

export const pins = (): Promise<PinList> => PinService.Pins();
export const pinDir = (dir: number, at: number): Promise<Pin> => PinService.PinDir(dir, at);
export const pinFile = (file: number, at: number): Promise<Pin> => PinService.PinFile(file, at);
export const unpin = (pin: number): Promise<void> => PinService.Unpin(pin);
export const renamePin = (pin: number, label: string): Promise<void> => PinService.Rename(pin, label);
export const setPinIcon = (pin: number, icon: string, tint: string): Promise<void> =>
  PinService.SetIcon(pin, icon, tint);
export const movePin = (pin: number, to: number): Promise<void> => PinService.Move(pin, to);
export const lookAgainPin = (pin: number): Promise<Pin> => PinService.LookAgain(pin);
export const pointPinAt = (pin: number, path: string): Promise<Pin> => PinService.PointAt(pin, path);

/** Calls back when the pins changed, in this window or by a rename or move. Returns the function that stops it. */
export const onPinsChanged = (fn: () => void): (() => void) => on(PinsChangedEvent, () => fn());
