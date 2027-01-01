# Outbound Messaging specification tracker

Status: units OM-1 and OM-3 were adopted on 2027-01-01. Unit OM-2, the relay, is
proposed and not adopted. Nothing is built.

The adopted text is the [Outbound Messaging
NLSpec](../outbound-messaging-nlspec.md), version 1.0.0, with its companions in
Core 00, Core 01, Core 03, Core 04, the Extensions NLSpec, the OpenTelemetry
NLSpec, `docs/domain.md` and `docs/design.md`. The record is the "Outbound
Messaging OM-1 and OM-3" row and paragraphs of [Appendix
J](../spec/J_adoption_records.md). This file holds what is still open.

## Units

| Unit | Content | State |
| --- | --- | --- |
| OM-1 | The profile with Slack and Discord destinations | Adopted on 2027-01-01 |
| OM-2 | Operator-run relay, the only path to Signal | Proposed. Waits on D-7. |
| OM-3 | Vocabulary and appearance | Adopted on 2027-01-01 |

## Decisions for the maintainer

On 2027-01-01 the maintainer answered "Accept all six" to the question "Accept
the draft's recommended answers to its first six open decisions?". D-1 to D-6
are settled, and the adopted NLSpec states them. The answer authorizes no schema
change and no implementation.

| ID | Question | Decision of 2027-01-01 | Where the specifications state it |
| --- | --- | --- | --- |
| D-1 | Who may send? | Editor, reviewer and admin of the incident | OM-REQ-050, Table 7-B |
| D-2 | What about a Communications Log row with a privilege tag? | It cannot be sent | Row 4 of Table 7-A, Table 7-B |
| D-3 | May a closed incident send? | No. Reopen it first. History stays readable. | Row 2 of Table 7-A, Core 01 REQ-01-590 |
| D-4 | How long is the sent text kept? | As long as the incident, with no delete | OM-REQ-091, Table 9-E |
| D-5 | Does an incident bundle carry the messages? | No, as with decks. The Communications Log row travels. | OM-REQ-092, Extensions Table 6-B |
| D-6 | Which incidents may use a destination? | Every incident of the deployment | OM-REQ-013, Table 5-A |

D-6 accepts a known risk. An analyst can send text of one incident to a channel
meant for another. The Review step names the channel and its audience, and
nothing else prevents the mistake.

Still open:

| ID | Question | Effect |
| --- | --- | --- |
| D-7 | May an operator connect a relay to a GPL program such as `signal-cli`? | Decides unit OM-2 only. OM-2 ships no such program, but it exists to make this possible. OM-1 does not depend on the answer. |

## Work after adoption

| Step | Work | Needs | State |
| --- | --- | --- | --- |
| W-1 | Apply the adopted text and record it in Appendix J | The maintainer's answer | Done on 2027-01-01 |
| W-2 | Author the typed inputs: recognition, discovery, classification, claim configuration, profile fragment, client support, inspector registry, errors and their telemetry classes, OpenAPI source and threat model. Regenerate. | W-1 | Open |
| W-3 | Add the message table | **A separate schema authorization.** It would be migration `00002`, the first after the single baseline, and brings the work that the first new migration already owes. A Recovery generation change is likely and is to be confirmed. | Open |
| W-4 | Build configuration, encoding, conditions, routes, worker and restore rule, with the fake service | W-2, W-3 | Open |
| W-5 | Build the control | W-4 | Open |
| W-6 | Write the operator guide for creating a webhook and choosing `audience` and `maximum_tlp` | W-4 | Open |
| W-7 | Run the live checks L-1 to L-6 | W-4, and a test channel from the maintainer | Open |

## Checks against the live services

NLSpec Table 15-B requires these six checks once, in a private test channel of
each service, before the first claim. This table adds the reason for each and
what to do if it fails. Automated tests use a local TLS server only. The
maintainer records the results here. None has been run.

