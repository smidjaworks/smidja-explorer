import type { ComponentChildren, JSX, RefObject } from "preact";
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { MenuButton } from "./MenuButton";
import { asOverflowed, fitCount, px, widthOf, type Overflowed } from "./overflow";

export interface SelectionBarProps {
  /** How many items are selected. */
  summary: string;
  /** Their total size, in mono type. */
  detail?: string;
  /** Names the toolbar. */
  "aria-label"?: string;
  /** The More button's words, at the bar's end, where the buttons that do not fit go; without it nothing is moved. */
  moreLabel?: string;
  /** Buttons for what can be done with the selection; the last (Clear) always stays in the bar. */
  children?: ComponentChildren;
}

/** The parts of the bar the fit is read from. */
interface Parts {
  bar: HTMLDivElement | null;
  actions: HTMLSpanElement | null;
  more: HTMLSpanElement | null;
}

/** The buttons of the bar, in order: the elements of the actions but More. */
const buttonsOf = (p: Parts): HTMLElement[] =>
  Array.from(p.actions?.children ?? []).filter((el): el is HTMLElement => el instanceof HTMLElement && el !== p.more);

/** The room the buttons have: the bar's width less its padding, the summary and the detail. */
function roomOf(p: Parts): number {
  const bar = p.bar;
  if (!bar) return 0;
  const style = getComputedStyle(bar);
  const before = Array.from(bar.children).filter((el) => el !== p.actions);
  const gap = px(style.columnGap);
  return (
    widthOf(bar) - px(style.paddingLeft) - px(style.paddingRight) - before.reduce((a, el) => a + widthOf(el) + gap, 0)
  );
}

/** Shows every button, then hides those that do not fit; the hidden ones, as the menu lists them. */
function arrange(p: Parts): HTMLElement[] {
  const buttons = buttonsOf(p);
  buttons.forEach((el) => el.removeAttribute("data-over"));
  const items = buttons.slice(0, -1);
  const widths = items.map(widthOf);
  if (widths.every((w) => w === 0) || !p.actions) return [];
  const gap = px(getComputedStyle(p.actions).columnGap);
  const pinned = widthOf(buttons[buttons.length - 1] ?? null);
  const fit = fitCount({ widths, pinned, more: widthOf(p.more), room: roomOf(p), gap });
  const over = items.slice(fit);
  over.forEach((el) => el.setAttribute("data-over", ""));
  return over;
}

/** Keeps what fits in the bar, measured at each change of its size or its buttons, and the rest for the More menu. */
function useOverflow(on: boolean): { refs: OverflowRefs; over: Overflowed[]; choose: (i: number) => void } {
  const bar = useRef<HTMLDivElement>(null);
  const actions = useRef<HTMLSpanElement>(null);
  const more = useRef<HTMLSpanElement>(null);
  const hidden = useRef<HTMLElement[]>([]);
  const [over, setOver] = useState<Overflowed[]>([]);
  useLayoutEffect(() => {
    if (!on) return;
    const run = (): void => {
      const now = { bar: bar.current, actions: actions.current, more: more.current };
      hidden.current = arrange(now);
      const next = hidden.current.map(asOverflowed);
      setOver((was) => (JSON.stringify(was) === JSON.stringify(next) ? was : next));
    };
    run();
    const sizes = new ResizeObserver(run);
    if (bar.current) sizes.observe(bar.current);
    const changes = new MutationObserver(run);
    if (actions.current)
      changes.observe(actions.current, {
        childList: true,
        subtree: true,
        characterData: true,
        attributeFilter: ["disabled", "title", "aria-label"],
      });
    return () => {
      sizes.disconnect();
      changes.disconnect();
    };
  }, [on]);
  const choose = (i: number): void => hidden.current[i]?.click();
  return { refs: { bar, actions, more }, over, choose };
}

interface OverflowRefs {
  bar: RefObject<HTMLDivElement | null>;
  actions: RefObject<HTMLSpanElement | null>;
  more: RefObject<HTMLSpanElement | null>;
}

/** The bar shown while items are selected; its buttons are children, and those that do not fit go into More at its end, the last (Clear) always shown. */
export function SelectionBar({
  summary,
  detail,
  "aria-label": ariaLabel,
  moreLabel,
  children,
}: SelectionBarProps): JSX.Element {
  const { refs, over, choose } = useOverflow(moreLabel !== undefined);
  const idle = over.length === 0;
  return (
    <div class="ap-selbar" role="toolbar" aria-label={ariaLabel} ref={refs.bar}>
      <span class="ap-selbar__summary">{summary}</span>
      {detail ? <span class="ap-mono">{detail}</span> : null}
      <span class="ap-selbar__actions" ref={refs.actions}>
        {children}
        {moreLabel !== undefined ? (
          <span
            class={idle ? "ap-selbar__more ap-selbar__more--idle" : "ap-selbar__more"}
            ref={refs.more}
            {...(idle ? { "aria-hidden": "true", inert: true } : {})}
          >
            <MenuButton
              label={moreLabel}
              size="sm"
              variant="plain"
              align="end"
              items={over.map((o, i) => ({
                value: i,
                label: o.label,
                disabled: o.disabled,
                ...(o.title ? (o.disabled ? { reason: o.title } : { hint: o.title }) : {}),
              }))}
              onSelect={choose}
            />
          </span>
        ) : null}
      </span>
    </div>
  );
}
