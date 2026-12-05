// Package parties owns the Party: the incident-scoped identity of a person,
// team, organization, distribution list or other participant that incident
// coordination names. A Party is not a deployment user, an auth subject, an
// email address or a contact-directory entry.
//
// Parties owns:
//   - the Party source row and its generated field registry, including
//     admission, normalization and the equality rule for each field;
//   - exact-match claims: an active Party's external reference and primary
//     email each belong to at most one Party in its incident. A create whose
//     claims match one Party reuses it unchanged. A create whose claims match
//     different Parties, or a patch that claims a key another Party holds,
//     fails with PartyMatchConflictError;
//   - mutation coordination for Workbook create, patch and conflict
//     resolution, and for import row creation, each recorded through one
//     routine that writes the change-set mutation, live revision and
//     record_changed intent in the caller's transaction;
//   - the Party facts it contributes to its peers.
//
// Parties leaves to its peers:
//   - Records: the record envelope, row version and soft deletion;
//   - Projections: the projected Party row, its refresh and its queries
//     (see package workbookprojection);
//   - Revisions: change sets, history, conflict tokens, rollback and
//     delete/restore mechanics;
//   - Collaboration: delivery of record_changed intents;
//   - Workbook: routes, idempotency storage and the public responses;
//   - Imports, Reporting and Incident Bundles: import sessions, export
//     coordination and portable bundle coordination.
package parties
