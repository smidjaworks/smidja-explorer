// The likeness two items need to be in one group, which Tighter and Looser
// move a step at a time: the look-alikes' (lookalikes.ts) and the
// description groups' (descriptiongroups.ts). Go makes the groups again at
// the new likeness; what is read after that is each one's own.

import { signal, type ReadonlySignal } from "@preact/signals";
import * as problem from "./problem";

/** Half a point: a likeness this near a bound is at it. */
const NEAR = 0.005;

/** The bounds a likeness stays within, from 0 to 1. */
export interface LikenessBounds {
  min: number;
  max: number;
}

/** What a page of groups says of the likeness they are made at. */
export interface LikenessRead {
  tau: number;
  minTau: number;
  maxTau: number;
}

/** A likeness, and Tighter and Looser on it. */
export interface Likeness {
  /** The likeness two items need to be joined, from 0 to 1. */
  readonly tau: ReadonlySignal<number>;
  /** The bounds Looser and Tighter stop at, from 0 to 1. */
  readonly bounds: ReadonlySignal<LikenessBounds>;
  /** Tighter or Looser is making the groups again: both wait. */
  readonly moving: ReadonlySignal<boolean>;
  /** Whether Tighter cannot move the likeness further up. */
  atTightest(): boolean;
  /** Whether Looser cannot move the likeness further down. */
  atLoosest(): boolean;
  /** Tighter: items must be more alike to be joined. A press while one moves, or at the bound, does nothing. */
  tighter(): Promise<void>;
  /** Looser: items less alike are joined too. */
  looser(): Promise<void>;
  /** Takes what a page of groups says. */
  took(page: LikenessRead): void;
}

/** What moves a likeness, and what follows. */
export interface LikenessOptions {
  /** Asks Go for a step up; answers the likeness now. */
  tighter: () => Promise<number>;
  /** Asks Go for a step down; answers the likeness now. */
  looser: () => Promise<number>;
  /** The likeness moved: the groups are read again. Both buttons wait until it is done. */
  moved: (tighter: boolean) => Promise<void>;
}

/** A likeness, not read yet. */
export function likeness(o: LikenessOptions): Likeness {
  const tau = signal(0);
  const bounds = signal<LikenessBounds>({ min: 0, max: 1 });
  const moving = signal(false);
  const atTightest = (): boolean => tau.value >= bounds.value.max - NEAR;
  const atLoosest = (): boolean => tau.value <= bounds.value.min + NEAR;
  const move = async (call: () => Promise<number>, tighter: boolean): Promise<void> => {
    if (moving.value || (tighter ? atTightest() : atLoosest())) return;
    moving.value = true;
    try {
      if (await problem.attempt(async () => (tau.value = await call()))) await o.moved(tighter);
    } finally {
      moving.value = false;
    }
  };
  return {
    tau,
    bounds,
    moving,
    atTightest,
    atLoosest,
    tighter: () => move(o.tighter, true),
    looser: () => move(o.looser, false),
    took(page) {
      tau.value = page.tau;
      bounds.value = { min: page.minTau, max: page.maxTau };
    },
  };
}
