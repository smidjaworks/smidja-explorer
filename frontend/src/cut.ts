// A name cut short by an ellipsis shows in full as a tooltip; a name that
// fits has none. The width is read when the pointer comes over the name,
// so a panel made wider or narrower is right the next time.

/** Whether the element's text is wider than the element, so the ellipsis cuts it. */
export function isCut(el: HTMLElement): boolean {
  return el.scrollWidth > el.clientWidth;
}

/** Gives the element the full text as its tooltip while the text is cut short, and none otherwise. */
export function titleWhenCut(el: HTMLElement, text: string): void {
  if (isCut(el)) el.title = text;
  else el.removeAttribute("title");
}
