import type { ComponentProps } from "react";

/**
 * `utc` is the form of every list. `utc_offset` adds the numeric offset, which
 * Design requires of History ("absolute UTC date/time with numeric offset").
 */
export type ListTimestampForm = "utc" | "utc_offset";

/**
 * A timestamp as a list shows it: UTC, to the second (Design §12.8). The
 * complete value belongs where the record is inspected. Text that is not a
 * timestamp is returned as it is.
 */
export function listTimestamp(
  value: string,
  form: ListTimestampForm = "utc",
): string {
  const instant = new Date(value);
  if (Number.isNaN(instant.getTime())) return value;
  const seconds = instant.toISOString().slice(0, 19).replace("T", " ");
  return form === "utc_offset" ? `${seconds} UTC +00:00` : `${seconds} UTC`;
}

/**
 * A timestamp where its record is inspected: the complete stored value
 * (Design §12.8), as an element with its machine-readable time.
 */
export function RecordTimestamp({
  value,
  ...rest
}: {
  readonly value: string;
} & Omit<ComponentProps<"time">, "children" | "dateTime">) {
  return (
    <time {...rest} dateTime={value}>
      {value}
    </time>
  );
}

/**
 * A list's timestamp as an element: the list form as its text, the complete
 * value as its machine-readable time and its tooltip.
 */
export function ListTimestamp({
  value,
  form,
  ...rest
}: {
  readonly value: string;
  readonly form?: ListTimestampForm;
} & Omit<ComponentProps<"time">, "children" | "dateTime" | "title">) {
  return (
    <time {...rest} dateTime={value} title={value}>
      {listTimestamp(value, form)}
    </time>
  );
}
