---
version: alpha
name: goble
description: Dark, dense, keyboard-friendly UI for a cross-platform desktop database manager, built on the Catppuccin Mocha palette.
colors:
  primary: "#CBA6F7"
  on-primary: "#11111B"
  secondary: "#89B4FA"
  on-secondary: "#11111B"
  background: "#1E1E2E"
  surface: "#181825"
  surface-lowest: "#11111B"
  surface-selected: "#313244"
  surface-hover: "#262637"
  link-surface: "#25293C"
  pending-surface: "#3A3038"
  added-surface: "#26332F"
  border-subtle: "#313244"
  border: "#45475A"
  text: "#CDD6F4"
  text-secondary: "#BAC2DE"
  text-muted: "#A6ADC8"
  text-faint: "#9399B2"
  success: "#A6E3A1"
  on-success: "#11111B"
  warning: "#FAB387"
  error: "#F38BA8"
  key: "#F9E2AF"
  focus: "#B4BEFE"
  connection-blue: "#89B4FA"
  connection-mauve: "#CBA6F7"
  connection-pink: "#F5C2E7"
  connection-red: "#F38BA8"
  connection-peach: "#FAB387"
  connection-yellow: "#F9E2AF"
  connection-green: "#A6E3A1"
  connection-teal: "#94E2D5"
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: 600
  headline-md:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: 600
  body-md:
    fontFamily: Inter
    fontSize: 13px
    fontWeight: 400
  body-strong:
    fontFamily: Inter
    fontSize: 13px
    fontWeight: 600
  label-md:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 500
  label-strong:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 600
  label-sm:
    fontFamily: Inter
    fontSize: 11px
    fontWeight: 500
  label-caps:
    fontFamily: Inter
    fontSize: 11px
    fontWeight: 600
    letterSpacing: 0.06em
  code-input:
    fontFamily: JetBrains Mono
    fontSize: 13px
    fontWeight: 400
  code-md:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: 400
  code-strong:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: 600
  code-link:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: 500
  code-sm:
    fontFamily: JetBrains Mono
    fontSize: 11px
    fontWeight: 400
  code-xs:
    fontFamily: JetBrains Mono
    fontSize: 10px
    fontWeight: 400
rounded:
  xs: 4px
  sm: 6px
  md: 8px
  lg: 10px
  xl: 12px
  full: 9999px
spacing:
  xxs: 4px
  xs: 6px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 40px
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.md}"
    padding: 0 16px
    height: 52px
  button-secondary:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.md}"
    padding: 0 16px
    height: 52px
  button-primary-compact:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-strong}"
    rounded: "{rounded.sm}"
    padding: 0 14px
    height: 32px
  button-commit:
    backgroundColor: "{colors.success}"
    textColor: "{colors.on-success}"
    typography: "{typography.label-strong}"
    rounded: "{rounded.sm}"
    padding: 0 12px
    height: 30px
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.code-input}"
    rounded: "{rounded.md}"
    padding: 0 12px
    height: 54px
  input-compact:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.code-md}"
    rounded: "{rounded.sm}"
    padding: 0 10px
    height: 32px
  input-url:
    backgroundColor: "{colors.surface-lowest}"
    textColor: "{colors.text}"
    typography: "{typography.code-input}"
    rounded: "{rounded.md}"
    padding: 0 12px
    height: 54px
  nav-tab:
    backgroundColor: "{colors.surface-lowest}"
    textColor: "{colors.text-muted}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.lg}"
    width: 64px
    height: 62px
  nav-tab-active:
    backgroundColor: "{colors.surface-selected}"
    textColor: "{colors.primary}"
  tree-item:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text-secondary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.sm}"
    height: 32px
  tree-item-selected:
    backgroundColor: "{colors.surface-selected}"
    textColor: "{colors.text}"
    typography: "{typography.body-strong}"
  connection-row:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.body-strong}"
    rounded: "{rounded.lg}"
    padding: 10px 12px
    height: 76px
  connection-row-hover:
    backgroundColor: "{colors.background}"
  connection-row-selected:
    backgroundColor: "{colors.surface-selected}"
  grid-header:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.code-strong}"
    padding: 7px 10px
  grid-cell:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    typography: "{typography.code-md}"
    padding: 0 10px
    height: 38px
  grid-cell-hover:
    backgroundColor: "{colors.surface-hover}"
  grid-cell-pending:
    backgroundColor: "{colors.pending-surface}"
    textColor: "{colors.warning}"
  fk-link:
    backgroundColor: "{colors.link-surface}"
    textColor: "{colors.secondary}"
    typography: "{typography.code-link}"
    rounded: "{rounded.xs}"
    padding: 3px 6px
  fk-link-active:
    backgroundColor: "{colors.secondary}"
    textColor: "{colors.on-secondary}"
  message-error:
    textColor: "{colors.error}"
    typography: "{typography.label-md}"
