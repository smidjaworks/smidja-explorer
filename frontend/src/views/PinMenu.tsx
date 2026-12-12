// The menu of a pin (design board 34), the menu of a pin whose folder or
// file is gone, and the icon picker the menu opens under the pin.

import type { JSX } from "preact";
import { run } from "../commands";
import { t, textFor } from "../i18n";
import * as pm from "../pinmenu";
import * as pins from "../pins";
import { Floating, IconPicker, type MenuEntry, type TintOption } from "../ui";
import { commandItem, type LineLook } from "./commandLines";
import { MenuAt } from "./MenuAt";
import { dirsLook } from "./nsfwLines";

/** One command of the menu, with its key; the first is the one Enter would run. A middle click is no key: its words are the catalogue's. */
function item(on: pm.OnPin, command: pm.PinCommand, first: boolean): MenuEntry<pm.PinCommand> {
  const look: LineLook = {
    ...(command === "newTab" ? { hint: t("key.middleClick") } : {}),
    ...(first ? { active: true } : {}),
    ...(command === "nsfw" ? dirsLook([pm.markable(on.pin)]) : {}),
  };
  return commandItem("pin", command, look, on);
}

/** The menu's entries, in the order of the board. */
function items(on: pm.OnPin): MenuEntry<pm.PinCommand>[] {
  return pm.commandsFor(on.pin).map((c, i) => (c === "-" ? "-" : item(on, c, i === 0)));
}

/** The colours a pin's icon takes, by their names. */
const tintOptions = (): TintOption[] => pins.pinTints.map((value) => ({ value, label: t(`pins.tint.${value}`) }));

/** The open menu of a pin, and its icon picker; nothing while neither is open. */
export function PinMenu(): JSX.Element | null {
  const open = pm.menu.value;
  if (!open) return <PinIconPicker />;
  return (
    <MenuAt
      at={open.at}
      label={t("pins.menu.label", { name: pins.labelOf(open.pin) })}
      items={items(open)}
      onSelect={(command) => run("pin", command, open)}
      onClose={pm.close}
    />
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
    <Floating at={on.at} onClose={pm.closePicker}>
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
    </Floating>
  );
}
