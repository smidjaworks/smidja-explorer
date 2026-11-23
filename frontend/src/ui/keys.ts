// Arrow keys, Home and End move keyboard focus among the stops of a tab list or a menu.
// The elements on the page are the list, so nothing is kept in state.

export type Axis = "horizontal" | "vertical";

function step(key: string, axis: Axis): number {
  const back = axis === "horizontal" ? "ArrowLeft" : "ArrowUp";
  const forward = axis === "horizontal" ? "ArrowRight" : "ArrowDown";
  if (key === forward) return 1;
  return key === back ? -1 : 0;
}

/** The stop a key leads to, wrapping at both ends; undefined for a key that does not move. */
function destination(key: string, axis: Axis, at: number, count: number): number | undefined {
  if (key === "Home") return 0;
  if (key === "End") return count - 1;
  const by = step(key, axis);
  return by === 0 ? undefined : (at + by + count) % count;
}

/** Call from onKeyDown of the container. It acts only when the key was pressed on one of the stops. */
export function moveFocus(event: KeyboardEvent, selector: string, axis: Axis): void {
  const { currentTarget, target } = event;
  if (!(currentTarget instanceof HTMLElement) || !(target instanceof HTMLElement)) return;
  const stops = Array.from(currentTarget.querySelectorAll<HTMLElement>(selector));
  const at = stops.indexOf(target);
  if (at < 0) return;
  const to = destination(event.key, axis, at, stops.length);
  if (to === undefined) return;
  event.preventDefault();
  stops[to]?.focus();
}
