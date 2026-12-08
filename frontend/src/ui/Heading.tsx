import type { ComponentChildren, JSX } from "preact";
import { Button } from "./Button";
import { cx, has } from "./cx";
import { useFold } from "./fold";
import { Icon } from "./Icon";

/** 1: the title of a tab's page. 2: what a panel shows. 3: the label over a group of a sidebar or a panel. 4: the header over a group of items. */
export type HeadingLevel = 1 | 2 | 3 | 4;

export interface HeadingProps {
  /** 1: a tab's page (20px). 2: what a panel shows (15px, the default). 3: a group of a sidebar or a panel (12px, mute). 4: a group of items in a grid or a list (13px strong, a line under it). */
  level?: HeadingLevel;
  /** The heading's words. */
  title: ComponentChildren;
  /** A few words beside the title, in mute, such as the kind and the place. */
  meta?: string;
  /** How many, beside the title: count type at levels 1 to 3, a count Badge at level 4. */
  count?: string;
  /** Short text at the right, in mute. */
  note?: string;
  /** Whether the group is shown. With it, or with defaultOpen or onToggle, the heading folds: the chevron and the title are one button. Leave out to let it keep its own state. */
  open?: boolean;
  /** Open at first, keeping its own state. Default open. */
  defaultOpen?: boolean;
  /** Called with the state a press of the fold asks for. */
  onToggle?: (open: boolean) => void;
  /** Tooltip of the fold, such as Hide sites. */
  toggleLabel?: string;
  /** One line at the right while folded, such as kind, size and dimensions. */
  summary?: string;
  /** Label of one small button at the right, such as Copy all. */
  action?: string;
  onAction?: () => void;
  /** One control at the right in place of action, such as a MenuButton, or a row of them (a fragment of Buttons): space-2 apart, wrapping under the title when narrow. */
  end?: ComponentChildren;
  /** Stays at the top of the scrolling panel while its group is scrolled. */
  sticky?: boolean;
  /** Level 3 only: the label without its padding, its words in line with what is under it, for a group inside a panel, a card or a box of facts. In a sidebar it keeps the padding. */
  flush?: boolean;
  /** The title kept whole on one line; the meta, the note and the summary give way, cut with an ellipsis (a role's name on Models). */
  oneLine?: boolean;
  /** Level 4: makes the whole header a button. The event tells whether Ctrl or Shift was held. Not with a fold; a pressed heading draws no `action` or `end`, which would be a control inside its button. */
  onClick?: (event: MouseEvent) => void;
  /** Tooltip of the heading. */
  tooltip?: string;
  /** One or two lines under the title, in mute: what it is, or what to do. Levels 1 and 2. */
  children?: ComponentChildren;
}

export interface HeadingFoldProps {
  open: boolean;
  small: boolean;
  label: string | undefined;
  onToggle: () => void;
  children: ComponentChildren;
}

/** The fold of a heading: the chevron and the title as one button. */
function HeadingFold({ open, small, label, onToggle, children }: HeadingFoldProps): JSX.Element {
  return (
    <button type="button" class="ap-heading__fold" aria-expanded={open} title={label} onClick={onToggle}>
      <Icon name={open ? "chevron-down" : "chevron-right"} size={small ? 12 : 16} />
      <span>{children}</span>
    </button>
  );
}

export interface HeadingEndProps {
  note: string | undefined;
  /** The summary, already dropped unless the heading is folded. */
  summary: string | undefined;
  end: ComponentChildren;
  action: string | undefined;
  onAction: (() => void) | undefined;
  small: boolean;
}

/** The right of a heading: a note, the summary while folded, and one small button or control. */
function HeadingEnd({ note, summary, end, action, onAction, small }: HeadingEndProps): JSX.Element | null {
  const hasEnd = end !== undefined && end !== null && end !== false;
  if (!has(note) && !has(summary) && !hasEnd && !action) return null;
  return (
    <span class="ap-heading__end">
      {has(note) ? <span class="ap-heading__note">{note}</span> : null}
      {has(summary) ? <span class="ap-heading__summary">{summary}</span> : null}
      {hasEnd ? end : null}
      {action ? (
        <Button size={small ? "xs" : "sm"} variant={small ? "plain" : "quiet"} onClick={() => onAction?.()}>
          {action}
        </Button>
      ) : null}
    </span>
  );
}

/** The heading tag of a level, h1 to h4. */
const TAGS = { 1: "h1", 2: "h2", 3: "h3", 4: "h4" } as const satisfies Record<HeadingLevel, string>;

export interface HeadingLineProps extends HeadingProps {
  /** The fold, already worked out: whether it folds, whether it is open, the press. */
  folds: boolean;
  shown: boolean;
  toggle: () => void;
  /** The heading is a button as a whole: no control is drawn inside it. */
  press: boolean;
}

/** The line of a heading: the title or its fold, the words and count beside it, and its end. */
function HeadingLine({
  level = 2,
  title,
  meta,
  count,
  note,
  folds,
  shown,
  toggle,
  toggleLabel,
  summary,
  action,
  onAction,
  end,
  onClick,
  press,
}: HeadingLineProps): JSX.Element {
  const small = level >= 3;
  const Title = !folds && onClick !== undefined ? "span" : TAGS[level];
  return (
    <div class="ap-heading__line">
      <Title class="ap-heading__title">
        {folds ? (
          <HeadingFold open={shown} small={small} label={toggleLabel} onToggle={toggle}>
            {title}
          </HeadingFold>
        ) : (
          title
        )}
      </Title>
      {has(meta) ? <span class="ap-heading__meta">{meta}</span> : null}
      {has(count) ? <span class={level === 4 ? "ap-badge ap-badge--count" : "ap-heading__count"}>{count}</span> : null}
      <HeadingEnd
        note={note}
        summary={folds && !shown ? summary : undefined}
        end={press ? undefined : end}
        action={press ? undefined : action}
        onAction={onAction}
        small={small}
      />
    </div>
  );
}

/** The classes of a heading: its level and what it does. */
function headingClass(props: HeadingProps, folds: boolean, open: boolean, press: boolean): string {
  const { level = 2, sticky = false, flush = false, oneLine = false } = props;
  return cx(
    "ap-heading",
    `ap-heading--l${level}`,
    flush && level === 3 && "ap-heading--flush",
    folds && "ap-heading--fold",
    folds && !open && "is-closed",
    sticky && "ap-heading--sticky",
    press && "ap-heading--button",
    oneLine && "ap-heading--oneline",
  );
}

/** One heading, four levels: a tab's page, a panel, a group of a sidebar or a panel, a group of items. Any level can fold. */
export function Heading(props: HeadingProps): JSX.Element {
  const { open, defaultOpen, onToggle, onClick, tooltip, children } = props;
  const fold = useFold(open, defaultOpen, onToggle);
  const press = !fold.folds && onClick !== undefined;
  const body = children === undefined || children === null ? null : <p class="ap-heading__body">{children}</p>;
  const classes = headingClass(props, fold.folds, fold.open, press);
  if (press) {
    return (
      <button type="button" class={classes} title={tooltip} onClick={onClick}>
        <HeadingLine {...props} press folds={fold.folds} shown={fold.open} toggle={fold.toggle} />
        {body}
      </button>
    );
  }
  return (
    <div class={classes} title={tooltip}>
      <HeadingLine {...props} press={false} folds={fold.folds} shown={fold.open} toggle={fold.toggle} />
      {body}
    </div>
  );
}
