// The list block (components §7): rows of one thing each, a title, a line
// under it, a state and a few actions; Up and Down move between rows.

import type { JSX } from "preact";
import { useState } from "preact/hooks";
import { t } from "../../i18n";
import { Icon, isIconName } from "../Icon";
import { moveFocus, wrapping } from "../keys";
import { ListRow, type ListCell } from "../ListRow";
import { Status } from "../Status";
import type { BlockEnv, BlockProps } from "./env";
import { chooseItem, usePresser, type Presser } from "./parts/ActionButton";
import { FileRef } from "./parts/FileRef";
import { RowActions } from "./parts/RowActions";
import { statusTone } from "./StateBlocks";
import type { ListBlock, ListItem } from "./types";

/** The tracks of a list's rows: the file or icon, the words, the state, the actions. */
const COLUMNS = "auto minmax(0, 1fr) auto auto";

/** The row a focus event came to, by its place among the list's rows; undefined for a control inside a row. */
function rowOf(event: FocusEvent, block: ListBlock): ListItem | undefined {
  const { target, currentTarget } = event;
  if (!(target instanceof HTMLElement) || !(currentTarget instanceof HTMLElement)) return undefined;
  return block.items[Array.from(currentTarget.querySelectorAll('[role="row"]')).indexOf(target)];
}

/** Rows of one thing each; a row's click or Enter sends the list's choose, Delete a row's action that asks for it. */
export function ListBlockView({ block, env }: BlockProps<ListBlock>): JSX.Element {
  const presser = usePresser(env);
  // The row Tab comes back to: the one focused last while it is still in the list, else the first.
  const [focused, setFocused] = useState<string | undefined>(undefined);
  const stop = block.items.some((item) => item.id === focused) ? focused : block.items[0]?.id;
  const onKey = (event: KeyboardEvent): void => {
    moveFocus(event, '[role="row"]', wrapping("vertical"));
    pressKeyed(event, block, presser);
  };
  return (
    <>
      <div
        class="xb-list"
        role="grid"
        aria-label={env.heading ?? t("ext.list.label")}
        onKeyDown={onKey}
        onFocusCapture={(event) => {
          const item = rowOf(event, block);
          if (item) setFocused(item.id);
        }}
      >
        {block.items.map((item) => (
          <ListItemRow key={item.id} item={item} stop={item.id === stop} block={block} env={env} presser={presser} />
        ))}
      </div>
      {presser.dialog}
    </>
  );
}

/** Enter or Delete on a row: the list's choose (Enter), else the row's action that names the key. */
function pressKeyed(event: KeyboardEvent, block: ListBlock, presser: Presser): void {
  if (event.key !== "Enter" && event.key !== "Delete") return;
  const { target, currentTarget } = event;
  if (!(target instanceof HTMLElement) || !(currentTarget instanceof HTMLElement)) return;
  const rows = Array.from(currentTarget.querySelectorAll('[role="row"]'));
  const item = block.items[rows.indexOf(target)];
  if (!item) return;
  const choose = chooseItem(block);
  const action = event.key === "Enter" && choose ? choose : item.actions?.find((a) => a.keys === event.key);
  if (!action) return;
  event.preventDefault();
  presser.pressItem(action, { item: item.id }, item.id);
}

export interface ListItemRowProps {
  item: ListItem;
  /** The list's one stop for Tab, the row focused last (at first the first); the arrows move from it. */
  stop: boolean;
  block: ListBlock;
  env: BlockEnv;
  presser: Presser;
}

/** One row: its file (a press opens the viewer) or icon, its title and detail, its state, its actions. */
function ListItemRow({ item, stop, block, env, presser }: ListItemRowProps): JSX.Element {
  const choose = chooseItem(block);
  const cells: (ListCell | string)[] = [
    leadCell(item, env),
    {
      text: (
        <span class="xb-item">
          <span class="xb-item__title">{item.title}</span>
          {item.detail ? <span class="xb-item__detail">{item.detail}</span> : null}
        </span>
      ),
    },
    item.status ? { text: <Status tone={statusTone(item.status.tone)}>{item.status.text}</Status> } : "",
    { text: <RowActions items={item.actions ?? []} env={env} on={item.id} presser={presser} /> },
  ];
  return (
    <ListRow
      cells={cells}
      columns={COLUMNS}
      wrap
      grid
      tabIndex={stop ? 0 : -1}
      {...(choose ? { onClick: () => presser.pressItem(choose, { item: item.id }, item.id) } : {})}
    />
  );
}

/** A row's lead: its file's thumbnail as a press that opens the viewer, else its icon, else nothing. */
function leadCell(item: ListItem, env: BlockEnv): ListCell | string {
  const ref = item.ref;
  const file = ref === undefined ? undefined : env.file(ref);
  if (ref !== undefined && file) {
    return {
      text: <FileRef file={file} named={false} />,
      onClick: () => env.openFile(ref),
      pressLabel: t("ext.file.open", { name: file.name }),
    };
  }
  if (item.icon !== undefined && isIconName(item.icon)) return { text: <Icon name={item.icon} /> };
  return "";
}
