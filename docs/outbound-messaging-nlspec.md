---
title: Outbound Messaging NLSpec
status: adopted/current
document_class: nlspec
profile: outbound_messaging
document_version: 1.0.0
contract_major: 1
schema_id: cartulary.outbound_messaging_nlspec.v1
---

# Outbound Messaging NLSpec

# 1. Status, Scope And Authority

## 1.1 Status

Version `1.0.0` is adopted/current. The maintainer adopted it on 2027-01-01
with its companion amendments in Core 00, Core 01, Core 03, Core 04 and the
Extensions NLSpec. Appendix J holds the record. Adoption establishes the
requirements. It does not establish that they are implemented.

## 1.2 Scope

The **Outbound Messaging Extension Profile** lets an authorized analyst send
one reviewed plain-text message, written from a Communications Log entry, to
one Slack or Discord channel that the deployment operator configured.

This document owns:

- the destination manifest and its validation;
- the message text contract, the TLP marking line and each service's encoding;
- the conditions under which a message may be sent;
- the message resource, its states and its delivery Job;
- the route family `/api/v1/incidents/{incident_id}/outbound-messages`;
- the request sent to each service and the reading of each response;
- the behavior of the `outbound_messages` incident control;
- every Extensions Table 24-A egress item for this profile.

This document does not own, and MUST NOT redefine:

**Table 1-A. Owner boundary**

| Concern | Owner | What this document relies on |
| --- | --- | --- |
| Profile recognition, major and claimability | Core 00 | One new profile identity. |
| Extension mechanics, descriptors, Job-kind contract shape | Extensions NLSpec | Existing contribution kinds only. |
| Communications Log row, its fields and its history | Core 01 and Core 02 | Read access to one row. |
| TLP vocabulary and the incident `tlp` field | Core 02 and Core 01 | `cartulary.tlp.v1` tokens. |
| Response envelope, error registry, paging, idempotency, Jobs, WebSocket | Core 01 | Existing common contracts. |
| Record-context entry registry | Core 01 | One new row and one new control key. |
| Sessions, roles, secrets, TLS policy, audit, deployment configuration | Core 04 | Existing common contracts. |
| Appearance of the control | `docs/design.md` | Existing components. |

# 2. Normative Language

MUST, MUST NOT, SHOULD, SHOULD NOT and MAY have their RFC 2119 and RFC 8174
meaning when written in capitals. Every table row is normative unless the table
says otherwise. Appendices A and B are informative.

# 3. Purpose And Non-Goals

An incident team often has to tell people outside Cartulary what is happening.
Today an analyst copies text into another application by hand, and Cartulary
keeps no record of what left. This profile makes that step reviewed, limited by
TLP, and recorded.

**OM-REQ-001**
A message MUST leave the deployment only after an authorized user has seen its
exact text and its destination and has then taken a separate send action.
No schedule, rule, import, record change or other event may create, queue or
send a message.

Profiles: outbound_messaging
Verified by: OM-AC-01, OM-AC-02

**Table 3-A. Non-goals**

| Excluded | Current handling |
| --- | --- |
| Automatic alerts or notifications | No such trigger exists. A later version needs its own decision. |
| Receiving replies, reactions or commands | No inbound route, socket or poll exists. |
| Attachments, evidence, images, decks, links into Cartulary | The request carries text only. |
| Editing or deleting a sent message | Not offered. The control says so before sending. |
| Choosing a channel, user name or icon at send time | The webhook decides these. |
| Direct messages to a person | Not offered. |
| Signal | Not supported. Appendix A gives the reason. |
| Creating or changing a Communications Log row | The profile writes no Core record. |
| Configuring destinations in the browser | Startup configuration only. |
| HTTP or SOCKS proxies | Not supported. Proxy environment variables are ignored. |

# 4. Concepts And Identifiers

**Table 4-A. Concepts**

| Term | Meaning |
| --- | --- |
| Destination | One channel that the operator configured, identified by `destination_key`. |
| Source record | The Communications Log row (`cartulary.view.comm_log.v1`) the message was written from. |
| Message text | What the analyst typed, after normalization. |
| Sent text | The TLP marking line, one line feed, and the message text. This is what the analyst reviews. |
| Wire text | The sent text encoded for one service so that it displays as the sent text. |
| Message | The durable record of one send action and its outcome. |
| Attempt | One HTTP request to the destination, or one failed try to open a connection for it. |

**Table 4-B. Identifiers**

| Identifier | Value |
| --- | --- |
| Profile | `outbound_messaging`, contract major `1` |
| Claim key | `outbound_messaging.claimed` |
| Configuration key | `outbound_messaging.destination_manifest_path` |
| Route family | `/api/v1/incidents/{incident_id}/outbound-messages` |
| Extension resource kind | `outbound_messaging.outbound_message` |
| Job kind | `outbound_messaging.deliver_v1` |
| Operation kind | `outbound_messaging.deliver` |
| Progress unit | `outbound_messaging.deliver.message.v1` |
| Worker kind | `outbound_messaging.deliver_worker_v1` |
| Job resource-reference kind | `outbound_message` |
| Record-context entry | `send_communication` |
| Incident control key | `outbound_messages` |
| Workspaces, capabilities | none |

**OM-REQ-002**
`outbound_message_id` MUST be a server-generated random UUID. `destination_key`
MUST match `[a-z][a-z0-9_-]{0,63}`. Neither may be derived from incident
content.

Profiles: outbound_messaging
Verified by: OM-AC-03, OM-AC-15

# 5. Destinations And Configuration

**OM-REQ-010**
`outbound_messaging.claimed` is a boolean whose omission means `false`.
`outbound_messaging.destination_manifest_path` MUST be present when the profile
is claimed and MUST be absent when it is not. Its path rules, its single bounded
open, its 1,048,576-byte limit, its UTF-8 JSON rules, and its rejection of
duplicate and unknown members are those of Core 04 REQ-04-115 and REQ-04-116.
Any violation MUST stop startup before readiness with
`invalid_deployment_config`, naming the key and the offending member but no
secret value. Its `reason_code` is that of Table 5-C.

