# workbook/mutations/

[Parent](../README.md) · [Source overview](../../README.md)

Semantic mutation command assembly, secure action identity, write coordination, and operation outcomes.

Assembly owns logical-action identity and exact owner request construction.
Presentation receives named semantic command ports rather than a transaction-ID
provider or generic mutation transport. Ordinary creates use the retained
`features/ordinary` owner; superseded one-shot create methods are removed.

## Files

| File | Responsibility |
| --- | --- |
| [createWorkbookMutationCommandPorts.ts](createWorkbookMutationCommandPorts.ts) | Incident-scoped command assembly and exact owner request construction over the private secure-ID port. |
| [entityRecordWriteBoundary.ts](entityRecordWriteBoundary.ts) | Semantic coordination boundary for writes targeting Entity records. |
| [secureTransactionId.ts](secureTransactionId.ts) | Private browser assembly adapter for secure transaction-ID creation. |
| [workbookConflictResolutionAdapter.ts](workbookConflictResolutionAdapter.ts) | Executes reviewed workbook conflict resolutions through semantic mutation commands. |
| [workbookMutationAuthority.ts](workbookMutationAuthority.ts) | Actor, incident, and session authority contract for workbook mutations, and the owner authority port: freshness checks through the incident's single observation and denial reports with their dispatch revision; `authorityDenialReport` captures that revision when work starts. |
| [workbookMutationCommandPorts.ts](workbookMutationCommandPorts.ts) | Named Timeline, generic, entity, assessment, Evidence, and coordination command-port contracts. |
| [workbookOperationOutcome.ts](workbookOperationOutcome.ts) | Shared semantic workbook operation outcomes and field-level failures. |
| [workbookWriteSettlement.ts](workbookWriteSettlement.ts) | How an admitted write ended. It reaches the write's cell and draft owner, never the grid adapter, whose commit answers at admission. |

## Tests

| File | Responsibility |
| --- | --- |
| [createWorkbookMutationCommandPorts.node.test.ts](createWorkbookMutationCommandPorts.node.test.ts) | Exact owner payload, logical identity, and local secure-random failure tests. |
