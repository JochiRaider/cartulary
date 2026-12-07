# Reference Pack Operations Guide

This guide is non-normative and operator-facing. It describes how to import a reference pack from the deployment host and how to read the two maintenance signals of the Reference Pack runtime. It defines no behavior. If it conflicts with the Reference Pack subsystem specification or the Cartulary normative core, they win.

- Status: Non-normative.
- Audience: Operators of a deployment that claims the `reference_pack` profile.
- Sources: Section 6 lists the requirements this guide restates.

## 1. What the import command does

The command verifies one pack file that is already on the deployment host and retains it. It opens no network listener and uses the same import pipeline as an upload through the application.

```text
operator reference-pack import <bundle_name> [--timeout-seconds <seconds>]
```

- Put the file in `<roots.reference_pack_storage>/incoming/` first. `bundle_name` is the file name only: 1 to 128 characters, starting with a letter or digit, then letters, digits, `.`, `_`, `+` or `-`. Paths, `.` and `..`, symlinks and non-regular files are refused.
- `--timeout-seconds` is the only flag. It may come before or after the name, as `--timeout-seconds 600` or `--timeout-seconds=600`, with a whole number from 1 to 86460. Without it the bound is `limits.reference_packs.max_verification_seconds` plus 60 seconds.
- The bound covers the whole command, including the time the Job waits in the queue.

The command admits a background Job and then only watches it. The running server's worker does the verification. If the server is stopped, the Job stays queued until the server starts again, and the command reaches its time bound.

A successful import leaves the version verified and available. It does not activate it. Activation stays an administrative action in the application.

## 2. Reading the result

The command writes one JSON object and a line feed to stdout, and nothing else. stderr stays empty, except for one usage line when the arguments are invalid.

| Member | Meaning |
| --- | --- |
| `schema_id` | Always `cartulary.reference_pack_operator_result.v1`. |
| `operation_id` | The identifier of this invocation. Each invocation gets a new one. |
| `result` | `succeeded` or `failed`. |
| `container_sha256` | SHA-256 of the file, once it was read. |
| `pack_key`, `pack_version` | The pack's identity, once it was decoded safely. |
| `job_id` | The admitted Job, once there is one. |
| `error_code` | Set only on failure. |
| `reason_code` | Set only when the error code defines reasons. |

| Exit | Meaning |
| --- | --- |
| `0` | The import succeeded. |
| `2` | The arguments are invalid. Nothing was read or changed. |
| `3` | The import failed or was refused, before or after a Job was admitted. |
| `4` | The time bound passed, or the caller cancelled the command. |

Exit `4` does not cancel the Job. When the result carries a `job_id`, that Job continues under the server's worker and may still succeed. Look at that Job in the application before you run the command again: a second invocation is a new verification request.

## 3. Error codes

| `error_code` | `reason_code` | What happened | What to do |
| --- | --- | --- | --- |
| `invalid_operator_request` | none | The arguments do not match the grammar. | Correct the command line. |
| `extension_profile_not_claimed` | none | The deployment's configuration does not claim the Reference Pack profile. The command decided this before it reached the database, a lease or storage. | Claim the profile in the deployment configuration, or do not import packs on this deployment. |
| `reference_pack_operation_rejected` | the rejection reason | Admission refused the import. `contract_incompatible` means retained Reference Data or Reporting content is incompatible with this release; nothing was changed. | Act on the reason. For `contract_incompatible`, follow the upgrade or restore procedure of the release. |
| `reference_pack_verification_failed` | the failed check | The file was refused as a pack, either while it was read or by the Job. | Obtain a correct file. The reason names the check. |
| `job_canceled` | none | The admitted Job was canceled. | Import again if the cancellation was not intended. |
| `operation_timed_out` | `timeout_elapsed` | The time bound passed. | Inspect the Job named by `job_id`, if any. Check that the server is running. |
| `operation_cancelled` | `caller_cancelled` | The caller ended the command. | Inspect the Job named by `job_id`, if any. |
| `internal_error` | one of section 4 | A step failed operationally. | Use the reason to find the step. |

## 4. Reasons of `internal_error`

Each `internal_error` carries exactly one of these reasons. The reason names the step that failed. The command never prints the underlying error text, so the reason and the checks below are the starting point.

| `reason_code` | Failing step | First things to check |
| --- | --- | --- |
| `configuration_unavailable` | Loading or validating the deployment configuration. | The configuration file and environment the command runs with. |
| `schema_not_ready` | Reaching the database, or its cryptographic-state, lineage or migration-head admission. | Database reachability and credentials; that migrations for this release have run. |
| `retained_state_unavailable` | The read-only checks of retained Reference Data and Reporting content, after the schema was found ready. | Database health. This is a failed read, not incompatible content; that case is `contract_incompatible`. |
| `process_lease_unavailable` | Acquiring the process or serving lease, or losing it before the command ended. | Whether a recovery or another exclusive operation holds the deployment. |
| `storage_unavailable` | Opening the reference-pack storage root, scratch reconciliation, object collection, reading the incoming file or publishing its bytes. | The storage root's path, permissions and free space; the file in `incoming/`. |
| `admission_failed` | Import preparation or Job admission, other than a typed rejection. | Database health and load; then run the command again. |
| `observation_failed` | Reading the admitted Job. | Database health. The Job named by `job_id` is unaffected. |
| `job_execution_failed` | The admitted Job itself ended `failed` with `internal_error`. | The Job named by `job_id` in the application, and the server's logs for that Job. The command observed it correctly. |

## 5. Maintenance signals

The serving runtime keeps Reference Pack storage in order by itself. Two loops run after the server becomes ready, and each has a gauge that shows the time since it last succeeded.

| Loop | Cadence | What it does | Gauge |
| --- | --- | --- | --- |
| Collection | Once per minute, with a 30-second budget per sweep. | Removes abandoned scratch and unreferenced stored objects, and deletes derived index rows that no version uses any more. | `cartulary.reference_pack.collection.last_success.age` |
| Integrity scan | Once per hour. | Checks the retained bytes of every version in the current or a pinned pack set, and records a lost or altered version as unavailable. | `cartulary.reference_pack.integrity_scan.last_success.age` |

How to read the gauges:

- Each gauge is in seconds and has no attributes. It is absent until the first success in the process, grows through failed runs and returns to zero at the next success. The collection sweep that runs at startup counts.
- A collection age that stays well above one minute, or a scan age well above one hour plus the length of a pass, means runs are failing. The operations `reference_pack.collection` and `reference_pack.integrity_scan` report each run's outcome.
- A failed run changes no pack's condition and does not take the server out of rotation. It is retried at the next cadence. Storage use can grow while collection fails.
- A sweep that runs out of budget while it deletes index rows is not a failure. The next sweep continues.
- A loop that stops or panics ends the server process with `published_component_lost`. That is a defect to report, not an operating condition.
- A version that loses bytes which nothing reads is reported no later than one hour plus one pass after the loss. A read of those bytes reports it at once.

## 6. Sources

- Reference Pack subsystem specification: RP-REQ-180 to RP-REQ-182 (the command, its result, exits and reasons), RP-REQ-200 and RP-REQ-285 (collection), RP-REQ-284 (the integrity scan).
- OpenTelemetry instrumentation specification: the two `last_success.age` gauges.
- Core 04: `published_component_lost` and AC-660, AC-661.