Profiles: outbound_messaging
Verified by: OM-AC-03

**OM-REQ-011**
The manifest MUST be one JSON object with exactly `schema_id`, equal to
`cartulary.outbound_messaging_destinations.v1`, and `destinations`, an array of
1 to 32 objects with unique `destination_key` values. Each object MUST contain
exactly the members of Table 5-A.

**Table 5-A. Destination members**

| Member | Type | Required | Default | Rule |
| --- | --- | --- | --- | --- |
| `destination_key` | String | Yes | None | OM-REQ-002. |
| `destination_type` | String | Yes | None | Exactly `slack` or `discord`. |
| `display_name` | String | Yes | None | `display_name_line_v1`; unique in the manifest. |
| `audience` | String | Yes | None | `single_line_title_v1`, at most 200 characters. States who can read the channel. |
| `maximum_tlp` | String | Yes | None | `TLP:CLEAR`, `TLP:GREEN`, `TLP:AMBER` or `TLP:AMBER+STRICT`. |
| `webhook_url_ref` | Object | Yes | None | Core 04 `secret_ref_v1`. |
| `enabled` | Boolean | No | `true` | `false` keeps the destination in the file but out of use. |

Explicit `null` is invalid for every member. `TLP:RED` MUST be rejected as a
maximum.

Profiles: outbound_messaging
Verified by: OM-AC-03, OM-AC-06

**OM-REQ-012**
At startup the server MUST resolve each `webhook_url_ref`, including those of
disabled destinations, and MUST reject a value that does not match Table 5-B.
The value is an absolute `https` URL with no user information, port, query or
fragment. Two destinations MUST NOT resolve to the same URL.

**Table 5-B. Accepted webhook URLs**

| `destination_type` | Host | Path |
| --- | --- | --- |
| `slack` | exactly `hooks.slack.com` | `/` followed by 1 to 200 characters from `A-Z a-z 0-9 / _ -` |
| `discord` | exactly `discord.com` | `/api/webhooks/<id>/<token>`, with `<id>` of 1 to 20 decimal digits and `<token>` of 1 to 200 characters from `A-Z a-z 0-9 _ -` |

**Table 5-C. Startup failures**

| Violation | `reason_code` |
| --- | --- |
| The profile is claimed and the path key is absent | `outbound_manifest_path_missing` |
| The path key is present and the profile is not claimed | `extension_config_without_claim` |
| The path value is not a string, is not absolute, or has a forbidden segment | `type_mismatch`, `path_not_absolute` or `path_forbidden_segment` |
| The file cannot be opened or read | `outbound_manifest_not_readable` |
| The path names something other than a regular file, or passes through a symbolic link | `outbound_manifest_not_regular_file` |
| The bytes are not UTF-8 | `outbound_manifest_encoding_invalid` |
| The text is not one JSON object without duplicate members | `outbound_manifest_parse_error` |
| The file is too large, or a member breaks OM-REQ-011 or Table 5-A in a way that no other row names | `outbound_manifest_schema_invalid` |
| `webhook_url_ref` is not a valid `secret_ref_v1` | `outbound_manifest_secret_ref_invalid` |
| A referenced secret is absent or empty | `outbound_manifest_secret_missing` |
| A resolved value breaks Table 5-B or repeats the URL of another destination | `outbound_manifest_webhook_url_invalid` |

Profiles: outbound_messaging
Verified by: OM-AC-03

**OM-REQ-013**
Every enabled destination MUST be offered to every incident of the deployment,
subject to section 7. Changing a destination, including its webhook URL, MUST
require a restart. No
route, user role or deployment administrator may read, create or change a
destination at run time, except for the safe fields that Table 9-B returns.

Profiles: outbound_messaging
Verified by: OM-AC-03, OM-AC-14

**OM-REQ-014**
Startup MUST NOT contact a destination. A wrong or revoked webhook is
discovered by the first message sent to it. A claimed profile whose
destinations cannot be reached MUST NOT prevent readiness.

Profiles: outbound_messaging
Verified by: OM-AC-03, OM-AC-10

# 6. Message Text And Encoding

**OM-REQ-020**
Message text MUST be normalized and validated by `multiline_body_v1`, and then
MUST hold 1 to 4,000 Unicode code points. It MUST NOT contain a code point from
U+202A to U+202E or from U+2066 to U+2069, because those change the order in
which the reviewed text is displayed. The server MUST reject unacceptable text
and MUST NOT shorten, split or repair it beyond the named contract.

Profiles: outbound_messaging
Verified by: OM-AC-04

**OM-REQ-021**
Sent text MUST be the incident's current TLP token, one U+000A, and the
normalized message text. Nothing else may be added. In particular the server
MUST NOT add an incident key, title, record identifier, user name, link or
product name.

Profiles: outbound_messaging
Verified by: OM-AC-04, OM-AC-05

**OM-REQ-022**
Wire text MUST be produced from sent text by exactly one row of Table 6-A. Wire
length is the number of UTF-16 code units in the wire text. Text whose wire
length exceeds the limit MUST be rejected before review.

**Table 6-A. Encoding**

