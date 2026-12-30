import type { WorkbookReference } from "../ports/WorkbookReferenceReadPort";

/**
 * The names an analyst chose users by in this workbook. A write names a user
 * by identifier, and the user's name comes back with the server's answer;
 * until then a cell shows the name the user was chosen by (Design §8.2).
 */
export class WorkbookChosenUserNames {
  private readonly names = new Map<string, string>();

  record(references: readonly WorkbookReference[]) {
    for (const { displayText, identity, presentation } of references)
      if (identity.kind === "incident_member" && presentation !== "unresolved")
        this.names.set(identity.id, displayText);
  }

  read(userId: string): string | undefined {
    return this.names.get(userId);
  }

  clear() {
    this.names.clear();
  }
}
