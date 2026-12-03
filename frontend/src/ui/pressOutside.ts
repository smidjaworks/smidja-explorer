import { useLayoutEffect, useRef } from "preact/hooks";

/**
 * With `on`, calls onClose on a press or a right click anywhere outside the
 * node `inside` gives, and lets the press go on: a right click outside closes
 * and opens that place's menu in the same press. Heard on the window before
 * anything else, so a press that something stops still closes. Shared by
 * Floating (outside it and what holds it) and a Popover drawn in place.
 */
export function usePressOutside(inside: () => Node | null | undefined, on: boolean, onClose: () => void): void {
  const latest = useRef({ inside, onClose });
  latest.current = { inside, onClose };
  useLayoutEffect(() => {
    if (!on) return undefined;
    const press = (event: MouseEvent): void => {
      const box = latest.current.inside();
      if (event.target instanceof Node && box?.contains(event.target)) return;
      latest.current.onClose();
    };
    window.addEventListener("mousedown", press, true);
    window.addEventListener("contextmenu", press, true);
    return () => {
      window.removeEventListener("mousedown", press, true);
      window.removeEventListener("contextmenu", press, true);
    };
  }, [on]);
}