| `destination_type` | Encoding | Wire length limit |
| --- | --- | ---: |
| `slack` | Replace `&` with `&amp;`, then `<` with `&lt;`, then `>` with `&gt;`. | 4,000 |
| `discord` | Put one `\` before each of the 32 ASCII punctuation characters (U+0021–U+002F, U+003A–U+0040, U+005B–U+0060, U+007B–U+007E). | 2,000 |

**Table 6-B. Encoding examples**

| Sent text | Slack wire text | Length | Discord wire text | Length |
| --- | --- | ---: | --- | ---: |
| `TLP:GREEN⏎Call at 15:00 UTC` | `TLP:GREEN⏎Call at 15:00 UTC` | 27 | `TLP\:GREEN⏎Call at 15\:00 UTC` | 29 |
| `TLP:AMBER⏎<@everyone> a & b > c` | `TLP:AMBER⏎&lt;@everyone&gt; a &amp; b &gt; c` | 44 | `TLP\:AMBER⏎\<\@everyone\> a \& b \> c` | 37 |

In Table 6-B `⏎` stands for U+000A.

Profiles: outbound_messaging
Verified by: OM-AC-04, OM-AC-05

**OM-REQ-023**
A review is identified by `preview_sha256`: the lowercase hexadecimal SHA-256 of
the RFC 8785 canonical JSON of one object with exactly these nine members:
`schema_id` (`cartulary.outbound_message_preview_binding.v1`),
`source_record_id`, `source_row_version`, `destination_key`,
`destination_type`, `destination_display_name`, `destination_audience`, `tlp`
and `sent_text`.

For source record `0b7c1f9e-6a55-4c0e-9d53-0d2f8f1f5a10` at row version `3`,
destination `ir-team` of type `slack` named `IR team` with audience
`Incident response staff`, TLP `TLP:GREEN`, and the first text of Table 6-B,
`preview_sha256` is
`de1d5eda4bd8d58fb535c2422fdb3057c8c6a0784250169513e174d2b4fbcd89`.

Profiles: outbound_messaging
Verified by: OM-AC-02, OM-AC-04

# 7. When A Message May Be Sent

**OM-REQ-030**
The server MUST evaluate Table 7-A in order for a preview and for a new send,
and MUST report the first condition that fails. A replayed send is answered
under OM-REQ-052 before this table. Rows 10 and 11 apply to a send only.

**Table 7-A. Send conditions**

| Order | Condition | Failure |
| ---: | --- | --- |
| 1 | The body is valid under Table 9-C or Table 9-D. | `400` `invalid_outbound_message_request` |
| 2 | The incident is `active`. | `409` `incident_closed` |
| 3 | The source record is a current, undeleted Communications Log row of this incident. | `409` `outbound_message_rejected` / `source_record_unavailable` |
| 4 | The source record's `privilege_tag` is null. | `409` `outbound_message_rejected` / `source_record_privileged` |
| 5 | The supplied `source_row_version` is the source record's current version. | `409` `outbound_message_rejected` / `preview_stale` |
| 6 | The destination exists and is enabled. | `409` `outbound_message_rejected` / `destination_unavailable` |
| 7 | The incident's `tlp` is not null. | `409` `outbound_message_rejected` / `incident_tlp_unset` |
| 8 | The incident's `tlp` is not above the destination's `maximum_tlp`. | `409` `outbound_message_rejected` / `tlp_above_destination_limit` |
| 9 | The wire length is within Table 6-A. | `400` `invalid_outbound_message_request` / `text_too_long_for_destination` |
| 10 | The supplied `preview_sha256` equals the value computed from current state. | `409` `outbound_message_rejected` / `preview_stale` |
| 11 | Fewer than 3 messages of this user and fewer than 10 messages of the deployment are `queued` or `sending`. | `409` `outbound_message_rejected` / `pending_limit_reached` |

The TLP order from lowest to highest is `TLP:CLEAR`, `TLP:GREEN`, `TLP:AMBER`,
`TLP:AMBER+STRICT`, `TLP:RED`. An incident marked `TLP:RED` can therefore never
send. Row 3 MUST NOT say whether the record is absent, deleted, of another kind
or in another incident.

Profiles: outbound_messaging
Verified by: OM-AC-02, OM-AC-06, OM-AC-07, OM-AC-08

**OM-REQ-031**
Immediately before each attempt, and in the transaction that records the
attempt's start, the worker MUST check Table 7-B in order. The first failing row
ends the message as `failed` with that reason, and no connection is opened.

**Table 7-B. Checks before an attempt**

| Order | Condition | Reason |
| ---: | --- | --- |
| 1 | Less than 300 seconds have passed since the send was accepted. | `expired` |
| 2 | The submitting user is active and still an editor, reviewer or admin of the incident. | `submitter_not_authorized` |
| 3 | The incident is `active`. | `incident_closed` |
| 4 | Row 3 of Table 7-A holds. | `source_record_unavailable` |
| 5 | Row 4 of Table 7-A holds. | `source_record_privileged` |
| 6 | The incident's `tlp` equals the TLP recorded with the message. | `incident_tlp_changed` |

An edit to the source record after acceptance does not stop the message. The
reviewed text belongs to the message, not to the record.

Profiles: outbound_messaging
Verified by: OM-AC-08, OM-AC-12

# 8. Delivery Lifecycle

**OM-REQ-040**
`delivery_state` MUST be one of `queued`, `sending`, `sent`, `failed`,
`canceled` or `unknown`. Only the transitions of Table 8-A exist. `sent`,
`failed`, `canceled` and `unknown` are final.

**Table 8-A. Transitions**

| From | To | When |
| --- | --- | --- |
| none | `queued` | A new send is accepted. |
| `queued` | `sending` | The worker records the start of an attempt. |
| `queued` | `canceled` | An accepted cancel completes (OM-REQ-043). |
| `queued` | `failed` | A Table 7-B check fails, or OM-REQ-044 applies. |
| `sending` | `sent` | The service confirmed acceptance under Table 10-B. |
| `sending` | `queued` | The attempt ended as a retryable failure and OM-REQ-042 allows another. |
| `sending` | `failed` | The attempt ended as a failure and no further attempt is allowed. |
| `sending` | `unknown` | Nothing proves whether the service accepted the message. |
| `queued` or `sending` | `unknown` | The message was restored from a backup (OM-REQ-045). |

Profiles: outbound_messaging
Verified by: OM-AC-09, OM-AC-10, OM-AC-11, OM-AC-12

**OM-REQ-041**
The change to `sending` MUST be committed before the worker opens a connection.
A worker that finds a message already `sending`, for example after its Job was
reclaimed, MUST change it to `unknown` with reason `interrupted` and MUST NOT
open a connection. A message in a final state MUST NOT be sent again.

Profiles: outbound_messaging
Verified by: OM-AC-11

**OM-REQ-042**
A message has at most 3 attempts. Only `destination_unreachable` and
`destination_rate_limited` are retryable. The wait before the second and third
attempt is the common Jobs retry delay of 5 and 30 seconds. When a
rate-limit response asks for a longer wait than the next delay, or asks in a
form the server cannot read, the message MUST end as `failed` with
`destination_rate_limited` and MUST NOT be retried.

Profiles: outbound_messaging
Verified by: OM-AC-10

**OM-REQ-043**
The Job MUST be cancelable while the message is `queued` and no cancel has been
accepted, and at no other time. Once a cancel is accepted no attempt may start,
and the message MUST end as `canceled` under OM-REQ-046 unless OM-REQ-044 or
OM-REQ-045 finishes it first. A cancel that arrives while the message is
`sending` or final MUST receive the common `job_cancel_rejected` answer and MUST
NOT suggest that the message was stopped. Cancel authorization is the common
incident-scoped Job rule.

Profiles: outbound_messaging
Verified by: OM-AC-12

**OM-REQ-044**
Before readiness and before any worker starts, startup MUST change every
`queued` message to `failed` with reason `server_restarted` and every `sending`
message to `unknown` with reason `interrupted`. A message therefore never waits
across a restart, and a changed manifest never redirects an accepted message.
When the profile is unclaimed at that startup, the common inactive-profile rule
ends the Job without a request, and this rule applies to the message at the next
startup that claims the profile.

Profiles: outbound_messaging
Verified by: OM-AC-11

**OM-REQ-045**
Operational restore MUST change every restored `queued` or `sending` message to
`unknown` with reason `restored_from_backup`, in the restore transaction and
before OM-REQ-044 can apply. The original deployment may have sent the message
after the backup was taken, so `failed` would be a false statement.

Profiles: outbound_messaging
Verified by: OM-AC-13

**OM-REQ-046**
The Job MUST mirror the message under Table 8-B. The message and not the Job is
the durable record. Unless OM-REQ-044 or OM-REQ-045 finished the message, the
Job's terminal state, its proof, the message's final state and the audit
occurrence MUST commit in one transaction.

**Table 8-B. Job result**

| Message state | Job status | Code |
| --- | --- | --- |
| `sent` | `succeeded` | Success code `outbound_message_sent`, with one `outbound_message` reference |
| `failed` | `failed` | `outbound_message_failed`, with the message's reason |
| `unknown` | `failed` | `outbound_message_outcome_unknown`, with the message's reason |
| `canceled` | `canceled` | Common `job_canceled` |

A Job whose message is already final, for example after OM-REQ-044 or
OM-REQ-045, MUST take the status of this table without an attempt. Those two
rules are the only ones that finish a message before its Job.

The Job-kind contract is Table 8-D. The worker kind
`outbound_messaging.deliver_worker_v1` runs only this Job kind, with
`max_active_attempts_per_process` equal to `1`.

**Table 8-D. Job-kind contract**

| Member | Value |
| --- | --- |
| `job_kind` | `outbound_messaging.deliver_v1` |
| `progress_unit_id` | `outbound_messaging.deliver.message.v1` |
| `operation_kind` | `outbound_messaging.deliver` |
| `proof_policy` | `required_on_terminal_success` |
| `idempotency_policy` | `required` |
| `idempotency_identity_schema_id` | `cartulary.route_scoped_idempotency_identity.v1` |
| `terminal_result_schema_id` | `cartulary.common_job_terminal_success.v2` |
| `terminal_success_codes` | `outbound_message_sent` |
| `resource_ref_contracts` | One `outbound_message`, minimum 1, maximum 1 |
| `cancellation_policy` | `precommit_observable` |
| `max_proof_bytes` | `1048576` |

Profiles: outbound_messaging
Verified by: OM-AC-09, OM-AC-11

**Table 8-C. Reason codes**

| State | `reason_code` | Meaning |
| --- | --- | --- |
| `failed` | `expired`, `submitter_not_authorized`, `incident_closed`, `source_record_unavailable`, `source_record_privileged`, `incident_tlp_changed` | A Table 7-B check failed. Nothing was sent. |
| `failed` | `server_restarted` | The server restarted first. Nothing was sent. |
| `failed` | `destination_unreachable` | No connection could be opened. Nothing was sent. |
| `failed` | `destination_tls_failed` | The service's certificate or TLS parameters were not acceptable. Nothing was sent. |
| `failed` | `destination_rate_limited` | The service refused the message because of its rate limit. |
| `failed` | `destination_refused` | The service refused the message, for example because the webhook was revoked. |
| `unknown` | `no_confirmation` | The request was sent or partly sent, and no usable answer arrived. |
| `unknown` | `interrupted` | The server stopped or lost the attempt while sending. |
| `unknown` | `restored_from_backup` | The message was unfinished in a restored backup. |
| `queued`, `sending`, `sent`, `canceled` | null | No reason applies. |

# 9. Routes

**OM-REQ-050**
The profile MUST expose exactly the routes of Table 9-A. Core 01 REQ-01-707
governs admission, and the reserved-but-unclaimed rule applies first. After
incident visibility the server MUST check the role and answer
`403` `authorization_denied` when it is too low. Deployment administration
alone grants nothing.

**Table 9-A. Routes**

The paths are relative to `/api/v1/incidents/{incident_id}/outbound-messages`.

| Method and path | Purpose | Minimum role | State-changing | Success |
| --- | --- | --- | --- | --- |
| `GET /compose-context` | What the control needs to start a message | `editor` | No | `200`, Table 9-B |
| `POST /preview` | The exact text and its `preview_sha256` | `editor` | No | `200`, Table 9-C |
| `POST` on the family root | Accept one reviewed message | `editor` | Yes | `202`, Table 9-D |
| `GET` on the family root | List messages | `viewer` | No | `200`, `data.messages[]` and `meta.paging` |
| `GET /{outbound_message_id}` | Read one message | `viewer` | No | `200`, `data.message` |

No route changes or deletes a message. Cancellation uses the common Job route.

Profiles: outbound_messaging
Verified by: OM-AC-01, OM-AC-07, OM-AC-14, OM-AC-15

**OM-REQ-051**
`GET /compose-context` takes exactly one query member, the required UUID
`source_record_id`, and returns Table 9-B. It MUST NOT contact a destination.

**Table 9-B. `data.compose_context`**

| Member | Type | Nullable | Rule |
| --- | --- | --- | --- |
| `source_record_id` | String | No | The requested value. |
| `source_row_version` | Integer | Yes | Null when row 3 of Table 7-A fails. |
| `suggested_text` | String | Yes | The row's current `summary`. Null when row 3 or 4 of Table 7-A fails. |
| `incident_tlp` | String | Yes | The incident's current value. |
| `send_block` | String | Yes | The first of `incident_closed`, `source_record_unavailable`, `source_record_privileged` and `incident_tlp_unset` that applies, otherwise null. |
| `destinations[]` | Array | No | Enabled destinations by ascending `destination_key`. Each holds exactly `destination_key`, `destination_type`, `display_name`, `audience`, `maximum_tlp`, `wire_length_limit` and the boolean `tlp_allowed`. |

`tlp_allowed` is `false` when `incident_tlp` is null or above `maximum_tlp`.

Profiles: outbound_messaging
Verified by: OM-AC-06, OM-AC-07, OM-AC-14

**OM-REQ-052**
`POST /preview` accepts the first four members of Table 9-C. It MUST store
nothing and contact nothing outside the deployment. A send accepts those four
members and the two of Table 9-D. Every member is required and not nullable,
and unknown or duplicate members are rejected.

**Table 9-C. Preview request and response**

| Member | Direction | Type | Rule |
| --- | --- | --- | --- |
| `source_record_id` | Request | String | UUID. |
| `source_row_version` | Request | Integer | The version the user started from. |
| `destination_key` | Request | String | OM-REQ-002. |
| `message_text` | Request | String | OM-REQ-020. |
| `sent_text` | Response | String | OM-REQ-021. |
| `tlp` | Response | String | The TLP in `sent_text`. |
| `destination` | Response | Object | `destination_key`, `destination_type`, `display_name`, `audience`. |
| `wire_length` | Response | Integer | OM-REQ-022. |
| `wire_length_limit` | Response | Integer | Table 6-A. |
| `preview_sha256` | Response | String | OM-REQ-023. |

The response members are inside `data.preview`.

**Table 9-D. Additional send members**

| Member | Type | Rule |
| --- | --- | --- |
| `preview_sha256` | String | 64 lowercase hexadecimal characters, from the reviewed preview. |
| `client_txn_id` | String | Common transaction-identifier grammar. |

A send is idempotent in the scope `(actor_user_id, incident_id,
client_txn_id)`. An exact replay MUST return the original message's current
state and the same Job reference, MUST NOT evaluate Table 7-A, and MUST NOT
create a message, Job or audit occurrence. The same identifier with a different
normalized body MUST fail with `409` `client_txn_conflict`.

A new send MUST create the message, its Job, its idempotency record and its
audit occurrence in one transaction. Its `data` holds exactly `message`
(Table 9-E) and `job` (`cartulary.common_job_reference.v1`).

Profiles: outbound_messaging
Verified by: OM-AC-02, OM-AC-04, OM-AC-09

**OM-REQ-053**
Each message returned by any route MUST hold exactly the members of Table 9-E.

**Table 9-E. Message**

| Member | Type | Nullable | Rule |
| --- | --- | --- | --- |
| `outbound_message_id` | String | No | OM-REQ-002. |
| `incident_id` | String | No | The route's incident. |
| `source_record_id` | String | No | The source record at acceptance. It stays when the record is later deleted. |
| `destination` | Object | No | `destination_key`, `destination_type`, `display_name`, `audience`, as they were at acceptance. |
| `tlp` | String | No | The TLP in `sent_text`. |
| `sent_text` | String | No | The exact reviewed text. |
| `delivery_state` | String | No | OM-REQ-040. |
| `reason_code` | String | Yes | Table 8-C. |
| `attempt_count` | Integer | No | `0` to `3`. |
| `submitted_by_user_id` | String | No | The user who sent it. |
| `submitted_by_display_name` | String | No | That user's current display name. |
| `created_at` | String | No | Acceptance time, UTC. |
| `finished_at` | String | Yes | Time of the final state, UTC. |
| `active_job_id` | String | Yes | Non-null exactly while the state is `queued` or `sending`. |

All members except `delivery_state`, `reason_code`, `attempt_count`,
`submitted_by_display_name`, `finished_at` and `active_job_id` are immutable.

Profiles: outbound_messaging
Verified by: OM-AC-09, OM-AC-14, OM-AC-15

**OM-REQ-054**
The list MUST be ordered by `created_at` descending, then `outbound_message_id`
descending. It accepts the optional UUID filter `source_record_id` and the
common `limit` and `cursor_token` members, with their common defaults, bounds
and errors. A filter that matches nothing returns an empty list.

Profiles: outbound_messaging
Verified by: OM-AC-15

**OM-REQ-055**
After every committed change of `delivery_state` the server MUST announce the
message with the Core 01 `extension_resource_changed` event, using
`change_kind='invalidate'` and reason `created` for a new message or
`state_changed` otherwise. The event carries no text, destination or reason.

Profiles: outbound_messaging
Verified by: OM-AC-15

# 10. Request To The Service

**OM-REQ-060**
Each attempt MUST be one HTTPS `POST` under Table 10-A. The server MUST use the
TLS policy of Core 04 REQ-04-163 with full certificate and host-name
verification against the system trust bundle. It MUST NOT follow a redirect,
use a proxy, send a cookie, or fall back to plain HTTP. No setting may relax
these rules.

**Table 10-A. Request**

| Part | `slack` | `discord` |
| --- | --- | --- |
| URL | The configured URL | `https://discord.com/api/v10/webhooks/<id>/<token>?wait=true` |
| `Content-Type` | `application/json; charset=utf-8` | `application/json; charset=utf-8` |
| `User-Agent` | One constant of the release that names no deployment | One constant of the release in Discord's documented `DiscordBot (<url>, <version>)` form that names no deployment |
| JSON body | Exactly `text` (wire text), `mrkdwn: false`, `unfurl_links: false`, `unfurl_media: false` | Exactly `content` (wire text), `allowed_mentions: {"parse": []}`, `flags: 4` |
| Body limit | 32,768 bytes | 32,768 bytes |

