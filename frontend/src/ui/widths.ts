// The width tokens a Popover or a Dialog takes as a number, and the
// breakpoints a view measures its own width against (tokens.json): the
// test beside this file keeps them equal to the tokens.

/** column-md: a popover with a list, such as Choose tags' list or the file log's days. */
export const COLUMN_MD = 320;

/** column-lg: a popover with a form or a picture, such as Choose tags, the colour, a look-alike group, image and size search. */
export const COLUMN_LG = 400;

/** column-xl: the tag manager's compact list beside the chosen tag and its files (board 248). */
export const COLUMN_XL = 560;

/** dialog-wide: a dialog that holds a list rather than a question, such as the copies of the library. */
export const DIALOG_WIDE = 620;

/** breakpoint narrow: under it a tool page stacks its columns into one, and a row drops its line. */
export const BREAK_NARROW = 640;

/** breakpoint medium: under it a page's side column goes under the main one, or folds into segments. */
export const BREAK_MEDIUM = 900;

/** breakpoint wide: under it two columns stand one under the other. */
export const BREAK_WIDE = 1100;

/** breakpoint broad: from it the window has room for a third region, the tag manager's files of the chosen tag (board 248). */
export const BREAK_BROAD = 2400;
