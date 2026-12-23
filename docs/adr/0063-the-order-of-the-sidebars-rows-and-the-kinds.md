# 0063: The order of the sidebar's rows and of the kinds of tags

Status: Accepted (by recommendation: the owner asked to go with the recommendations, 2026-12-04, board 123).

## Context

Board 103 puts the sidebar's sections in the owner's order, set in Settings › Sidebar and from a heading's menu. The owner asked to order the rows inside the sections too, and the kinds of tags, by a drag and in Settings.

## Decision

1. **Every section's rows have one order**, the same in the sidebar and in Settings › Sidebar's "Inside the sections": one Disclosure per section, folded at first, the order now as its summary. A drag of a row, or Ctrl+Shift+Up and Down on it, moves it in either place.
2. **Which orders each section offers**:

   | Section                          | Orders                                                                                                                    | Default                                                                     | Dragged in the sidebar                |
   |----------------------------------|---------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------|---------------------------------------|
   | Pinned, Collections, Saved views | Your order (kept with them in `library.db`: `MovePin`, `MoveCollection`, `MoveView`)                                      | as made                                                                     | yes; Favourites stays first           |
   | To sort out                      | Your order of its five rows                                                                                               | To review, Duplicates, Look-alikes, This might be a sequence, Missing files | yes                                   |
   | In the pictures (board 153)      | Your order of its two rows                                                                                                | People, Descriptions                                                        | yes                                   |
   | Library folders                  | By name, Your order                                                                                                       | By name                                                                     | no: a drag in a tree means files      |
   | Medium                           | Your order of its five groups                                                                                             | Photo, Art, AI-generated, Screenshot, Video                                       | no: a drag there gives files a medium |
   | Sites                            | By count, By name, Your order; Not known last                                                                             | By count                                                                    | yes                                   |
   | Batches                          | newest first, not ordered                                                                                                 |                                                                             | no                                    |
   | This PC                          | Your order of the standard folders and drives                                                                             | as Go lists them                                                            | no: a tree                            |
   | Tags in this view                | your tags first in your order (`SidebarTags`, as Settings › Tags and Choose tags); then the most used by count or by name | by count                                                                    | your tags only                        |

3. **Your order joins a section's choice once the owner moves a row**; a move in a section sorted by a rule makes it Your order. Choosing a rule again keeps Your order to come back to; Default order forgets it. A row that comes and goes (a drive, a site, a row of To sort out without a count) keeps its place; a new one goes where the default puts it.
4. **The sidebar's rows that move are ReorderList rows** (the design system's one component for an ordered list), which gains `pressed` (a filter turned on), `alert` (the count as an alert Badge) and `drop` (the row also takes files, as a DropTarget; a row of the list dragged over it is never that drop), and rows not dragged without `onMove`. A dragged row carries no files: a collection or a tag still takes files dropped on it ([board 104](../../design/canvas/project/UiDragAndDrop.dc.html)).
5. **The kinds of tags have one order**, set in Settings › Tags under the table of kinds (a ReorderList with each kind's icon and its own Default order), and followed everywhere kinds are listed: the viewer's tags and suggestions, Review's groups, the tag manager, the kind menus, the tiles' chips and the table itself (`kinds.ts`, `kindOrder`).
6. **Stored in the settings**, not a table: `Settings.ItemOrders`, by list (`work`, `pictures`, `library`, `medium`, `sites`, `pc`, `tags`, `kinds`), a sort (`""` for the default, `name`, `count`, `own`) and the keys in the owner's order, kept while another sort is chosen. `SaveItemOrder(list, order)` has a call of its own, like `SaveList`; Go refuses a list or a sort `api.ItemOrderLists` does not name (`item_order`), reads one no longer offered as the default, keeps at most 1,000 keys, and an order with no sort and no keys takes the entry away. `Set` leaves it.
7. **Back to the defaults** in Settings › Sidebar also puts every section's rows back, but not the pins, collections and saved views, whose order is what the owner made; no step of undo, as the sections.
8. **An ordered list in Settings stops at the reading length** (`measure`): the sections and their rows, the viewer's parts, the kinds and the tags shown first, and Inside the sections' folds, so a row's own control or a fold's summary stays near its name while the section takes the window's width.

## Consequences

- Putting rows in order is the UI's (`itemorder.ts`, pure but for reading the settings); Go only keeps and checks the orders, so `smidja` and the MCP tools are not touched.
- The sidebar's flat lists (pins, collections, saved views, To sort out, In the pictures, sites, Tags in this view) are all ReorderLists, so they look and behave alike.
- A key is the UI's own: a folder's path, a site's id, a kind's or a row's name. A folder renamed on disk falls back to its default place.