Profiles: outbound_messaging
Verified by: OM-AC-05, OM-AC-10

**OM-REQ-061**
An attempt has 5 seconds to open a TCP connection, 5 seconds to complete TLS,
and 20 seconds in total. The server MUST read at most 65,536 bytes of the
response. Attempts to one destination MUST start at least 1 second apart, and
one process MUST run at most one attempt at a time.

Profiles: outbound_messaging
Verified by: OM-AC-10

**OM-REQ-062**
The server MUST classify an attempt by the first matching row of Table 10-B.

**Table 10-B. Reading the outcome**

| Order | Outcome | Result |
| ---: | --- | --- |
| 1 | Name resolution or connecting fails or times out | Retryable `destination_unreachable` |
| 2 | TLS fails or times out | `failed`, `destination_tls_failed` |
| 3 | Anything fails after the first request byte was written and before a complete status line and header section arrived | `unknown`, `no_confirmation` |
| 4 | Status `429` | Retryable `destination_rate_limited`, subject to OM-REQ-042 |
| 5 | `slack`: status `200` and the complete body is exactly `ok` | `sent` |
| 6 | `discord`: status `200` and the complete body is a JSON object with a string member `id` | `sent` |
| 7 | Status `400` to `499` except `408` | `failed`, `destination_refused` |
| 8 | Anything else, including `408`, every `3xx` and `5xx`, and a `200` whose body is missing, too long or different | `unknown`, `no_confirmation` |

