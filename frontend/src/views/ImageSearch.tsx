// Search with an image (design board 72): the plain icon button after the
// search field, whose tooltip names the drop and the paste, and its
// popover, a second way in: an area that takes a drop, Ctrl+V while it is
// open, and "Choose a file…". Without the image similarity model the
// button is disabled with the reason, and the popover shows it in place of
// the area. The only markup written here is layout.

import type { JSX } from "preact";
import { useRef } from "preact/hooks";
import * as drag from "../dragging";
import { titleWith } from "../commandtext";
import { t } from "../i18n";
import * as outside from "../outside";
import { openModels } from "../tabs";
import {
  Banner,
  COLUMN_LG,
  Button,
  DropTarget,
  Icon,
  Popover,
  useDrop,
  type DropProps,
  type Point,
  under,
} from "../ui";
import { cx } from "../ui/cx";
import { outsideOffText } from "./similarText";

/** What a place that takes files from Explorer to search with is as a drop target: the attributes Go reads, and the drag's handlers; the label by the pointer says what the drop does. */
export function searchDrop(): DropProps {
  return {
    files: drag.searchDropTarget,
    onDragOver: (e) => drag.overSearch(e, outside.block()),
    onDragLeave: drag.leave,
    onDrop: drag.end,
  };
}

/** The classes of a field or a button that takes a search drop: a DropTarget's, edge outside (board 72). */
export const outsideDrop = (classes: string): string => cx("ap-droptarget", "ap-drop--outside", classes);

/** Ctrl+V in the popover pastes the picture on the clipboard. */
function onPopoverKey(event: KeyboardEvent): void {
  if (event.key.toLowerCase() !== "v" || !event.ctrlKey || event.altKey || event.shiftKey) return;
  event.preventDefault();
  void outside.paste();
}

/** Closes the popover. */
function close(): void {
  outside.popover.value = null;
}

/** The area of the popover: a drop, a paste, or a file chosen with the system's dialog. */
function DropArea(): JSX.Element {
  return (
    <DropTarget edge="area" {...searchDrop()}>
      <Icon name="find-similar" size={24} />
      <span class="image-drop__title">{t("outside.popover.drop")}</span>
      <span class="image-drop__hint">{t("outside.popover.hint")}</span>
      <Button size="sm" onClick={() => void outside.choose()}>
        {t("outside.popover.choose")}
      </Button>
    </DropTarget>
  );
}

export interface ImagePopoverProps {
  /** Where it floats: under the button. */
  at: Point;
}

/** The button's tooltip: Ctrl V beside it only while it would search with the picture on the clipboard; with files cut or copied in the app it pastes them (board 158). */
const imageTitle = (): string =>
  outside.pastesPicture() ? titleWith(t("outside.button.title"), "browser", "paste") : t("outside.button.title");

/** The popover of the button: the area, or the banner without the model; and what is kept of the image. */
function ImagePopover({ at }: ImagePopoverProps): JSX.Element {
  const block = outside.block();
  return (
    <Popover
      title={t("outside.popover.title")}
      at={at}
      width={COLUMN_LG}
      onClose={close}
      closeLabel={t("outside.popover.close")}
      autoFocus
    >
      <div class="image-search" onKeyDown={onPopoverKey}>
        {block ? (
          <Banner action={t("outside.openModels")} onAction={openModels}>
            {outsideOffText(block)}
          </Banner>
        ) : (
          <DropArea />
        )}
        <span class="image-search__note">{t("outside.popover.note")}</span>
      </div>
    </Popover>
  );
}

/** The button after the search field: a drop on it searches with the image; a press opens its popover. */
export function ImageSearchButton(): JSX.Element {
  const box = useRef<HTMLSpanElement>(null);
  const drop = useDrop<HTMLSpanElement>(searchDrop());
  const block = outside.block();
  const at = outside.popover.value;
  const toggle = (): void => {
    outside.popover.value = at ? null : under(box.current);
  };
  return (
    <span
      class={outsideDrop(cx("toolbar__image", drop.classes))}
      ref={(el: HTMLSpanElement | null) => {
        box.current = el;
        drop.ref.current = el;
      }}
      {...drop.attributes}
      {...drop.handlers}
    >
      <Button
        variant="plain"
        icon="find-similar"
        iconOnly
        disabled={block !== undefined}
        {...(block ? { reason: outsideOffText(block) } : {})}
        aria-label={t("outside.button")}
        title={imageTitle()}
        onClick={toggle}
      />
      {at ? <ImagePopover at={at} /> : null}
    </span>
  );
}
