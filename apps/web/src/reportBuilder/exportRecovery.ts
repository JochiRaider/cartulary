import { createContext } from "react";
import type { DeckExportRequest } from "../services/reportCompositionClient";

// Admission can outlive the builder and the authenticated session. Keep only
// the request needed for replay. Never retain titles, clients or credentials.
export class ExportRecovery {
  private readonly accounts = new Map<
    string,
    Map<string, Map<string, DeckExportRequest>>
  >();
  requests(account: string, incident: string) {
    let incidents = this.accounts.get(account);
    if (!incidents) {
      incidents = new Map();
      this.accounts.set(account, incidents);
    }
    let requests = incidents.get(incident);
    if (!requests) {
      requests = new Map();
      incidents.set(incident, requests);
    }
    return requests;
  }
  reconcile(account: string, memberships: readonly { incident_id: string }[]) {
    for (const [owner, incidents] of this.accounts) {
      if (owner !== account) {
        this.accounts.delete(owner);
        continue;
      }
      for (const incident of incidents.keys())
        if (!memberships.some((m) => m.incident_id === incident))
          incidents.delete(incident);
    }
  }
  clear() {
    this.accounts.clear();
  }
}
export const ExportRecoveryContext = createContext<ExportRecovery | null>(null);
