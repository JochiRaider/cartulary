import {
  ArrowUpDown,
  Bookmark,
  ChevronDown,
  ChevronRight,
  ChevronUp,
  Columns3,
  Copy,
  CornerUpLeft,
  Eraser,
  Eye,
  EyeOff,
  FileClock,
  Link2,
  ListTree,
  type LucideProps,
  MoreHorizontal,
  Network,
  Package,
  PanelRight,
  Paperclip,
  Pencil,
  Plus,
  RefreshCw,
  ScanText,
  Search,
  SlidersHorizontal,
  Table2,
  Trash2,
  Upload,
  UserRound,
  UsersRound,
  X,
} from "lucide-react";

/**
 * The client's icons, named by meaning. This module is the only importer of
 * the icon package: a site names what its icon means and never a glyph, so a
 * meaning has one glyph everywhere it is drawn.
 */

/**
 * Meanings of the design's semantic icon registry (Design §3.11) that this
 * client draws. The key is the registry's `semantic_icon_id`.
 */
export const registeredIconGlyphs = {
  add_row: Plus,
  clear_contents: Eraser,
  close_editor: X,
  columns: Columns3,
  copy_value: Copy,
  delete: Trash2,
  edit_field: Pencil,
  evidence_attach: Paperclip,
  filter: SlidersHorizontal,
  find: Search,
  group: ListTree,
  inspect_value: ScanText,
  inspector_close: X,
  inspector_open: PanelRight,
  return: CornerUpLeft,
  saved_view: Bookmark,
  sort: ArrowUpDown,
} as const;

/**
 * The registry's required context of each registered meaning drawn here. Two
 * meanings of one context never share a glyph.
 */
export const registeredIconContexts: Record<
  keyof typeof registeredIconGlyphs,
  readonly string[]
> = {
  add_row: ["view_bar", "draft_row_gutter"],
  clear_contents: ["view_bar"],
  close_editor: ["inspector_field_editor"],
  columns: ["view_bar"],
  copy_value: ["inspector_field", "value_reader"],
  delete: ["row_action", "inspector"],
  edit_field: ["inspector_field"],
  evidence_attach: ["row", "inspector"],
  filter: ["view_bar"],
  find: ["view_bar"],
  group: ["view_bar"],
  inspect_value: ["view_bar"],
  inspector_close: ["inspector"],
  inspector_open: ["view_bar", "row_action"],
  return: ["view_bar"],
  saved_view: ["view_bar"],
  sort: ["view_bar"],
};

/** Meanings the registry does not name. */
const applicationIconGlyphs = {
  /** The signed-in account. */
  account: UserRound,
  /** The administrative audit trail. */
  audit: FileClock,
  /** Closes a panel, drawer or dialog that is not the Inspector. */
  close: X,
  /** Folds away the content the control opened. */
  collapse: ChevronUp,
  /** Hides a value that is shown in clear. */
  conceal: EyeOff,
  /** A tree disclosure that is closed. */
  disclosure_closed: ChevronRight,
  /** A tree disclosure that is open. */
  disclosure_open: ChevronDown,
  /** Opens content below the control: a menu, a list of choices, a section. */
  expand: ChevronDown,
  /** Leads on to the item or its detail. */
  go: ChevronRight,
  /** A graph of vertices and edges. */
  graph: Network,
  /** Brings a file in. */
  import: Upload,
  /** Links one record to another. */
  link: Link2,
  /** Opens further actions for the item. */
  more_actions: MoreHorizontal,
  /** Reference packs. */
  reference_packs: Package,
  /** Reads the current state again. */
  refresh: RefreshCw,
  /** Takes one item out of a set. */
  remove: X,
  /** Gives the item another name. */
  rename: Pencil,
  /** Shows a concealed value in clear. */
  reveal: Eye,
  /** Tabular rows. */
  rows: Table2,
  /** A search field outside the workbook's Find. */
  search: Search,
  /** People with access. */
  users: UsersRound,
} as const;

const glyphs = { ...registeredIconGlyphs, ...applicationIconGlyphs } as const;

export type IconId = keyof typeof glyphs;

export const iconIds = Object.keys(glyphs) as readonly IconId[];

type IconProps = Omit<LucideProps, "ref" | "aria-hidden" | "aria-label"> & {
  readonly id: IconId;
};

/**
 * One icon. It is decoration: the control or the text beside it carries the
 * accessible name, so the icon is always hidden from assistive technology.
 */
export function Icon({ id, size = 16, ...props }: IconProps) {
  const Glyph = glyphs[id];
  return <Glyph {...props} aria-hidden="true" data-icon={id} size={size} />;
}
