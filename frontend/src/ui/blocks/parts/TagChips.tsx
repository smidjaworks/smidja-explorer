import type { JSX } from "preact";
import { formatPercent, t } from "../../../i18n";
import { Chip } from "../../Chip";
import type { BlockEnv } from "../env";
import { sendAction } from "./ActionButton";

export interface TagChipsProps {
  names: readonly string[];
  env: BlockEnv;
  /** Parallel to names, 0 to 1: drawn as the chip's confidence. */
  confidence?: readonly number[];
  /** The action each chip sends with {"tag": name}; without it a library tag's chip opens its files. */
  action?: string;
  /** Inside a table's row: the chips cut to the cell's width. */
  truncate?: boolean;
}

/**
 * Tag names as chips: a name the library has as its tag, another (or one
 * given with a confidence) as a suggested chip. A press sends the block's
 * action (not again while it waits), or does what a library tag does
 * everywhere; a plain chip does nothing.
 */
export function TagChips({ names, env, confidence, action, truncate = false }: TagChipsProps): JSX.Element {
  return (
    <span class="xb-chips">
      {names.map((name, i) => (
        <TagChip
          key={`${name}#${i}`}
          name={name}
          env={env}
          sure={confidence?.[i]}
          action={action}
          truncate={truncate}
        />
      ))}
    </span>
  );
}

export interface TagChipProps {
  name: string;
  env: BlockEnv;
  sure: number | undefined;
  action: string | undefined;
  truncate: boolean;
}

/** One name's chip. */
function TagChip({ name, env, sure, action, truncate }: TagChipProps): JSX.Element {
  const known = env.knownTags.has(name);
  const press = pressOf(name, env, action, known);
  return (
    <Chip
      variant={known && sure === undefined ? "tag" : "suggested"}
      {...(sure === undefined ? {} : { confidence: formatPercent(sure) })}
      {...(press ? { onClick: press.run, pressLabel: press.label } : {})}
      truncate={truncate}
      {...(truncate ? { title: name } : {})}
    >
      {name}
    </Chip>
  );
}

/** What a press on a chip does, and its name: the block's action, or opening a library tag's files. */
function pressOf(
  name: string,
  env: BlockEnv,
  action: string | undefined,
  known: boolean,
): { run: () => void; label: string } | null {
  if (action !== undefined) {
    return { run: () => sendAction(env, action, { tag: name }, name), label: name };
  }
  if (!known) return null;
  return { run: () => env.openTag(name), label: t("ext.tags.open", { name }) };
}
