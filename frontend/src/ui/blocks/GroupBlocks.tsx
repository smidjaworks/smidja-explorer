// The blocks that hold blocks or buttons (components §8, §9): section,
// card, actions. A group inside a group is drawn as its blocks.

import type { JSX } from "preact";
import { Card } from "../Card";
import { cx } from "../cx";
import { Disclosure } from "../Disclosure";
import type { BlockEnv, BlockProps } from "./env";
import { sectionLevel } from "./host";
import { ActionButton } from "./parts/ActionButton";
import type { ActionItem, ActionsBlock, CardBlock, SectionBlock } from "./types";

/** A group that folds, at its place's level (a panel's group look at level 3); the owner's fold kept by its id for the place. Its blocks are drawn only while open. */
export function SectionBlockView({ block, env }: BlockProps<SectionBlock>): JSX.Element {
  if (env.nested) return env.drawInner(block.blocks, block.title);
  const open = env.folded(block.id, block.open ?? true);
  return (
    <Disclosure
      title={block.title}
      level={sectionLevel(env.place)}
      look="panel"
      {...(block.count ? { count: block.count } : {})}
      open={open}
      onToggle={(next) => env.setFold(block.id, next)}
    >
      {env.drawInner(block.blocks, block.title)}
    </Disclosure>
  );
}

/** A raised box of one thing: its title and note, its blocks, its actions at the foot. */
export function CardBlockView({ block, env }: BlockProps<CardBlock>): JSX.Element {
  if (env.nested) return env.drawInner(block.blocks, block.title);
  const actions = block.actions ?? [];
  return (
    <Card
      {...(block.title ? { title: block.title } : {})}
      {...(block.note ? { note: block.note } : {})}
      {...(actions.length > 0 ? { actions: <Buttons items={actions} env={env} /> } : {})}
    >
      {env.drawInner(block.blocks, block.title)}
    </Card>
  );
}

/** A row of buttons: the primary first at the start, last at the end (a dialog's foot); the forms without a submit go with the primary. */
export function ActionsBlockView({ block, env }: BlockProps<ActionsBlock>): JSX.Element {
  const end = block.align === "end";
  const primary = block.items.filter((a) => a.variant === "primary");
  const rest = block.items.filter((a) => a.variant !== "primary");
  const items = end ? [...rest, ...primary] : [...primary, ...rest];
  return (
    <div class={cx("xb-row", end && "xb-row--end")}>
      <Buttons items={items} env={env} gather />
    </div>
  );
}

export interface ButtonsProps {
  items: readonly ActionItem[];
  env: BlockEnv;
  /** The buttons of actions: the values of every form without a submit go with the primary, checked first; the others send none, so a field in error never holds them. */
  gather?: boolean;
}

/** Action items as Buttons, in their order. */
function Buttons({ items, env, gather = false }: ButtonsProps): JSX.Element {
  return (
    <>
      {items.map((item) => (
        <ActionButton
          key={item.id}
          item={item}
          env={env}
          {...(gather && item.variant === "primary" ? { values: () => env.forms.loose() } : {})}
        />
      ))}
    </>
  );
}
