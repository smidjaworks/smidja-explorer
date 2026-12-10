// The list block (components §7): rows of one thing each, a title, a line
// under it, a state and a few actions; Up and Down move between rows.

import type { JSX } from "preact";
import { t } from "../../i18n";
import { Icon, isIconName } from "../Icon";
import { moveFocus, wrapping } from "../keys";
import { ListRow, type ListCell } from "../ListRow";
import { Status } from "../Status";
import type { BlockEnv, BlockProps } from "./env";
import { ActionButton, usePresser, type Presser } from "./parts/ActionButton";
import { FileRef } from "./parts/FileRef";
import { statusTone } from "./StateBlocks";
import type { ListBlock, ListItem } from "./types";

/** The tracks of a list's rows: the file or icon, the words, the state, the actions. */
const COLUMNS = "auto minmax(0, 1fr) auto auto";

/** Rows of one thing each; a row's click or Enter sends the list's choose, Delete a row's action that asks for it. */
export function ListBlockView({ block, env }: BlockProps<ListBlock>): JSX.Element {
  const presser = usePresser(env);
  const onKey = (event: KeyboardEvent): void => {
    moveFocus(event, '[role="row"]', wrapping("vertical"));
    pressKeyed(event, block, presser);
  };
  return (
    <div class="xb-list" role="grid" aria-label={t("ext.list.label")} onKeyDown={onKey}>
      {block.items.map((item, i) => (
        <ListItemRow key={item.id} item={item} first={i === 0} block={block} env={env} presser={presser} />
      ))}
      {presser.dialog}
    </div>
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
  const choose = block.choose;
  const action =
    event.key === "Enter" && choose ? { id: choose, label: "" } : item.actions?.find((a) => a.keys === event.key);
  if (!action) return;
  event.preventDefault();
  presser.pressItem(action, { item: item.id }, item.id);
}

export interface ListItemRowProps {
  item: ListItem;
  /** The first row is the list's one stop for Tab; the arrows move from it. */
  first: boolean;
  block: ListBlock;
  env: BlockEnv;
  presser: Presser;
}

/** One row: its file (a press opens the viewer) or icon, its title and detail, its state, its actions. */
function ListItemRow({ item, first, block, env, presser }: ListItemRowProps): JSX.Element {
  const choose = block.choose;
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
    { text: <RowActions item={item} env={env} /> },
  ];
  return (
    <ListRow
      cells={cells}
      columns={COLUMNS}
      wrap
      grid
      tabIndex={first ? 0 : -1}
      {...(choose ? { onClick: () => presser.pressItem({ id: choose, label: "" }, { item: item.id }, item.id) } : {})}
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

/** A row's actions, at most three, each sending {"item"}. */
function RowActions({ item, env }: { item: ListItem; env: BlockEnv }): JSX.Element {
  return (
    <span class="xb-row">
      {(item.actions ?? []).map((a) => (
        <ActionButton key={a.id} item={a} env={env} values={{ item: item.id }} on={item.id} />
      ))}
    </span>
  );
}
