import {
  ArrowUpDown,
  Badge,
  Bold,
  Bookmark,
  Braces,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  CircleAlert,
  Code,
  Columns2,
  Columns3,
  Copy,
  CornerUpLeft,
  Eraser,
  Eye,
  EyeOff,
  FileClock,
  FolderSearch,
  Group,
  Hash,
  Highlighter,
  Image as ImageGlyph,
  Italic,
  LayoutTemplate,
  LineStyle,
  Link2,
  List,
  ListOrdered,
  ListTree,
  type LucideProps,
  MoreHorizontal,
  MoveUpRight,
  Network,
  Package,
  Palette,
  PanelRight,
  PanelTop,
  Paperclip,
  Pencil,
  PenTool,
  Plus,
  Presentation,
  Redo2,
  RefreshCw,
  Rows2,
  ScanText,
  Search,
  Shapes,
  SlidersHorizontal,
  Spline,
  Square,
  SquareCode,
  SquarePen,
  SquarePlus,
  SunDim,
  SwatchBook,
  Table,
  Table2,
  TableProperties,
  Tag,
  Trash2,
  Type,
  Undo2,
  Upload,
  UserRound,
  UsersRound,
  WandSparkles,
  Workflow,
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

/** Meanings the registry does not name. */
const applicationIconGlyphs = {
  /** The signed-in account. */
  account: UserRound,
  /** Adds a box to a drawing. */
  add_box: SquarePlus,
  /** Adds a group that holds boxes of a drawing. */
  add_group: Group,
  /** Adds a slide to a deck. */
  add_slide: Plus,
  /** Lays a drawing out again, placing every part by rule. */
  arrange_automatically: WandSparkles,
  /** An arrow drawn on a picture. */
  arrow_mark: MoveUpRight,
  /** The administrative audit trail. */
  audit: FileClock,
  /** A short label on a filled shape in a text. */
  badge: Badge,
  /** Bold text. */
  bold: Bold,
  /** A list whose items have bullets. */
  bulleted_list: List,
  /** Copied text whose source record has changed since. */
  changed_source: CircleAlert,
  /** Closes a panel, drawer or dialog that is not the Inspector. */
  close: X,
  /** Lines of code on their own background. */
  code_block: SquareCode,
  /** The language a code block is colored in. */
  code_language: Braces,
  /** Folds away the content the control opened. */
  collapse: ChevronUp,
  /** The color of the selected part. */
  color: Palette,
  /** Hides a value that is shown in clear. */
  conceal: EyeOff,
  /** Joins two boxes of a drawing. */
  connect: Spline,
  /** Covers part of a picture so that it cannot be read. */
  cover: EyeOff,
  /** A diagram. */
  diagram: Workflow,
  /** Draws the selected parts dimmed. */
  dim: SunDim,
  /** A tree disclosure that is closed. */
  disclosure_closed: ChevronRight,
  /** A tree disclosure that is open. */
  disclosure_open: ChevronDown,
  /** Ends the mode the bar is in and keeps its work. */
  done: Check,
  /** Opens the contents of a block of a slide for editing. */
  edit_block: SquarePen,
  /** Opens a diagram for editing as a drawing. */
  edit_drawing: PenTool,
  /** Opens content below the control: a menu, a list of choices, a section. */
  expand: ChevronDown,
  /** Leads on to the item or its detail. */
  go: ChevronRight,
  /** A graph of vertices and edges. */
  graph: Network,
  /** A box drawn around part of a picture. */
  highlight: Highlighter,
  /** A picture. */
  image: ImageGlyph,
  /** Brings a file in. */
  import: Upload,
  /** The incident's records, to find one and bring it in. */
  incident_records: FolderSearch,
  /** Code within a line of text. */
  inline_code: Code,
  /** Italic text. */
  italic: Italic,
  /** The words on a part of a drawing or a picture. */
  label: Tag,
  /** How an arrow's line is drawn. */
  line_style: LineStyle,
  /** Links one record to another. */
  link: Link2,
  /** Opens further actions for the item. */
  more_actions: MoreHorizontal,
  /** A list whose items have numbers. */
  numbered_list: Hash,
  /** Makes the last undone change again. */
  redo: Redo2,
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
  /** The shape of a box in a drawing. */
  shape: Shapes,
  /** One slide of a deck. */
  slide: Presentation,
  /** One block of a slide. */
  slide_block: Square,
  /** One column of a slide's row. */
  slide_column: Columns2,
  /** One row of a slide. */
  slide_row: Rows2,
  /** A slide that starts from a prepared layout. */
  starter_slide: LayoutTemplate,
  /** The step of a slide at which a part appears. */
  step: ListOrdered,
  /** Shows the next step of a slide. */
  step_next: ChevronRight,
  /** Shows the step before. */
  step_previous: ChevronLeft,
  /** A line of text cut into parts, each under its own color. */
  strip: PanelTop,
  /** A sample of a color with its meaning beside it. */
  swatch: SwatchBook,
  /** A table in slide text. */
  table: Table,
  /** What a table is made of: its rows and columns. */
  table_parts: TableProperties,
  /** Text that is typed. */
  text: Type,
  /** Takes the last change back. */
  undo: Undo2,
  /** People with access. */
  users: UsersRound,
} as const;

const glyphs = { ...registeredIconGlyphs, ...applicationIconGlyphs } as const;

export type IconId = keyof typeof glyphs;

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
