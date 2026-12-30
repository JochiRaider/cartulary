# View contracts

The public facade projects authored workbook view, surface and reference contracts.
Adopted Core owners define behavior; this package does not introduce HTTP routes.

`src/references.ts` exposes the 27 ordinary existing-record field bindings from
`contracts/view-references/index.json`, through the generated protocol registry.
Target record kinds and declared candidate surfaces remain separate. Member IDs,
Party IDs and general record IDs have distinct identities. Collection operation
tokens are projected; removal still uses the returned collection item_ref.
Clearability and field editing capabilities remain on the existing view field.

Text groups load [the full fold](src/textFold.ts) on demand. The compact
table and sparse scalar expectations are generated from Go. Order folded
text by Unicode scalar, break ties deterministically and preserve display
values. Enums use vocabulary order and exact tokens. A fold upgrade also
needs SQL parity, tag key review and a new cursor comparison identifier.

Text that a Core string contract binds is normalized by
[one function](src/stringContracts.ts), published on its own entry point
`@cartulary/view-contracts/string-contracts` so that a caller loads no view
contract with it. The rules and the cases that the server and this package both
run are generated from `contracts/string-contracts`. Do not restate a bound, a
control set or a trimming rule in a caller: take the outcome and word the
message there.

Edit authored contract inputs and use `make generate`. Never hand-edit generated
registries. Choose verification with
`make task-guide OWNER=package.view_contracts`.
