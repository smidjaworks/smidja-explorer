// The theme: Paper, Graphite, or the one Windows uses (ADR 0023). The
// stylesheet follows the system unless the root element names a theme.

/** The themes the settings offer, in the order the board draws them. */
export const themes = ["paper", "graphite", "system"] as const;
export type Theme = (typeof themes)[number];

/** A stored value as a theme; anything else follows the system. */
export function asTheme(value: string | undefined): Theme {
  return themes.find((theme) => theme === value) ?? "system";
}

/** Sets the theme on the root element; "system" leaves it to the system. */
export function applyTheme(theme: Theme, root: HTMLElement = document.documentElement): void {
  if (theme === "system") delete root.dataset["theme"];
  else root.dataset["theme"] = theme;
}