A `Retry-After` header is read as a whole number of seconds. When it is absent
from a `429`, the common delay applies.

Profiles: outbound_messaging
Verified by: OM-AC-10, OM-AC-11

**OM-REQ-063**
`sent` means that the service accepted the message. It MUST NOT be presented as
proof that a person received or read it.

Profiles: outbound_messaging
Verified by: OM-AC-16

# 11. User Interface

**OM-REQ-070**
From a saved Communications Log row, the record-context entry
`Send to an outside channel` opens the `outbound_messages` incident control for
that row. Opening it MUST issue only the two reads that the caller's role
allows: the message list for the row and, for an editor or above, the compose
context. A viewer sees the history and no compose area. The control MUST also
offer the message list of the whole incident.

Profiles: outbound_messaging
Verified by: OM-AC-16

**OM-REQ-071**
Composing has two steps.

1. **Write.** The user picks a destination and edits the message text, which
   starts as `suggested_text`. No destination is preselected, even when there is
   only one. A destination with `tlp_allowed=false` is shown, cannot be picked,
   and names the reason. The step shows the wire length against the limit after
   a preview has returned it.
2. **Review.** The control shows the destination's name, service and audience,
   the TLP, and `sent_text` exactly, as inert text with its line breaks. It
   states that the service can read the message and that Cartulary cannot edit
   or recall it. Its action is labelled `Send to <display name>`. Initial focus
   MUST NOT be on that action.

