import type { ComponentChildren, JSX } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { Button } from "./Button";
import { cx } from "./cx";

export interface PropertyItem {
  label: string;
  value: ComponentChildren;
  /** Set the value in mono type, for paths and raw text. */
  mono?: boolean;
  /** Show at most this many lines of the value, then a button that shows the rest. */
  clamp?: number;
}

export interface PropertyListProps {
  /** The rows, one pair each. */
  items: readonly PropertyItem[];
  /** Label of the button under a clamped value that is cut short. */
  moreLabel?: string;
}

export interface PropertyValueProps {
  item: PropertyItem;
  moreLabel: string | undefined;
}

/** True while the element holds more lines than it shows. */
function cutShort(element: HTMLElement): boolean {
  return element.scrollHeight > element.clientHeight + 1;
}

/** One value, clamped to its lines until the button shows the rest. */
function PropertyValue({ item, moreLabel }: PropertyValueProps): JSX.Element {
  const box = useRef<HTMLSpanElement>(null);
  const [whole, setWhole] = useState<boolean>(false);
  const [over, setOver] = useState<boolean>(false);
  const clamped = item.clamp !== undefined && !whole;
  useLayoutEffect(() => {
    const element = box.current;
    setOver(clamped && element !== null && cutShort(element));
  }, [clamped, item.value]);
  return (
    <dd class={cx(item.mono && "ap-mono")}>
      <span
        ref={box}
        class={cx("ap-props__value", clamped && "is-clamped")}
        style={clamped ? { WebkitLineClamp: item.clamp } : undefined}
      >
        {item.value}
      </span>
      {over && moreLabel ? (
        <Button variant="plain" size="xs" onClick={() => setWhole(true)}>
          {moreLabel}
        </Button>
      ) : null}
    </dd>
  );
}

/** Labels and their values, one pair to a row: the facts of a file, the metadata it carries. */
export function PropertyList({ items, moreLabel }: PropertyListProps): JSX.Element {
  return (
    <dl class="ap-props">
      {items.map((item) => (
        <div key={item.label} class="ap-props__row">
          <dt>{item.label}</dt>
          <PropertyValue item={item} moreLabel={moreLabel} />
        </div>
      ))}
    </dl>
  );
}