---

# goble

## Overview

goble is a lightweight desktop database manager for developers. It opens fast, stays out of the way, and makes relational data easy to follow. The interface should feel like a well-kept code editor: dark, quiet and dense, with color used to carry meaning.

Three ideas decide most questions:

- **Data comes first.** The table grid gets the most space and the strongest contrast. Navigation and controls sit on darker surfaces around it.
- **Relationships are one click away.** Foreign keys look clickable everywhere, and the referenced row opens beside the grid without replacing it.
- **Connecting takes one paste.** A connection URL is enough to test, save and connect. Detailed fields appear only when someone asks for them.

The product is dark only. There is no light theme, and no logo is placed in the UI.

## Colors

The palette is Catppuccin Mocha. Use these tokens rather than new hex values. Four surfaces are tints derived from it: `surface-hover`, `link-surface`, `pending-surface` and `added-surface`.

**Surfaces get darker as they move away from the data.**

- `background` (Base): the data grid, the form canvas and the active document tab.
- `surface` (Mantle): sidebars, side panel, grid header, toolbars and inputs.
- `surface-lowest` (Crust): the main navigation rail, the tab strip and the URL field.
- `surface-selected` (Surface 0): the selected row or tab.

**Accents each have one job.**

- `primary` (Mauve): the current location and the main action of a screen. Also outlines the URL paste area.
- `secondary` (Blue): foreign keys and links, and nothing else in the workspace. This keeps relationships recognizable at a glance.
- `success` (Green): Commit, a successful test, a live connection.
- `warning` (Peach): changes that are not committed yet.
- `error` (Red): failed actions and invalid input.
- `key` (Yellow): primary key columns.
- `focus` (Lavender): keyboard focus rings only.

**In the grid**, peach also colors numbers and green also colors short text codes, as in a syntax theme. An uncommitted cell must therefore always have its tinted background and outline too, never peach text alone.

**Text** steps down through `text`, `text-secondary`, `text-muted` and `text-faint`. `text-faint` is the dimmest step allowed for real text, and it belongs on `background`, `surface` or `surface-lowest` only.

**Connection colors** (`connection-*`) are chosen by the user to identify a connection. They have no built-in meaning, so always show the connection name with them, and the tag if there is one.

## Typography

Two families, split by what the text is:

- **Inter** is for the interface: headings, labels, buttons, navigation and messages.
- **JetBrains Mono** is for anything that comes from or goes to a database: cell values, column names, types, hosts, paths, URLs and form inputs.

If a string could be pasted into a terminal or a query, set it in JetBrains Mono.

The scale is small on purpose, because this is a desktop tool viewed up close. Body text is 13px and grid text is 12px. `headline-lg` is for the title of a form screen and `headline-md` for the title of a sidebar. `code-xs` is reserved for the data type under a column name. Uppercase is limited to `label-caps`, used for section labels in side panels.

## Layout

Screens are built from full-height columns with fixed sides and a fluid center. The reference frame is 1440 × 1024.

**Database workspace**, left to right:

| Region | Width | Content |
| --- | --- | --- |
| Navigation rail | 76px | Database (1), Query (2) |
| Schema sidebar | 240px | Table search, schema tree, connection footer with disconnect |
| Data area | Fluid | Document tabs, filter bar, grid, status bar |
| Reference panel | 320px, closable | The row a foreign key points to, and what references it |

**Connection screen**: a 380px list of saved connections, then a form centered in the remaining space with a maximum width of 1200px. It has no navigation rail, because nothing is open yet.

Spacing follows the `spacing` scale: 8px between related controls, 12–16px between fields, 24px between form sections and 40px above a form. Inside dense rows, 2–4px between lines is fine.

Two control densities exist, and they should not be mixed in one area:

- **Compact** (30–32px high) in the workspace, where space belongs to data.
- **Comfortable** (52–54px high, 16px text) on the connection screen, where people type carefully.

The app runs in a resizable window. When it narrows, the grid scrolls inside its own area and toolbars wrap.

## Elevation & Depth

Depth comes from surface color and 1px borders. There are no shadows, gradients or blurs.

- `border-subtle` separates regions and grid cells.
- `border` outlines controls and the bottom edge of the grid header.
- Selection is shown by a surface change. In the connection list it also gets a 1px `primary` border.