| ID | To confirm | Why | If it is wrong |
| --- | --- | --- | --- |
| L-1 | Slack shows the encoded text with `mrkdwn: false` exactly, for an incoming webhook | Slack documents the member for messages and says webhooks follow the same rules, but the webhook page does not name it | Send the text as a `plain_text` block. Its limit is 3,000 characters, so Table 6-A changes. |
| L-2 | `<!here>` and `<@…>` typed by a user notify nobody in Slack | Follows from the documented escaping | Stop. The encoding is wrong. |
| L-3 | Discord shows backslash-escaped punctuation as the plain character | Discord's API pages do not describe Markdown escaping | Send the text in a code block and reject text that holds three backticks. |
| L-4 | `@everyone` typed by a user notifies nobody in Discord | Documented for an empty `parse` list | Stop. |
| L-5 | Discord accepts the release's `User-Agent` | Discord may block an invalid one | Change the constant. |
| L-6 | Neither service shows a link preview | Documented for both | Adjust the members of Table 10-A. |

## Unit OM-2, proposed: relay destination

Proposed and not adopted. This text was Annex A of the draft. On adoption it
becomes Annex A of `docs/outbound-messaging-nlspec.md`, a minor version, and its
non-goal row for Signal and its Appendix A reason change with it.

A relay is a separate program that the operator installs and runs. It accepts a
message from Cartulary and passes it to a service that Cartulary does not
support, such as Signal. Cartulary does not ship, download, start or check a
relay.

**OM-REQ-120**
`destination_type` gains the value `relay`. A relay destination has the members
of Table 5-A except `webhook_url_ref`, and the members of Table A-1.

**Table A-1. Relay members**

| Member | Type | Required | Default | Rule |
| --- | --- | --- | --- | --- |
| `service_name` | String | Yes | None | `display_name_line_v1`, at most 40 characters, for example `Signal`. |
| `relay_url_ref` | Object | Yes | None | `secret_ref_v1`. An absolute `https` URL with no user information, query or fragment. A port is allowed. |
| `bearer_token_ref` | Object | Yes | None | `secret_ref_v1`. 32 to 512 printable ASCII characters without spaces. |
| `ca_file` | String | No | System trust bundle | Absolute path to a PEM file of at most 262,144 bytes, under the path rules of OM-REQ-010. |

Profiles: outbound_messaging
Verified by: OM-AC-17

**OM-REQ-121**
Every rule of sections 6 to 13 applies to a relay with these additions:

- Wire text is the sent text unchanged, with a wire length limit of 4,000.
- The request carries `Authorization: Bearer <token>` and a JSON body with
  exactly `schema_id` (`cartulary.outbound_message_relay_request.v1`),
  `delivery_id`, `tlp` and `text`.
- `delivery_id` is a random UUID that is used for nothing else. It is the same
  for every attempt of one message, so that a relay can discard a repeat.
- Status `200` with a JSON body whose only member is `accepted: true` is `sent`.
  Every other response follows Table 10-B.
- Secrets under OM-REQ-081 include the relay URL and the token.

Profiles: outbound_messaging
Verified by: OM-AC-17

**OM-REQ-122**
The control MUST show the state `sent` of a relay as
`Handed to the relay for <service name>`. Review MUST say that the operator's
relay and the named service both handle the message, and that the relay can read
it even when the service is end-to-end encrypted.

Profiles: outbound_messaging
Verified by: OM-AC-17

| ID | Criterion | Pass | Fail |
| --- | --- | --- | --- |
| OM-AC-17 | Relay | OM-AC-03 to OM-AC-05, OM-AC-10, OM-AC-11, OM-AC-14 and OM-AC-16 pass for a fake relay with a private certificate authority, and a wrong token gives `destination_refused`. | One differs. |

## Sources read

- [Slack incoming webhooks](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/)
- [Slack message formatting](https://docs.slack.dev/messaging/formatting-message-text/)
- [Slack link previews](https://docs.slack.dev/messaging/unfurling-links-in-messages/)
- [Discord webhooks](https://docs.discord.com/developers/resources/webhook)
- [Discord messages](https://docs.discord.com/developers/resources/message)
- [Discord API reference](https://docs.discord.com/developers/reference)
- [FIRST Traffic Light Protocol](https://www.first.org/tlp/)
- [signal-cli](https://github.com/AsamK/signal-cli)
- [libsignal](https://github.com/signalapp/libsignal)
