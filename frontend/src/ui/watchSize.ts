/** Calls `measure` now and whenever the element's box changes its size; where sizes cannot be watched, now only. Returns what stops it: an effect's cleanup. */
export function watchSize(el: Element, measure: () => void): () => void {
  measure();
  if (typeof ResizeObserver === "undefined") return () => undefined;
  const watch = new ResizeObserver(measure);
  watch.observe(el);
  return () => watch.disconnect();
}