Going back to Write, or any change to the destination or text, MUST discard the
review. `preview_stale` MUST return the user to Write with their text kept and
say that the entry, the incident or the destination changed. The control MUST
NOT send again by itself after any error, except to repeat one unanswered
request with the same `client_txn_id`.

Profiles: outbound_messaging
Verified by: OM-AC-02, OM-AC-16

**OM-REQ-072**
The control MUST show states in the words of Table 11-A, followed by the reason
in plain words when there is one.

**Table 11-A. State wording**

| `delivery_state` | Text | Actions |
| --- | --- | --- |
| `queued` | `Waiting to send` | `Cancel`, when the common Job rule allows it |
| `sending` | `Sending` | None |
| `sent` | `Accepted by Slack` or `Accepted by Discord` | None |
| `failed` | `Not sent` | `Write again`, which opens Write with the same message text |
| `canceled` | `Canceled, not sent` | `Write again` |
| `unknown` | `May have been sent. Check the channel before sending again.` | `Write again` |

`Write again` MUST pass through a new review. When the row already has a
`sent` or `unknown` message to the chosen destination, Review MUST say so and
give its time.

Profiles: outbound_messaging
Verified by: OM-AC-16

**OM-REQ-073**
Unsent text is a local draft. It MUST NOT be written to a URL, browser storage,
a saved view, telemetry or the WebSocket, and it is discarded when the control
closes after the user confirms. Loss of incident access MUST hide all message
content at once. Every step MUST be usable by keyboard, and a state change MUST
be announced to assistive technology once.

Profiles: outbound_messaging
Verified by: OM-AC-16

# 12. Security, Egress And Audit

**OM-REQ-080**
The profile's `egress_mode` is `owner_declared`. Table 12-A is its complete
Extensions Table 24-A declaration.

**Table 12-A. Egress declaration**

