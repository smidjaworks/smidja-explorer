// The menu of a pin (design board 34), the menu of a pin whose folder or
// file is gone, and the icon picker the menu opens under the pin.

import type { JSX } from "preact";
import type { Pin } from "../api";
import { t, textFor } from "../i18n";
import * as pm from "../pinmenu";
import * as pins from "../pins";
import { IconPicker, Menu, type MenuEntry, type TintOption } from "../ui";
import { Popover } from "./Popover";

/** The key that does the same as a command, where there is one. */
const hints: Partial<Record<pm.PinCommand, string>> = {
  open: "key.open",
  newTab: "key.middleClick",
  copyPath: "key.copyPath",
  rename: "key.rename",
  up: "key.pinUp",
  down: "key.pinDown",
  unpin: "key.pin",
};

/** One command of the menu, with its key; the first is the one Enter would run. */
function item(pin: Pin, command: pm.PinCommand, first: boolean): MenuEntry<pm.PinCommand> {
  const hint = hints[command];
  return {
    value: command,
    label: t(`pins.menu.${command}`),
    ...(hint ? { hint: textFor(hint) ?? "" } : {}),
    ...(first ? { active: true } : {}),
    disabled: pm.isIdle(pin, command),
  };
}

/** The menu's entries, in the order of the board. */
function items(pin: Pin): MenuEntry<pm.PinCommand>[] {
  return pm.commandsFor(pin).map((c, i) => (c === "-" ? "-" : item(pin, c, i === 0)));
}

/** The colours a pin's icon takes, by their names. */
const tintOptions = (): TintOption[] => pins.pinTints.map((value) => ({ value, label: t(`pins.tint.${value}`) }));

/** The open menu of a pin, and its icon picker; nothing while neither is open. */
export function PinMenu(): JSX.Element | null {
  const open = pm.menu.value;
  if (!open) return <PinIconPicker />;
  return (
    <Popover at={open.at} onClose={pm.close}>
      <Menu
        autoFocus
        aria-label={t("pins.menu.label", { name: pins.labelOf(open.pin) })}
        items={items(open.pin)}
        onSelect={pm.run}
        onClose={pm.close}
      />
    </Popover>
  );
}

/** The icon picker of a pin: a choice shows at once in its row; Escape or a click outside closes it. */
function PinIconPicker(): JSX.Element | null {
  const on = pm.picker.value;
  if (!on) return null;
  const pin = pins.list.value.find((p) => p.id === on.pin.id) ?? on.pin;
  const tint = pins.tintOf(pin);
  const icon = pins.iconOf(pin);
  return (
    <Popover at={on.at} onClose={pm.closePicker}>
      <IconPicker
        autoFocus
        aria-label={t("pins.icon.label")}
        icons={pins.pinIcons}
        value={icon}
        iconLabel={(name) => textFor(`icon.${name}`) ?? name}
        onChange={(name) => void pins.setIcon(pin, pins.pinIconOf(name) ?? icon, tint)}
        tints={tintOptions()}
        tint={tint}
        onTint={(next) => void pins.setIcon(pin, icon, next)}
        onClose={pm.closePicker}
      />
    </Popover>
  );
}
