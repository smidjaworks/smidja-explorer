/** Joins the class names that are set. */
export function cx(...names: (string | false | null | undefined)[]): string {
  return names.filter(Boolean).join(" ");
}

/** True for a value worth showing: a zero count is, an empty string is not. */
export function has(value: string | number | null | undefined): value is string | number {
  return value !== undefined && value !== null && value !== "";
}