## Shapes

Corners are slightly rounded, and the radius grows with the size of the element:

- `xs`: foreign key links inside cells.
- `sm`: compact controls and tree items.
- `md`: form controls, connection switcher and reference cards.
- `lg`: navigation tabs and connection rows.
- `xl`: the URL paste area.
- `full`: status dots, color swatches and tags.

Grid cells and the main regions have square corners. Icons are simple 24px-grid outlines with a 1.8px rounded stroke, drawn at 13–22px in the current text color.

## Motion & Micro-interaction

No animation is defined. State changes such as selecting a row, opening the reference panel or revealing form fields happen instantly. If motion is added later, keep it short, use it only to explain where something came from, and disable it when the system asks for reduced motion.

## Voice & Content Strategy

The interface is written in Vietnamese, in short and direct phrases. Keep technical terms that developers already use in English: Database, Query, Commit, Host, Port, User, SSL mode, Tag.

- **Buttons** say what happens: "Kiểm tra kết nối", "Lưu", "Huỷ tất cả".
- **Errors** say what to do next: "Dán URL hoặc chọn loại database trước."
- **Confirmations** name the thing affected: "Đã lưu “shop-staging”".
- **Counts** are plain: "1 thay đổi chưa lưu", "8 dòng · trang 1/1".

Never show a password or password hash in clear text.

## Components

**Buttons.** One `button-primary` per screen area. Everything else is `button-secondary`, which has a transparent fill and a 1px `border` outline. `button-commit` is the only green button, because it writes to the database.

**Inputs and selects.** 1px `border` outline, with the label above in `label-md` and `text-secondary`. Placeholders show a realistic example and never replace the label.

**Navigation tab.** Icon above label. The active tab changes both surface and color.

**Schema tree.** Schemas expand to tables and functions, with a faint row count at the right. The selected table is highlighted and set in semibold.

**Connection row.** A 4px vertical bar in the connection's color, then its name, then database type and address in `code-sm`. The tag sits at the right as an outlined pill in the same color. Do not use database icons or logos here.

**Connection form.** Always visible, in this order: URL field, name, color swatches, tag select, database type select, actions. Rules:

- A valid URL enables Test, Connect and Save without opening the detailed fields.
- Choosing a database type reveals its fields. If a URL of that type was pasted, they arrive filled in.
- SQLite shows a file path only, with no host, port or user.
- Pasting a new URL while a saved connection is selected starts a new connection and never overwrites the old one.
- The tag select offers no tag, local, dev, staging and production.

**Color swatches.** 24px circles inside a 36px target. The selected swatch gets a 2px `text` ring, and each has an accessible name.

**Data grid.** Header cells show the column name with its data type underneath. Primary key names use `key` and foreign key names use `secondary`. Numbers align right. Long values are cut with an ellipsis. Rows change to `surface-hover` under the pointer.

**Foreign key link.** Underlined, tinted and marked with "↗". It turns solid `secondary` while its row is open in the reference panel.

**Pending change.** The edited cell gets `pending-surface`, peach text and a 1px inset peach outline. The status bar shows how many changes are waiting, next to "Huỷ tất cả", "Xem SQL" and "Commit". After saving it shows how many changes were saved.

**New row.** Added and duplicated rows sit at the bottom of the grid on `added-surface`, with a remove button in the row number column. A cell without a value shows what the database will do: "DEFAULT", "NULL" or "bắt buộc".

**Query screen.** Saved queries on the left, query tabs on top, then editor, toolbar, result grid and status bar. The toolbar holds the commit mode (Auto commit or Thủ công), the last message, "Lưu" and "Chạy". Commit and Rollback appear in the status bar only while a transaction is open. A tab with unsaved text shows a peach dot.

**Reference panel.** The top line shows the path from the source column to the target table. Below it come the row's fields, then the tables that reference it, with counts.

**Focus.** Every interactive element shows a 2px `focus` outline for keyboard users.

## Do's and Don'ts

- Do keep blue for foreign keys and links in the workspace.
- Do report how many changes were saved, and keep pending changes when saving fails.
- Do pair every status color with text, a shape or an outline.
- Do use JetBrains Mono for every value that comes from a database.
- Do keep body text at a contrast of at least 4.5:1.
- Don't add shadows, gradients or decorative illustrations.
- Don't open the detailed connection form when a pasted URL is enough.
- Don't use `text-faint` on `surface-selected`; use `text-muted` there.
- Don't place two buttons with the same label in one action row.
- Don't hide the grid behind a modal to show a related row.
- Don't introduce colors outside this file.
