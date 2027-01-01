# Workbook pending replay

[Runtime owner](../README.md)

`workbookPendingQueue.ts` owns the memory-local, incident/client-scoped autosave
queue: exactly 64 units, FIFO admission, contiguous coalescing, immutable uncertain
replay, authorization gates, overflow refusal, and conflict settlement.

The runtime retains one model independently of mounted surfaces. Source drivers
own domain payloads and transport; the queue does not persist drafts or interpret
presentation order as dispatch order. `workbookPendingQueue.node.test.ts` retains its
Workbook and Collaboration verification rows and semantic test titles.

Queue lifecycle is private: open, closed, reopened with retained work, or retired.
Authentication remains an independent replay gate. Closure retains pending units;
reopening cannot replay them. Settlement or explicit discard removes those units,
and only an empty reopened queue permits fresh work through ordinary authority
checks. Retirement is permanent and cannot be reversed by late callbacks.

The model also projects unsaved work by cell (`cellWriteFacts`): each queued or
dispatched change of a committed record is `pending`, and each change a
terminal failure rejected is `rejected` with the failure's validation message
when it has one. A rejected value is never sent again.
A change the full queue refused is `refused`: its value is kept for the cell to
show, and no unit of the queue holds it. An admitted write on the cell replaces
it and `discardRefusedWrite` drops it. `cellWriteAwaitsAnalyst` is true of a
rejected and of a refused write, neither of which is on its way.
`withdrawRejectedChange` removes one rejected change from the halted unit when
its cell is corrected or discarded; the unit is then dropped if it is empty, or
sent again under a new transaction identity once no rejected change remains.
A failure that names no field rejects every change of its unit.
`client_txn_conflict` rejects no value: it keeps Retry and Discard.

Closure recovery follows the current queued head after settlement, including a
late retryable failure or transfer to the independent same-field conflict queue.
It cannot refer to removed work or skip an earlier returned unit. Specific terminal
failures retain their own recovery semantics; the lifecycle is not a second
authorization, conflict, or save-state owner.