| Egress concern | Contract |
| --- | --- |
| Destination | OM-REQ-010 to OM-REQ-012 and Table 5-B. |
| Protocol | HTTPS `POST` only, Table 10-A. |
| TLS | OM-REQ-060. No bypass exists. |
| Allowed data | The sent text, in its wire encoding, and the constant members of Table 10-A. |
| Prohibited data | Everything else, including record, incident and user identifiers, names and titles not typed by the user, evidence bytes and filenames, other field values, links into Cartulary, and deployment identity. |
| Initiator | An incident editor, reviewer or admin, by the send action of OM-REQ-071. |
| Disclosure | The Review step of OM-REQ-071. |
| Audit | Table 12-B. |
| Timeout | OM-REQ-061. The result is row 1, 2 or 3 of Table 10-B. |
| Retry | OM-REQ-042. |
| Rate limit | Row 11 of Table 7-A for the user and the deployment, and OM-REQ-061 for each destination. |
| Size limits | 32,768 request-body bytes and 65,536 response bytes. |
| Cancellation | OM-REQ-043. Nothing is recalled after sending starts. |
| Disconnected behavior | `destination_unreachable` after at most 3 attempts, and never later than 300 seconds after acceptance plus one attempt. Nothing waits for the network to return. |
| Redaction | No automatic redaction. The marking line of OM-REQ-021 is added, and the user reviews the exact text. |
| Secret handling | `webhook_url_ref` only, under OM-REQ-081. |
| Partial result | A message is one request. Table 10-B never reports a partial success. |
| Startup probe | None, under OM-REQ-014. |

Profiles: outbound_messaging
Verified by: OM-AC-05, OM-AC-10, OM-AC-14

**OM-REQ-081**
A webhook URL is a secret, including its path. It MUST NOT appear in a
response, log, error, metric, trace, audit occurrence, Job payload, database
row, bundle or diagnostic. The server MUST NOT store or log a response body
from a service. Errors name the `destination_key`.

Profiles: outbound_messaging
Verified by: OM-AC-14

**OM-REQ-082**
The profile MUST append exactly the occurrences of Table 12-B, each in the same
transaction as its state change. Each holds only `incident_id`,
`outbound_message_id`, `source_record_id`, `destination_key`,
`destination_type`, `tlp`, `submitted_by_user_id`, `attempt_count`,
`reason_code`, the actor and the time. It holds no text, digest or display
name.

**Table 12-B. Audit occurrences**

| Event | When | Actor |
| --- | --- | --- |
| `outbound_message_requested` | A new send is accepted | The user |
| `outbound_message_sent` | `sent` | The system process |
| `outbound_message_failed` | `failed` | The system process |
| `outbound_message_canceled` | `canceled` | The user who canceled |
| `outbound_message_outcome_unknown` | `unknown` | The system process |

A preview, a rejected send, a replay, a retryable attempt and a read append
nothing.

Profiles: outbound_messaging
Verified by: OM-AC-09, OM-AC-14

**OM-REQ-083**
Telemetry MUST be limited to the common HTTP and Job signals with their
existing attributes. Destination keys, names and reasons MUST NOT become
telemetry attributes.

Profiles: outbound_messaging
Verified by: OM-AC-14

# 13. Stored State

**OM-REQ-090**
Messages are `core_managed` PostgreSQL state of the deployment. They are not
Core records: they have no row version, change set, rollback, merge or saved
view, and they MUST NOT appear in a view query or in a record's history. They
use no object storage and no derived cache.

Profiles: outbound_messaging
Verified by: OM-AC-15

**OM-REQ-091**
A message MUST be kept, with its exact text, for as long as its incident. No
route deletes one. Deleting the source record, closing the incident, removing a
destination or unclaiming the profile MUST NOT delete a message. While the
profile is unclaimed its messages stay stored and unreachable.

Profiles: outbound_messaging
Verified by: OM-AC-13, OM-AC-15

**OM-REQ-092**
Messages MUST be part of operational backup and restore. They MUST NOT be part
of an incident bundle, a Snapshot, a report or a deck. The profile declares
`no_authoritative_incident_state` and `no_participation`: the Communications
Log row is the portable incident record, and a message is the sending
deployment's own delivery history.

Profiles: outbound_messaging
Verified by: OM-AC-13

# 14. Errors

**OM-REQ-100**
The profile MUST use the family errors of Table 14-A and otherwise only common
Core 01 errors. `error.details` holds `reason_code` and the members shown, and
never holds message text.

**Table 14-A. Family errors**

| `error.code` | Status | Retryable | Reasons and details |
| --- | ---: | --- | --- |
| `invalid_outbound_message_request` | `400` | No | `malformed_body`; `unknown_member`, `missing_member`, `invalid_value` and `invalid_text` with `field`; `text_too_long_for_destination` with `wire_length` and `wire_length_limit` |
| `outbound_message_not_found` | `404` | No | Empty details |
| `outbound_message_rejected` | `409` | No | Rows 3 to 8, 10 and 11 of Table 7-A; `tlp_above_destination_limit` adds `incident_tlp` and `maximum_tlp` |
| `outbound_message_failed` | `409` | No | A `failed` reason of Table 8-C. Job error summary only, never a route response. |
| `outbound_message_outcome_unknown` | `409` | No | An `unknown` reason of Table 8-C. Job error summary only, never a route response. |

Profiles: outbound_messaging
Verified by: OM-AC-04, OM-AC-06, OM-AC-07, OM-AC-09

# 15. Acceptance

Every criterion runs against a local TLS server that plays the service. No
automated test contacts Slack, Discord or another live service.

**Table 15-A. Criteria**

| ID | Criterion | Pass | Fail |
| --- | --- | --- | --- |
| OM-AC-01 | Nothing sends by itself | Creating, editing, importing and deleting Communications Log rows, opening the control and previewing produce no request at the fake service. | Any request arrives without a send action. |
| OM-AC-02 | The reviewed text is the sent text | A send with the digest of a current preview is accepted. Changing the row, the TLP, the text or the destination after the preview gives `preview_stale`. | A message differs from the last review. |
| OM-AC-03 | Configuration fails closed | Each invalid value of Tables 5-A and 5-B, a missing or extra path key, and a duplicate URL stop startup with the named key and the reason of Table 5-C. A valid manifest with an unreachable service reaches readiness. | Startup passes with an invalid value, fails on an unreachable service, or prints a URL. |
| OM-AC-04 | Text and encoding | Tables 6-A and 6-B and the digest example hold exactly. Each limit passes at its value and fails one above it. Listed direction controls are rejected. | Any byte differs, or text is shortened. |
| OM-AC-05 | Only the sent text leaves | The captured request equals Table 10-A. A scan for the incident key and title, identifiers, user names and the origin finds only what the user typed. | Any other value is present. |
| OM-AC-06 | TLP limits | The full matrix of five TLP values and null against four maximums gives exactly the results of rows 7 and 8 of Table 7-A. | One cell differs. |
| OM-AC-07 | Access | A hidden incident gives `incident_not_found`. A viewer can list and read and gets `authorization_denied` elsewhere. A deployment administrator without membership gets `incident_not_found`. An unclaimed profile gives the common reserved-family answer. | Another role succeeds or a hidden fact is shown. |
| OM-AC-08 | Changes before sending | Each row of Table 7-B, made to fail after acceptance, ends the message with its reason and no connection. | A connection is opened. |
| OM-AC-09 | One send, one message | A successful send produces one request, one message, one Job success and two audit occurrences. Exact replays add none. A changed replay conflicts. | Any count differs. |
| OM-AC-10 | Every outcome is classified | The fake service produces each row of Table 10-B and each retry case of OM-REQ-042, and the state, reason, request count and delays match. | One case differs. |
| OM-AC-11 | No double send | Stopping the server before the request, during it, after the service received it and before the final commit gives at most one received request in every case, and the states of OM-REQ-041 and OM-REQ-044. | The service receives two requests. |
| OM-AC-12 | Cancel | A cancel before an attempt gives `canceled` and no request. A cancel during an attempt is rejected and the real outcome is kept. A race gives exactly one of the two. | A canceled message is received. |
| OM-AC-13 | Backup, restore and bundles | A restored unfinished message becomes `unknown` and is not sent. Final messages restore unchanged. A bundle of an incident with messages exports, holds none of them, and imports. | A restore sends, or a bundle holds a message. |
| OM-AC-14 | Secrets and audit | A scan of responses, logs, telemetry, audit, Jobs, the database and bundles finds no webhook URL or token and no service response body. Audit holds no message text. | One is found. |
| OM-AC-15 | Reading messages | Order, filter, paging, exact members, events and read access while the incident is closed match sections 9 and 13. | One differs. |
| OM-AC-16 | The control | Browser checks cover both steps, no preselection, focus, wording of every state, the earlier-message notice, kept text after `preview_stale`, access loss and keyboard use. | A step can be skipped or a state is misworded. |

**OM-REQ-110**
The profile is complete only when every requirement above is implemented, every
criterion of Table 15-A passes, and the maintainer has recorded every check of
Table 15-B. Table 15-B is checked once, by hand, in a private test channel of
each live service before the first claim, because the services' documentation is
silent or indirect on these points.

**Table 15-B. Live checks**

| ID | To confirm |
| --- | --- |
| L-1 | Slack shows the encoded text with `mrkdwn: false` exactly as the sent text, for an incoming webhook. |
| L-2 | `<!here>` and `<@…>` typed by a user notify nobody in Slack. |
| L-3 | Discord shows backslash-escaped punctuation as the plain character. |
| L-4 | `@everyone` typed by a user notifies nobody in Discord. |
| L-5 | Discord accepts the release's `User-Agent`. |
| L-6 | Neither service shows a link preview. |

A web address in Slack may still appear as a clickable link. That is accepted.

Profiles: outbound_messaging
Verified by: OM-AC-01 to OM-AC-16

# Appendix A. Reasons (Informative)

- **No automatic resend after an unclear result.** A Slack incoming webhook
  offers no identifier that would let a repeat be recognized. Sending twice
  cannot be undone, so the user checks the channel and decides.
- **Queued messages end at a restart.** Destinations change only at a restart.
  Ending the queue there means that no accepted message can reach a channel
  other than the one reviewed.
- **`TLP:RED` is never allowed.** FIRST defines it as being for the eyes and
  ears of individual recipients only. A channel is not an individual recipient.
- **The marking line comes first.** FIRST requires the label directly before the
  information in messaging.
- **Wire length uses UTF-16 units.** Neither service states its counting unit.
  This count is never lower than the number of code points, so it is safe under
  both readings.
- **Slack's limit is 4,000.** Slack recommends at most 4,000 characters and
  shortens messages over 40,000.
- **Message text is not the row's summary.** `summary` is one line of at most
  512 characters. It starts the message, and the user writes the rest.
- **Signal is not built in.** No official interface for bots was found. The known
  unofficial client is GPL-3.0 and Signal's library is AGPL-3.0, which this
  repository's permissive-license rule excludes from the product.

# Appendix B. Owner-Contract Coverage (Informative)

| EXT-REQ-110 item | Where |
| --- | --- |
| Interfaces; request and response schemas; omission, null and defaults | §5, §9 |
| Limits | §5, §6, Table 7-A, §10 |
| Identifiers and generation | Table 4-B, OM-REQ-002 |
| Normalization, canonical form, ordering, paging | §6, OM-REQ-054 |
| Scope, source of truth, mutability | OM-REQ-053, §13 |
| Concurrency and idempotency | OM-REQ-023, OM-REQ-052 |
| Authorization and disclosure | OM-REQ-050, §12 |
| Lifecycle and transitions | §8 |
| Delete, restore, supersession, retention, purge | §13 |
| Errors, precedence, retryability | Table 7-A, §14 |
| Audit | Table 12-B |
| Revisions, state version, migration lineage | None: OM-REQ-090. The table is a Core migration. |
| Jobs, proof, cancellation, reconciliation | §8 |
| Derived state and object storage | None: OM-REQ-090 |
| Client states and cleanup | §11 |
| Security, secrets, egress | §12 |
| Backup, restore, portability, Snapshot and Reporting | §13 |
| Verification | §15 |
