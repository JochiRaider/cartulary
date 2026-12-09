# Cartulary STRIDE Review v1

## 1. Scope, baseline and method

This is the first step of a security review task. It is a whole-system STRIDE review at the trust-boundary level. It names each boundary, the threats that cross it, the control that answers each threat and the test or contract that proves the control. It ranks the gaps and partial controls it found.

| Item | Recorded baseline |
| --- | --- |
| Deliverable | `docs/handoffs/stride-review-v1.md`. The review itself changed nothing else. Afterwards the threat-model contract was seeded from it and two high findings were fixed (§9). |
| Checkout | `/home/jochi/code/cartulary`, branch `main`, commit `c2ca69b66` (2026-12-08). The tree had an unrelated local edit to `docs/handoffs/recovery-module-refactor-tracker.md` and an untracked `decls.json`. |
| Scope | The whole system at the trust-boundary level: the browser and client edge, authentication, in-server authorization and audit, hostile content ingress, reference packs and extensions, the render sandbox, release and export egress, telemetry, PostgreSQL, the object store, the container and host boundary, the operator plane, deployment configuration and keys, and the release supply chain. |
| Deployment reviewed | The packaged on-prem deployment in `deploy/mvp` (`docker-compose.yml`, `Containerfile`, `application-seccomp.v1.json`, PostgreSQL provisioning, systemd timers, package scripts). Its `config.toml.example` declares `deployment_profile = "on_prem"`, and REQ-04-112 forbids presenting it as disconnected-profile conformance. |
| Authority | [Core 04](../spec/04_security_deployment_and_conformance.md) §4.4 REQ-04-049 to REQ-04-051 require a project-local STRIDE threat model, and AC-048 requires each entry to map a threat to at least one control and one verification hook. §4.5 REQ-04-053 names the focused CWE controls. Core 01, Core 02, and the Reference Pack, Extensions, Reporting, Network Flow and OpenTelemetry NLSpecs govern their own scopes. |
| Method | STRIDE applied to each element and flow that crosses a trust boundary. Seven static reviews ran in parallel, one per boundary group. Their reports were merged, de-duplicated and renumbered by boundary. Every high-severity finding and most medium findings were reread in the cited code before inclusion; §4 marks which. |
| Evidence posture | Static reading, then two targeted confirmation passes (§8). No harness row or product test was run, and a verification hook named here was found in the tree, not executed. "Inferred" marks a claim that rests on upstream defaults or indirect evidence. Line numbers not marked as rechecked come from the parallel reviews and may drift by a few lines. |
| Confirmation run (2026-12-08) | The four inferred findings were checked against the pinned PostgreSQL 18.6 and SeaweedFS 4.48 images in throwaway containers, and against the reporting code with a throwaway Go test applied through `go test -overlay`. The checkout was not modified, and the containers, network and keys were removed afterwards. |
| Second pass (2026-12-08) | Ten medium findings never reread in the code, B04-D4, five inferred entries and four unassessed areas were rechecked by three read-only reviewers, and their main claims were spot-checked in the cited code. A throwaway Go test measured the CSV preview's memory, and a throwaway container tested address reachability under Docker Desktop. The checkout was not modified, and the container and network were removed. |
| Non-goals | Code, test, contract, migration or specification changes; dynamic or penetration testing; product conformance sign-off for AC-048. **Remediation requires a later authorized task.** |

**Status vocabulary.** `mitigated`: a control exists in code or configuration and answers the threat. `partial`: a control exists but leaves a named hole. `gap`: no control answers the threat. `accepted`: an adopted specification states the residual risk. `not assessed`: outside what this pass could establish.

**Severity.** `High`: reachable by an ordinary authenticated user or an unauthenticated network client, with deployment-wide impact. `Medium`: needs a narrower precondition (a compromised process, an insider role, a specific deployment) or has bounded impact. `Low`: defence in depth, hard to reach, or minor impact.

## 2. Summary

The system has strong controls in the places that are hardest to retrofit:

- Sessions are opaque tokens stored as keyed fingerprints. CSRF and WebSocket Origin checks fail closed.
- Cross-incident integrity is enforced by both handler checks and composite foreign keys.
- SQL is built from closed fragments with a static analyzer.
- PostgreSQL uses certificate-only purpose logins over TLS 1.3, and the runtime role cannot run DDL.
- Reference packs use offline TUF with Ed25519 thresholds and complete fail-closed integrity checks.
- Backups are sealed with per-artifact keys and bound associated data.
- The render sandbox combines namespaces, two seccomp layers and a loopback-only network broker.
- Telemetry cannot be enabled or redirected through the environment.
- Harness routes are compiled out of the production binary.

The weaknesses cluster in five areas:

1. **Request and parser bounds.** No global request-body ceiling exists. The import-session upload buffered the whole file before checking its size or the caller's role (fixed after the review, §9), and XLSX discovery ran synchronously with no limit on units or cells (moved to its job after the review, §9; the unit and cell caps await a proposed spec block). The generic CSV preview has no column ceiling; one default-size file makes a single request hold about 11 GiB (measured, §8.4).
2. **First-run and key hygiene.** The packaged installer copied an example bootstrap manifest whose known password the product accepted (fixed after the review, §9). The committed fixture master key is accepted for Auth and Recovery, and neither master key can be rotated.
3. **Defence in depth inside the deployment.** Incident history is append-only only by convention. The app container can delete every backup. One SeaweedFS admin identity serves every process. SeaweedFS's internal listeners are open to every container on the Compose network; the confirmation run showed that a peer container can read, write and delete evidence objects and mint a new S3 admin identity without any credential.
4. **Abuse controls at the edge.** Password and TOTP guessing is not throttled per account. A TOTP code can be replayed within its window. Failed logins leave no record. No browser security headers are sent. Every socket message costs each subscriber two membership queries, with no socket cap or inbound rate limit.
5. **Trust and approval at the egress and supply chain.** Pack producers cannot rotate root keys. Rendered PDFs are not checked outside the sandbox. Approvers cannot retrieve the bytes they approve. Free text that names a party not recorded in the snapshot is released to every external recipient (confirmed with a reproduction).

Counts: 174 register entries across 15 boundaries. Of these, 79 need action (1 high, 25 medium, 53 low), 91 are mitigated and 4 are accepted; none is left unassessed. The review found 4 high findings; B04-D1, B14-S1 and B04-D2 were fixed afterwards (§9). §7 lists 16 accepted residuals drawn from the specifications.

## 3. System model

### 3.1 Assets

| Asset | Where it lives | Why it matters |
| --- | --- | --- |
| Incident records, revisions and history | PostgreSQL (`change_sets`, `change_set_mutations`, `record_revisions`, incident-owned tables) | The investigation itself; history is the attribution record. |
| Evidence blobs and previews | SeaweedFS bucket; handles and slots in PostgreSQL | Hostile bytes on the way in, sensitive bytes on the way out. |
| Chain-of-custody and audit | `evidence_custody_events`, `deployment_admin_audit_events`, `administrative_audit_projections` | Non-repudiation. |
| Credentials and sessions | `users`, `user_sessions`, sealed TOTP and PKCE envelopes | Account takeover. |
| Deployment keys | Auth master key, Recovery master key, Revisions conflict-token ring, Network Flow cursor and safe-digest rings, TLS keys | Everything sealed or signed depends on them. |
| Reference-pack trust | Trust bootstrap file, `reference_pack_roots`, producer signing seeds | Supply chain of enrichment and framework data. |
| Snapshots, releases and bundles | PostgreSQL render bundles, exports root, incident bundles | Data that leaves the system to external recipients. |
| Backups and restore targets | `cartulary-backups` volume, exported recovery bundles, restore-verification database and bucket | Recoverability, and a complete copy of everything. |
| Telemetry | OTLP exporter configuration and headers, local diagnostics | Egress channel and secret material. |
| Runtime roots | `tmp`, `exports`, `reference-packs`, `backups` volumes | Plaintext incident data at rest. |

### 3.2 Data-flow diagram

```mermaid
flowchart LR
    subgraph External["Outside the deployment"]
        Browser["Analyst browser"]
        Automation["Automation client (bearer)"]
        IdP["Enterprise IdP (optional)"]
        Recipient["External report recipient"]
        Producer["Reference-pack producer host"]
        Collector["OTLP collector (optional)"]
    end
    subgraph Host["Deployment host"]
        Proxy["Reverse proxy (optional)"]
        Operator["Host operator: package.sh, systemd"]
        Files[("Installation dir: .env, config, bootstrap manifest, key rings, TLS")]
        subgraph App["app container"]
            Server["cmd/server: API, WebSocket hub, jobs, web assets"]
            Sandbox["Render sandbox: bwrap, Node, Chromium"]
        end
        subgraph Ops["one-shot operator containers"]
            Migrate["cmd/migrate"]
            OpCLI["cmd/operator: backup, restore, init, pack import"]
        end
        PG[("PostgreSQL")]
        S3[("SeaweedFS: S3, master, volume, filer")]
        Roots[("Volumes: backups, reference-packs, tmp, exports")]
    end
    Browser -->|"B01 HTTPS and WSS"| Proxy --> Server
    Automation -->|"B01 bearer"| Proxy
    Browser <-->|"B02 OIDC or SAML front channel"| IdP
    Server -->|"B02 token, discovery, JWKS"| IdP
    Server -->|"B07 stdin request, files back"| Sandbox
    Server -->|"B10 TLS 1.3, cert login"| PG
    Server -->|"B11 TLS, SigV4"| S3
    Server --- Roots
    Server -->|"B09 OTLP"| Collector
    Server -->|"B08 bundle download"| Browser
    Browser -.->|"B08 out of band"| Recipient
    Producer -.->|"B05 offline media"| Roots
    Operator -->|"B13"| Ops
    Operator --- Files
    Files -->|"B14 mounts and environment"| App
    Ops -->|"B10, B11"| PG
    Ops --> S3
    Ops --- Roots
```

### 3.3 Trust boundaries

| ID | Boundary | What crosses it |
| --- | --- | --- |
| B01 | Client edge: browser, automation client and optional proxy to the app's TLS listener | Session cookies or bearer tokens, CSRF tokens, JSON and multipart bodies, WebSocket frames, web assets. |
| B02 | App to enterprise IdP | OIDC authorization codes with PKCE, ID tokens, SAML assertions. |
| B03 | Authenticated principal to incident-scoped data, inside the server | Incident and record identifiers, role decisions, opaque capabilities (handles, upload tokens, job IDs), socket subscriptions. |
| B04 | Hostile content to parsers | Evidence uploads, XLSX and CSV imports, Network Flow imports, incident bundles from other deployments, clipboard paste. |
| B05 | Reference-pack producer to deployment | Signed containers, trust bootstrap, administrative upload and operator import. |
| B06 | Extension profiles to the server | Compiled-in profiles, configuration claims, reserved route families, staged extension objects. |
| B07 | Server to render sandbox | Post-redaction slide source and assets in; PDF and SVG files and a protocol message out. |
| B08 | Release and export egress | Approved releases, incident bundles, retained artifacts, clipboard and spreadsheet exports. |
| B09 | Telemetry egress | OTLP spans, metrics and logs; exporter headers; startup diagnostics. |
| B10 | Processes to PostgreSQL | Purpose logins (runtime, migration, recovery), SQL, grants and triggers. |
| B11 | Processes to the object store | S3 credentials and requests; SeaweedFS internal listeners on the Compose network. |
| B12 | Container to host | Volumes, image files, seccomp and capabilities, environment secrets, data at rest. |
| B13 | Operator plane | Operator and migrate commands, backup and restore, restore verification. |
| B14 | Deployment configuration, secrets and keys | `config.toml`, `.env`, master keys, key rings, the first-admin bootstrap manifest. |
| B15 | Release supply chain and build profiles | Release archive and image delivery; production versus harness builds. |

## 4. Findings that need action

Findings are ranked most severe first. "Rechecked" means the claim was reread in the cited code for this document; "Confirmed" means a confirmation run in §8 reproduced it, and "Measured" that §8.4 measured it. Full entries, with controls and hooks, are in §5.

### 4.1 High

| Rank | ID | Finding | Rechecked |
| --- | --- | --- | --- |
| 1 | B04-D1 | **Fixed after the review (§9).** Any authenticated session could exhaust the app's heap with one import-session upload. `imports/http_handlers.go:116` parses the multipart envelope, which `io.ReadAll`s the file (`httpapi/upload_envelope.go:206`), before the role check at `:126` and the size check in `imports/discovery.go`. No `MaxBytesReader` exists in `httpapi`. | Yes |
| 2 | B04-D2 | **Fixed after the review (§9).** An editor on any incident can exhaust memory and bloat the database with a small workbook. XLSX discovery runs synchronously inside the request (`imports/application_operations.go:24`), turns every table and non-builtin defined name into a unit, decodes every cell of every unit into a map, and stores a full copy of the source per unit. Ceilings apply per unit, not per session. | Yes |
| 3 | B14-S1 | **Fixed after the review (§9).** The default install produced a live bootstrap manifest with a known password. `deploy/mvp/scripts/install.sh:25-28` copies every `*.example` to a live file. `bootstrap-admin.json.example` carries `"initial_password": "ReplaceThisBootstrap1!"`, which passes password provisioning, and the package rejects `replace-*` placeholders only in `.env` (`package-common.sh:37`). Whoever logs in first receives a bootstrap token, enrols TOTP and holds the only `deployment_admin`; re-bootstrap then fails closed. | Yes |
| 4 | B04-D5 | One CSV upload can make a single preview request hold about 11 GiB. Generic CSV preview disables the column ceiling (`imports/generic_projection.go:34`; `0` skips the check at `tabularingest/delimited_decoder.go:135`), so only the 32 MiB source cap bounds the width. A throwaway test measured 351 bytes of retained heap per header column, linear from 262,144 to 2,097,152 columns; a default-size file of commas would hold about 11 GiB and allocate about 15 GiB before the response is encoded. An editor uploads the file; any member can then request the preview, which re-reads the file until mapping approval (`http_handlers.go:248-249`, `generic_projection.go:127-138`). The app service has no memory limit and `restart: "no"`. Approval then inserts one row per record with no row ceiling (`generic_rows.go:33-45`). REQ-04-079 exempts CSV, so this is also a specification gap. | Measured |

### 4.2 Medium

| Rank | ID | Finding | Rechecked |
| --- | --- | --- | --- |
| 5 | B01-S1 | No per-account or per-source throttle on password or TOTP guessing. The password is verified independently of the second factor (`auth/session_handlers.go:25-34`), and only a global budget of two concurrent PBKDF2 workflows limits the rate. | Yes |
| 6 | B10-R1 | Incident history and custody are append-only only by convention. `cartulary_runtime` holds `INSERT, SELECT, UPDATE, DELETE` on `change_set_mutations`, `change_sets`, `record_history_entry_refs`, `record_revision_conflict_facts`, `record_revisions` (`00008_revisions.sql:54-140`) and `evidence_custody_events` (`00017_evidence.sql:141`), with no reject trigger. The audit tables do have one (`00028_administrative_audit.sql`). | Yes |
| 7 | B12-T1 | A compromised app can delete every retained backup and block package start, since a fresh backup is a readiness gate. The app mounts `cartulary-backups` read-write (`docker-compose.yml:423`) because startup requires `W_OK` on every root (`config/validation.go:167`), although the server never uses that root. | Yes |
| 8 | B11-E1 | One SeaweedFS admin identity, configured from `AWS_ACCESS_KEY_ID`, serves the app, migrate, init and recovery containers, including the restore-verification bucket. No `-s3.config` or per-purpose identity exists. SeaweedFS logs "Added admin identity from AWS environment variables", and the key creates and deletes buckets. The object-store threat policy asserts "least-privilege" and "no wildcard credentials" with no hook that examines credential scope. | Confirmed |
| 9 | B11-E2 | SeaweedFS runs `server -ip.bind=0.0.0.0` on the shared Compose network with no JWT signing, whitelist or network split. Any peer container can, without credentials, read master and volume status, list buckets and read, write and delete objects through the filer, bypassing S3 signatures. It can also mint a new S3 Admin identity through the filer's IAM service, which SeaweedFS logs as "unauthenticated". Per-purpose S3 identities alone would not close this. The release check flags only host port publication (`seaweedfs-release-evidence.mjs:389-393`). | Confirmed |
| 10 | B04-E1 | The client's `content_type_hint` becomes the "observed" type that drives preview allowlisting. The upload PUT stores the hint as the object's Content-Type, verification reads it back (`evidence/blob_verification_object.go:54`), and `access_repository.go:33` falls back to the hint. Redemption sends no `nosniff`, CSP sandbox or `no-store`, and the preview iframe is same-origin without `sandbox` (`useEvidenceHandleAccess.tsx:414-421`). Breaks REQ-04-053 CWE-434 and AC-053. | Yes |
| 11 | B08-I1 | Free text that names a party not recorded in the snapshot is released to every external recipient. Timeline and evidence text gets an empty disclosure-partition set (`reporting/subject_disclosure.go:72-75`), `fieldDisclosureAllowed` returns true for an empty set (`redaction.go:1563`), and no later gate checks the text. A reproduction released Party B text to Party A through both the redaction entrypoint and the built-in template. When Party B is itself a recorded Party, the whole release fails closed instead. The Reporting NLSpec says such content "remains unresolved" (Table 12-C), and REQ-04-046 forbids the disclosure. | Confirmed |
| 12 | B08-T1 | A compromised renderer could emit a PDF with active content that becomes the approved external artifact. The server checks only the `%PDF-` prefix (`render_stage.go:194`); normalization runs inside the sandbox, and Chromium runs with `--no-sandbox`. | Yes |
| 13 | B03-E1 | No single incident-authorization enforcement point. Central admission authenticates and admits path values only (`httpapi/admission.go:146-160`); each handler must call the incident checker. Every sampled route does, but no catalog-wide non-member sweep exists. | Yes |
| 14 | B03-E3 | A `deployment_admin` can reset an incident member's password or TOTP without step-up (`auth/user_admin_handlers.go:262-355`), then sign in as that member and read the incident REQ-04-029 otherwise hides. Resets are audited and revoke sessions; the target is not notified. | Reported by two reviews |
| 15 | B01-D1 | No global request-body ceiling. `strictjson/object.go:66` `io.ReadAll`s every JSON body, including the unauthenticated login, before capacity admission. | Yes |
| 16 | B01-D3 | Unauthenticated login attempts can fill the shared credential-work budget and lock every user out of login while the flood lasts. The budget is two active and eight queued workflows with a 2 s wait (`authn/password.go:20-23,41-78`), as REQ-04-166 requires. The slot is taken before the account lookup so that capacity failures do not reveal accounts (`auth/session_handlers.go:13-29`); holding slots for full 600,000-iteration derivations needs one known active email. No per-source or per-account limit exists. §8.6 explains why this stays medium. | Yes |
| 17 | B03-D1 | Every socket message costs each subscriber two uncached membership queries. Before delivering a message, each subscriber's session reruns `requireIncidentMembership` and `incidentClosed` (`collaboration/socket_session.go:238,245`), and each inbound frame costs two more (`:268,273`). Presence updates carry no stream sequence, so one presence or pong frame costs about 2N queries for N subscribers, on a 32-connection pool shared with requests and jobs. No inbound rate limit or socket cap exists (B01-D4), so one viewer with many sockets multiplies the load. Push revocation already exists, so the per-message recheck is redundant. Estimated from the code, not measured. | Yes |
| 18 | B05-T2 | Pack producers cannot rotate keys. Publication always signs root `"version": 1` (`referencepacks/format/publication/envelope.go:93`), and renewal refuses a changed bootstrap. A compromised online key or an expiring root forces a new repository ID, which resets rollback history. | Yes |
| 19 | B05-T1 | All six TUF signing seeds (three root, targets, snapshot, timestamp) live in one owner-only producer file (`referencepacks/format/publication/signer.go:14,74-81,105`); root is 2-of-3 and the other roles 1-of-1 (`envelope.go:89-91`). The `Signer` port could take an HSM adapter, but `publish.go:138` hard-wires the file signer. A thief holding the file can sign any content and, because consumers accept sequential root versions (RP-REQ-067), rotate the repository to their own keys and lock the producer out. The Reference Pack NLSpec requires only owner-only access. | Yes |
| 20 | B05-S1 | First-install trust is trust-on-first-use. The bootstrap root's digest is compared with `trusted_root_sha256` in the same object (`envelope/bootstrap.go:46-47`), and admission checks only that the root signs itself (`tuf.go:243-255`); no independent fingerprint exists. A repository added to the config is installed at the next start with a `system` audit entry and no human actor (`trust_repository.go:40-65`), but its content still needs a `deployment_admin` to import and activate it. A config edit cannot replace an existing root: a conflict fails startup. | Yes |
| 21 | B05-S2 | Any trusted repository can sign any `pack_key`. Release-sequence rollback protection is scoped by `(repository_id, pack_key)` (`reference_data/coordinator_identity.go:69`), so a second repository can supply older content for another repository's key. Activation still needs an administrator. | Yes |
| 22 | B14-I1 | The committed fixture key is accepted as the production Auth or Recovery master key, nothing checks that the two differ, and the Recovery key is not registered in the secret-purpose registry. Only the Revisions ring rejects its fixture. | Yes |
| 23 | B14-E1 | The Auth master key has no key identifier or rotation path: one key (`authn.go:62`) derives the token-fingerprint and CSRF keys, and sealed secrets leave no room for a key ID. The Recovery key is fingerprinted in the journal and a mismatch fails (`recovery/encryption.go:41-43,79-80`), but it is still one key with no ring, and backup envelope v3 carries no key ID. Recovering from compromise forces global session loss, TOTP re-enrolment and backup turnover with no overlap. The Revisions and Network Flow key rings show the pattern; REQ-04-165 specifies no rotation. | Yes |
| 24 | B14-R1 | Nothing attributes a change to deployment configuration, `.env` or key rings, although REQ-04-051's repudiation row lists "attributed deployment-config changes". AC-401's verification-basis digest covers the backup mechanism and root bindings, not keys, `.env` or an actor, and startup neither logs nor stores a config digest or key fingerprint. Trust-bootstrap additions are audited only as `system`, and Recovery key fingerprints make a key change detectable but not attributable. | Yes |
| 25 | B10-E2 | Restore-verification certificates authenticate as the production migration and recovery logins (`postgres-ident.conf:4-5`), and `pg_hba.conf` allows every database for those logins. A leaked verification certificate is a production schema-owner credential. In the other direction, the restore-verification database is provisioned with the same script, so the runtime login can connect to the restored copy. Every purpose login also has CONNECT and TEMPORARY on the `postgres` database. | Confirmed |
| 26 | B04-D3 | XLSX members are read whole into memory (`imports/xlsx.go:713`) before cell limits apply. A central-directory pre-scan caps the total declared size at the archive default of 2 GiB and the compression ratio at 100 (`xlsx.go:171-178`), but no per-member cap exists, so one worksheet from the 64 MiB source can approach 2 GiB. The merged-cell check is O(cells × merges) (`xlsx.go:443,625`) and runs once per located range (`discovery.go:25-27`), and each operator-region request re-parses the whole workbook (`application_operations.go:213`). Applying cell limits after parsing is what REQ-04-079 specifies. No imports test exercises the size or ratio rejections. | Yes (corrected) |
| 27 | B04-D4 | The clipboard batch route reads and parses the whole JSON body before the 8 MiB bound: the role check (`workbook/routes_batch.go:67`), then `io.ReadAll` with no limit and a full decode (`strictjson/object.go:66-74`), and only then the length check (`timeline/admission/batch.go:64`). REQ-04-053 requires the check "before parser allocation". No upstream body cap exists. JSON escaping can make a valid body six times the decoded text, so the fix needs a streaming bound on `clipboard_text`, not only an 8 MiB body cap. No route test sends an oversized clipboard. | Yes |
| 28 | B08-R1 | Approvers attest a hash they cannot inspect. The release resource returns metadata only, as REQ-01-478 requires, and the retained-artifact content route serves only imported files (`reporting/routes.go:61-71`, `portable_storage.go:146`). Only a `deployment_admin` can reach a native release's bytes, indirectly, through an incident-bundle export. The web app never calls approve or publish. Neither the Reporting NLSpec nor Core defines a native-release download, so this is a specification gap too. | Yes |
| 29 | B07-E1 | Chromium's own sandbox is disabled (`browser-profile.json:26`, `stage.ts:149`). The remaining layers are bwrap (user, PID, network, IPC, UTS and cgroup namespaces, no capabilities, a cleared environment, a read-only root), an inner seccomp filter that allows by default and intercepts only networking, namespace, ptrace, seccomp, io_uring and userfaultfd calls (`renderprocess/network_filter_linux_amd64.go:52-111`), and the app container's seccomp profile and dropped capabilities. Without an escape, a renderer exploit reaches only its own attempt. After a kernel or namespace escape it runs as the server's UID in the app container, with the master keys, S3 credentials and TLS keys. No memory, PID or CPU limit applies per attempt. Likelihood stays low given the closed rendering grammar. | Yes |

### 4.3 Low

| ID | Finding |
| --- | --- |
| B01-S2 | Login CSRF: public auth POSTs check neither Content-Type nor Origin, so a cross-site `text/plain` form can sign a victim into the attacker's account. |
| B01-S3 | TOTP codes can be replayed within the ±1-step window; no last-accepted step is stored (`authn.go:294-300`). |
| B01-S4 | Unknown or inactive accounts answer before PBKDF2 work (`session_handlers.go:25-28`), so timing reveals which accounts exist. |
| B01-S5 | Session and CSRF cookies lack the `__Host-` prefix (`auth_session_helpers.go:104-118`). |
| B01-T1 | CSRF tokens are compared with `!=`, not in constant time as Core 04 §1.3 requires (`httpauth.go:139,157`); five POST operations declare cookie auth without CSRF (believed side-effect-free). |
| B01-R1 | Failed logins and TOTP failures are not audited, and no client address is recorded anywhere. |
| B01-R2 | The client's `X-Request-Id` is stored verbatim in `change_sets` and audit rows; the fallback `req-N` counter repeats after restart (`httpapi.go:460-475`). |
| B01-I1 | No CSP, `frame-ancestors`, `nosniff`, `Referrer-Policy` or HSTS on any response. |
| B01-I2 | Auth responses carrying the TOTP seed or bootstrap token are not marked `no-store`. |
| B01-D2 | The HTTP server sets only `ReadHeaderTimeout` (`httpruntime/runtime.go:78-87`). |
| B01-D4 | No per-session cap on WebSocket connections. |
| B01-E1 | No `Access-Control-*` header is sent, but no test checks production routes for one; the only related test covers the test-route guard. Found while seeding the threat-model contract. |
| B03-E2 | Most mutation stores recheck only incident lifecycle inside the transaction, so a member removed mid-request can commit one more mutation. |
| B03-I1 | Session revocation reaches sockets only through the in-process hub; matters only with more than one server. |
| B03-R1 | Incident history has no system-actor form (`actor_user_id NOT NULL`), and evidence cleanup and verification workers write no audit. |
| B03-R2 | Saved views and incident default preferences change without history. |
| B04-D6 | No per-user or per-incident job quotas; verify jobs are not de-duplicated per blob. |
| B04-D7 | Unlimited 512 MiB pending upload slots per incident for 24 hours. |
| B04-T1 | Duplicate XLSX member names silently overwrite one another (`xlsx.go:179`). |
| B04-I1 | Evidence redemption sends no `Cache-Control: no-store`. |
| B04-E2 | Blob-level quarantine is unreachable in production: `QuarantineBlob` has only test callers, and no route, operator command or scanning hook sets it. Evidence can still be withheld: an editor can move the record from available to received, which blocks handle issue and redemption (`evidence/internal/policy/lifecycle.go:83`, `access_handles.go:92`, `access_repository.go:181-190`), and deleting the record or replacing its blob invalidates handles. Any editor can reverse that, and Core 02 defines the quarantine triggers without a surface that fires them. |
| B05-S3 | Eleven producer sources have no pinned `expected_sha256`. |
| B05-T3 | Live verification trusts the current root stored in the database; the runtime role can insert roots. |
| B05-T4 | A signer dropped by root rotation stays usable at activation until `trust_valid_until` (31 days at most). |
| B07-I2 | A compromised renderer can make attempt cleanup fail and leave redacted content on the shared tmp root. |
| B07-D1 | No rlimit, cgroup or quota per render attempt; the app service has no memory or PID limit. |
| B08-T2 | `slides.md` ships as the primary bundle member with braces unescaped; stock Slidev would evaluate them. |
| B08-T3 | The inspector copy button writes raw cell text; only grid range copy neutralizes formulas (CWE-1236). |
| B08-R2 | Publish and invalidate actors exist only in idempotency records. |
| B08-R3 | Whole-incident bundle downloads are not recorded. |
| B09-T1 | Core 04 §4.4 and `contracts/otel/config_hazard_fixture_matrix.v2.json` cite `internal/platform/config/config_otel_test.go`, which does not exist; the conformance tool checks only that evidence is non-empty. |
| B09-I2 | Telemetry attribute privacy relies on calling `SafeAttributes`; no static check enforces it. |
| B09-I3 | A raw boolean environment value can appear in startup diagnostics (`telemetry/configuration/policy.go:302`). |
| B09-I4 | No recovery middleware: `net/http` logs a handler panic's value and stack unredacted, with no request ID (`httpruntime/runtime.go:86`). A panic in a socket's read goroutine is not recovered and ends the process (`collaboration/socket_session.go:188`). Incident data in a panic value is unlikely, and job workers recover. |
| B10-E3 | EXECUTE on every pgcrypto and citext routine is granted to runtime and recovery. |
| B10-D1 | Any holder of a purpose-login certificate can hold the process-lease advisory keys and block startup or restore. Confirmed, but revoking PUBLIC EXECUTE would not help: all three purpose logins need the advisory-lock functions. This reduces to protecting the certificates. |
| B10-V1 | Role tests provision through `internal/testutil/pgcontract/steps.go`, a hand-kept copy of the packaged `postgres-provision.sql` with no parity check. |
| B11-S2 | Restore-verification S3 keys must equal the primary keys, contrary to `.env.example`. |
| B12-T2 | Image binaries are owned by the app user and the root filesystem is writable, so the app can rewrite its own binaries (`Containerfile:10-12`). |
| B12-E1 | Operator containers lack `cap_drop`, `no-new-privileges` and seccomp; no service has a read-only root filesystem; systemd units run as root. |
| B12-I1 | Data at rest is unencrypted except backups. Low for the on-prem package; high for any flyaway claim (CWE-312, AC-055). |
| B12-I2 | Every key is exported to every child of `package.sh`, and long-running containers carry secrets in their environment. |
| B12-I3 | The package publishes only `127.0.0.1:8080`, but no test or release check asserts it. Found while seeding the threat-model contract. |
| B13-R1 | Recovery operations record a generic operator actor with no OS user or host. |
| B13-R2 | `migrate up` and object-store init write no administrative audit. |
| B13-I1 | The recovery journal envelope stores a plaintext SHA-256 beside the ciphertext. |
| B13-I2 | Failed restore-verification copies persist in plaintext, and the runtime login can connect to that database (confirmed). |
| B13-E1 | The recovery-operation lock has no loss monitoring; `migrate up` does not check that the server is stopped; object-store init opens a TRUNCATE-capable pool for a format check. |
| B14-I2 | `deployment_bootstrap_state.artifact_sha256` is a plain SHA-256 of a manifest that contains the initial password (`bootstrap.go:323`); REQ-02-246 requires the digest. |
| B14-I3 | Bootstrap diagnostics include raw `err.Error()` text. |
| B14-T1 | The main config is read with `os.ReadFile` (follows links, unbounded); no caller checks key or manifest file modes. |
| B14-E5 | The runtime role can delete the bootstrap marker (`00005_deployment_admin.sql:93`). |
| B15-T1 | Release authenticity rests on an out-of-band SHA-256; there is no signature. |

## 5. Threat register by boundary

Each entry maps a threat to its control and verification hook, as AC-048 requires. Hooks are test functions, contract files, acceptance criteria or Make targets found in the tree; none was run for this review.

### 5.1 B01: client edge

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B01-S1 | S | Online guessing of a known account's password, then its TOTP. | Global PBKDF2 budget only (REQ-04-166; `authn/password.go:20-77`). | None found. | gap |
| B01-S2 | S | Login CSRF through a cross-site `text/plain` form; also overwriting a user's enterprise-binding cookie. | None; REQ-04-003 covers cookie-authenticated requests only. | None found. | gap |
| B01-S3 | S | Replay of a captured TOTP code within about 90 seconds. | None (`authn.go:294-300`, `Skew: 1`). | None found. | gap |
| B01-S4 | S | Account enumeration by login timing. | None (`session_handlers.go:25-28`). | `TestLoginCapacityAdmissionDoesNotDiscloseAccountExistence_Unit` covers capacity responses only. | gap |
| B01-S5 | S | Cookie tossing or fixation from a same-site sibling host. | `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`; CSRF token is an HMAC of the session token. No `__Host-` prefix. | `internal/testutil/authcookietest` via `authentication_process_test.go`. | partial |
| B01-S6 | S | Guessing or stealing session tokens at rest. | 32 CSPRNG bytes; only an HKDF-keyed HMAC fingerprint is stored (`authn.go:199-260`). REQ-04-002. | `TestLoginSessionAndLogout_Process`, `TestLoginCreatesSessionAndResource_Unit`. | mitigated |
| B01-S7 | S | Session lifetime abuse after logout, disablement or credential change. | Idle 30 min and absolute 12 h; user row re-read per request; all sessions revoked on credential change; five-session cap. Core 04 §1.1.1. | `TestConcurrencyLimitRevokesLRUNonCurrent_Integration`, `TestPasswordChangeFlow_Process`, `TestUserAdminAndRevokeAll_Process`, `TestCentralAuthenticatorPublishesSessionExpiry`. | mitigated |
| B01-S8 | S | Using a bootstrap token as a session or on `/ws/v1/*`. | Admitted only on operations declaring it; rejected beside a cookie (`httpauth.go:97-114`); socket admission rejects it. REQ-04-084. | `TestBootstrapTokenRouteBoundaries_Integration`, `TestCentralAuthenticatorCredentialPrecedence`. | mitigated |
| B01-S9 | S | Spoofed `X-Forwarded-*` headers or a mismatched public origin. | No forwarded-header use; origin only from validated `application.public_origin`; TLS 1.3 listener whose certificate must cover the origin. | `TestServerRunnerRejectsTLSBeforeRuntime`. | mitigated |
| B01-T1 | T | CSRF on cookie-authenticated mutations. | Fail-closed HMAC double submit (`httpauth.go:148-160,265-274`). Non-constant-time comparison; five cookie-only POST operations (workbook query and locate, report-composition validate, imports mapping preview and source inspection). REQ-04-003, CWE-352. | `TestCookieMutationCSRF_Unit`, `TestCSRFFailClosed_Process`, `TestSecurityGuardHonoursDeclarations`. | partial |
| B01-T2 | T | Cross-site WebSocket hijacking. | Origin must equal the public origin before authentication; session and membership checked before upgrade (`ws.go:59-65`). CWE-352. | `TestCookieSocketRejectsUntrustedOrigin_Integration`, `TestConnectionFrameIOAndOrigin`. | mitigated |
| B01-T3 | T | Duplicate or smuggled JSON members. | `strictjson` rejects duplicates and trailing data; routes reject unknown members. | `TestLoginRequestShape_Unit`. | mitigated |
| B01-T4 | T | Substituted packaged web assets. | Every embedded asset hashed and matched both ways against a manifest bound to an integrity pin; a mismatch stops startup (`webassets.go:96-284`). Pin and assets ship in the same binary, so this proves consistency; provenance rests on binary integrity (B15). | `TestReadBrowserRootHTMLRejectsStaticMappingMismatch`, `TestWriteClientBuildContractsBindsExactStaticMapping`, `TestServerEmbeddedFrontendAssets_ProcessSmoke`; none changes an asset's bytes. | mitigated |
| B01-R1 | R | Undetectable brute force; denied requests not attributable. | Telemetry records status only; user and session IDs are forbidden attributes. Core 04 §3 does not require denial audit. | None found. | gap |
| B01-R2 | R | Forged or colliding correlation IDs in audit rows. | None; header used verbatim (`httpapi.go:460-475`). | None found. | partial |
| B01-I1 | I | Missing browser security headers weaken XSS, framing and sniffing defences. | React escaping only. | None found. | gap |
| B01-I2 | I | Caching of responses carrying the TOTP seed or bootstrap token. | `no-store` is opt-in per operation (`operation_catalog.go:310-316`); auth does not opt in. | None found. | partial |
| B01-I3 | I | Internal error details in responses. | `internal_error` carries empty details (`api_error.go:28-35`; `httpapi.go:433-438`). | `TestErrorCodeGuardHonoursDeclarations`. | mitigated |
| B01-I4 | I | Script execution from incident-authored text in the UI (CWE-79). | No `dangerouslySetInnerHTML`, `innerHTML`, `insertAdjacentHTML`, `eval` or `srcdoc` in `apps/web/src`; clipboard HTML parsed into an inert `<template>` with active elements rejected (`packages/grid-adapter/src/clipboardCodec.ts:292`); evidence links must be same-origin handle paths; no HTML-rendering dependency. The preview iframe is B04-E1. | AC-049 maps to no test. Script-bearing input is tested in `CommittedSourcesPanel.test.tsx`, `DeploymentAuditPanel.test.tsx`, `clipboardCodec.test.ts` and the audit e2e specs, not for Timeline notes, tags or workbook cells. | mitigated |
| B01-I5 | I | Credentials retained in browser storage. | No localStorage or IndexedDB; login password held 300 s at most (`authenticationModel.ts:499`). Core 04 §1.1. | `App.auth.test.tsx`, `accountAuthenticationLifecycle.node.test.ts` (not reviewed). | mitigated |
| B01-D1 | D | Memory exhaustion with large JSON bodies, including unauthenticated ones. | Per-route limits only where an owner added one. | None found. | gap |
| B01-D2 | D | Slow-body and idle-connection exhaustion. | `ReadHeaderTimeout` only. | None found. | gap |
| B01-D3 | D | Unauthenticated starvation of the shared credential budget. | Global bound of two active and eight queued workflows with a 2 s wait (REQ-04-166); slot taken before the account lookup to avoid an existence oracle; app published on `127.0.0.1` only. No per-source fairness. | `TestPasswordWorkflowCapacityCancellationAndLifetime`, `TestPasswordWorkflowQueueDeadline`, `TestLoginCapacityAdmissionDoesNotDiscloseAccountExistence_Unit`. | partial |
| B01-D4 | D | Unlimited sockets per session. | 32 KiB frames, 10 s first-message timeout, heartbeat. | `TestIncidentSocketHeartbeatIdleExpiry_Unit`. | gap |
| B01-E1 | E | Wildcard or credentialed CORS. | No `Access-Control-*` header is emitted. | None: no test checks production routes for CORS headers. | partial |

### 5.2 B02: enterprise IdP

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B02-S1 | S | Forged ID token or assertion, login CSRF through the IdP, open redirect. | OIDC PKCE S256, state, nonce and a browser-binding cookie; issuer and audience checks; RS256, PS256 and ES256 only; discovered endpoints must equal configured ones. SAML checks InResponseTo, Destination, Recipient, audience and expiry. `return_to` must be relative. Core 04 §1.2. | `TestProductionOIDCVerifierNegativeReasonCodes`, `TestProductionSAMLVerifierNegativeReasonCodes`, `TestEnterpriseAuthProviderOIDC_Integration`, `TestEnterpriseSAMLACS_Integration`. | mitigated |
| B02-T1 | T | The deterministic test verifier reaching production. | Selectable only through a Go `ModuleOverrides` entry that only tests populate (`auth/routes.go:296-316`); neither the production profile (build tag `!cartulary_harness`) nor the harness profile sets overrides; no environment or config key selects it. No import-boundary rule forbids production imports of the test support package. | `TestEnterpriseProtocolOverrideIsOneCompleteUnit_Unit`; `TestServerRunnerRejectsHarnessEnvironmentBeforeConfigLoad` covers harness variables only. | mitigated |
| B02-E1 | E | IdP claims creating users or granting roles. | A provider subject maps only to an existing binding; no just-in-time users or group mapping. | `TestEnterpriseAuthBindingLifecycle_Integration`. | mitigated |
| B02-N1 | S, T, D | SAML XML parsing and signature attacks: wrapping, comments, entities, weak algorithms. | `gosaml2` v0.12.0 and `goxmldsig` v1.6.1, past every advisory known at review time; a streaming pre-scan admits one Response with one Assertion, unique IDs, no directives, at most 50,000 tokens and depth 64 (`enterpriseauth/saml_xml.go`); the signed element is the one consumed; unsigned assertions rejected; RSA-SHA256 only; zero clock skew. Canonicalization algorithms are not restricted. | `TestEnterpriseSAMLStructuralAdmission` (includes a wrapping case), `TestEnterpriseSAMLAlgorithmAdmission`, `TestEnterpriseSAMLClaimAndTrustAdmission`; comment injection untested; govulncheck for later advisories. | mitigated |

### 5.3 B03: authorization and attribution inside the server

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B03-E1 | E | A new or edited incident route omits the incident check (CWE-639). | Per-handler convention; central admission authenticates only. REQ-04-023, REQ-04-127. | `TestEveryBoundPublicOperationIsAdmittedCentrally_Integration` (authentication only); owner matrices such as `incidents/authorization_*_test.go`, `TestEvidenceAuthorizationMatrixAC543_Integration`. | partial |
| B03-E2 | E | A member removed between route check and transaction commits once more. | Route-level `Check`; most stores recheck lifecycle only (`RequireOpenTx`). Revisions, membership, notes, assessments and Network Flow use `CheckTx`. | None found. | partial |
| B03-E3 | E | `deployment_admin` resets a member's credentials and impersonates them. | Resets audited; sessions revoked. No step-up or notice. REQ-04-029, REQ-04-083. | `auth/authorization_integration_test.go` (capability gates only). | partial |
| B03-E4 | E | `deployment_admin` used as an incident bypass. | Capability re-read per request; incident routes require membership; bundle export requires both. REQ-04-028 to 030. | `TestDeploymentAdminAuthorizationRefresh_Integration`. | mitigated |
| B03-E5 | E | Self-escalation or removal of the last administrator. | Membership changes need incident admin under `FOR UPDATE`; deployment-admin changes under an advisory lock with a last-admin guard. | `TestMembershipPatchDeleteAndLastAdmin_Process`, `TestUserPatchAndLastAdminGuard_Integration`. | mitigated |
| B03-E6 | E | Destructive actions by an under-privileged role. | Role gates on rollback, restore, delete, merge and lifecycle, checked in the transaction. | `TestDestructiveCommandAuthorizationTransaction_Integration`, `TestIncidentTimelineMutationsAuthorization_Integration`. | mitigated |
| B03-E7 | E | Client-supplied `record_id` from another incident in a batch. | Targets validated against the route incident before version checks (`timeline/batch_mutation_store.go:315-345`); composite foreign keys; mention trigger. AC-054. | `TestClipboardPasteAndBulkRejectCrossIncidentTargets_Integration`. | mitigated |
| B03-E8 | E | Reading or cancelling another user's jobs. | Policy re-derived on every poll and cancel. | `TestIncidentJobAuthorizationReDerivedAtRequestTime_Unit`, `TestDeploymentJobAuthorizationReDerivedAtRequestTime_Unit`. | mitigated |
| B03-I1 | I | A socket on another instance survives session revocation. | In-process hub; per-message membership check. REQ-04-017 accepts process-local termination. | `TestIncidentSocketRereadsSessionExpiryBeforeRevoking_Integration` (same process). | partial |
| B03-I2 | I | Existence probing and capability guessing. | Hidden incidents return 404; handles are 160-bit, session-bound, short-lived and single-use for download; redemption rechecks current state. | `TestEvidenceHandles_Integration`, `TestEvidenceRouteAdmissionOrder_Integration`, `TestHandleRedemptionRechecksCurrentState_Unit`. | mitigated |
| B03-I3 | I | Cross-incident listing and query. | Visible-incident list joins memberships; the query engine binds the incident. Provider filters spot-checked only. | `TestIncidentWorkbookQueriesAuthorization_Integration`. | mitigated |
| B03-I4 | I | `incident_key_conflict` and `user_not_found` reveal existence. | Required by Core 01. | AC-174. | accepted |
| B03-I5 | I | Locator routes revealing a target's existence or state (REQ-04-170). | Principal, incident membership, schema and body admitted before the target read; absent, deleted, other-incident and wrong-surface targets return zero rows from one query and the same `{"outcome":"unavailable"}` (`workbook/routes_locate.go:57-103`, `querypage/location.go:55-63`); provider errors stay internal errors; cursors use the actor-bound codec. | `TestWorkbookLocatorBoundedWindowAndOrdinaryCursor_Integration`, `TestLocatorValidationPrecedence_Unit`, `TestWorkbookLocatorConsistentReadAndTransactionLifetime_Integration`; unavailable tested only with a random ID; no cross-actor or cross-incident cursor replay test. | mitigated |
| B03-S1 | S | Actor identity taken from the request body. | Principal only from the central authenticator; idempotency keyed by actor. | Route tests above. | mitigated |
| B03-T1 | T | Idempotent replay bypassing the role check. | Role check precedes replay. | `revisions/httpapi` route tests. | mitigated |
| B03-R1 | R | System-originated changes not attributable. | Audit supports `system` and `operator` actors; incident history requires a user actor; evidence workers write no audit. REQ-04-036. | None found. | partial |
| B03-R2 | R | Saved-view and default-preference changes without trace. | `updated_by_user_id` on preferences only. REQ-04-037. | None found. | partial |
| B03-R3 | R | Administrative actions denied. | Same-transaction audit; runtime INSERT and SELECT only; reject trigger. | `TestAdministrativeAuditProjectionStore_Integration`. | mitigated |
| B03-R4 | R | Record mutations denied. | Change set with actor, source, client transaction, request ID and before and after values. REQ-04-037. | Timeline and workbook mutation tests. | mitigated |
| B03-D1 | D | Socket fan-out: two membership queries per delivered message per subscriber, and per inbound frame. | 32-message buffers; slow durable consumers closed and presence dropped. No caching, no inbound rate limit, no socket cap; push revocation already exists. | Slow-subscriber subtest in `hub_test.go`; no cost test. | gap |

### 5.4 B04: hostile content ingress

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B04-D1 | D | Heap exhaustion with one import-session upload. | Fixed after the review (§9): the envelope never buffers a file part; imports spool at most the selected kind's source ceiling to an unnamed file on temporary_work, count the rest, and store an accepted source in 64 KiB chunks; metadata is capped at 256 KiB. | `TestUploadedSourceRetentionIsBounded`, `TestNetworkFlowPublicSourceAdmission`, `TestUploadEnvelopeAcceptsExactMetadataAndFileParts`. | mitigated |
| B04-D2 | D | Discovery amplification from a small workbook. | Fixed after the review (§9): discovery runs in its job, decodes and writes one unit at a time, and fails the job and session on a source error; each session stores its source once; REQ-04-175 bounds the units and total cells one source yields, checked before any unit is decoded. | `TestNetworkFlowPublicSourceAdmission`, `TestXLSXIndexRejectsDynamicNamedRangeAndArchiveAbuse`, `TestXLSXDiscoveryUsesBoundedUsedRange_Integration`, `TestSchemaBootstrap_Integration`, `TestResourceLimits_Unit`. | mitigated |
| B04-D3 | D | XLSX decompression and parse cost. | Member-count cap; central-directory pre-scan of total declared size (2 GiB) and ratio (100); 64 MiB source cap; cell limits after parsing (REQ-04-079). No per-member cap; quadratic merged-cell check; re-parse per region request. | `TestXLSXIndexRejectsDynamicNamedRangeAndArchiveAbuse` (member count only); no imports test for the size or ratio rejections. | partial |
| B04-D4 | D | Oversized clipboard batch parsed before its bound. | 8 MiB check after `io.ReadAll` and a full decode. REQ-04-053. | `TimelineScalarEditor.test.tsx` (browser); `TestSharedTabularIngestParsesMapsAndGroupsBatch` (parser only); no oversized route test. | partial |
| B04-D5 | D | Very wide CSV in generic preview. | 32 MiB source cap only; column ceiling disabled; no row ceiling at approval. REQ-04-079 exempts CSV. About 351 bytes of heap per column (§8.4). | `TestGenericCSVRaggedResourceBudget`, `TestGenericCSVPreviewRetentionBudget` (10,000 columns). | partial |
| B04-D6 | D | Job-slot starvation by one user. | Eight shared slots; no quotas. | None found. | partial |
| B04-D7 | D | Storage exhaustion through pending upload slots. | 512 MiB per slot; 24-hour expiry; spec allows operational controls. | None found. | partial |
| B04-D8 | D | Oversized evidence, bundle bombs, large Network Flow input. | Exact Content-Length plus `MaxBytesReader` on evidence PUT; bundle end-of-directory pre-scan and ratio ceilings; Network Flow column and row ceilings. | `TestArchiveStream_Unit_AllContainersAndRejections`, `TestCompressionRatioBoundaryUsesThresholdComparison_Unit`, `TestNetworkFlowResourceLimitsFixtureComparison`, `TestBlobCreateSizeCeiling_Unit`, `TestPreviewPayloadCeiling_Unit`. | mitigated |
| B04-E1 | E | Active content previewed in the application origin. | MIME-string allowlist on a client-influenced type; HTML and SVG excluded. CWE-434, AC-053. | `TestEvidenceObjectBoundaryAndActiveContent_Integration` (honestly labelled content only). | gap |
| B04-E2 | E | Known-malicious evidence cannot be withheld. | Blob quarantine enforced but unreachable outside tests. An editor can move Evidence from available to received, which blocks handles, and deletion or blob replacement invalidates them; any editor can reverse it. Scanning sidecar optional (REQ-04-048, accepted). | `TestHandleRedeemInvalidatesOnCurrentStateLoss_Integration`. | partial |
| B04-E3 | E | Path traversal through `filename_hint` (CWE-22, CWE-73). | Server-assigned keys (`blobref.go:24-35`); sanitized Content-Disposition. Bidi characters survive. AC-051. | `TestDownloadDispositionFallback_Unit`, `TestSanitizeFilenameRemovesNUL_Unit`. | mitigated |
| B04-E4 | E | Workbook formulas, macros, external links or XXE executed. | Cached values only; external relationships skipped; `vbaProject` never read; Go `encoding/xml` resolves no external entities. | `TestXLSXIndexDiscoversSemanticLocatorsAndFormulaDiagnostics`. | mitigated |
| B04-E5 | E | Bundle entries escaping staging (absolute, `..`, links, devices, duplicates). | `safeBundlePath`; regular files only; duplicates rejected; `rootedfs` no-follow chains. AC-051. | `TestArchiveStream_Unit_AllContainersAndRejections`. | mitigated |
| B04-E6 | E | Authorization skipped on upload, handle or bundle routes. | Role and incident rechecked on upload PUT, handle issue and redeem; bundle import requires `deployment_admin`. | `TestEvidenceHandleIssuanceReportsRegisteredUnavailableReasons`, `TestImportEnvelopeIdempotencyAndImportedIncidentOpen_Integration`. | mitigated |
| B04-S1 | S | Forged, replayed or reused upload target. | Same-origin HMAC token bound to lease, blob, incident, user, session, size and digest; claimed once; 60-minute expiry. | `TestObjectUploadCapabilityOpaqueBindingAndBounds_Unit`, `TestObjectUploadCapabilityRoute_Integration`, `TestExpiredSlotReplay_Integration`. | mitigated |
| B04-S2 | S | Bundle-carried actor identities impersonating local users. | Imported attribution maps to the importing admin; source actors kept as data. | `TestActorExportCombinesNativeAndImportedDescriptorsAndRejectsCollisions_Integration`. | mitigated |
| B04-S3 | S | Clipboard HTML metadata claiming rights. | Inert template; server receives text only. | `TimelineScalarEditor.test.tsx`. | mitigated |
| B04-T1 | T | Aliased XLSX members show different content to Excel and Cartulary. | None. | None found. | partial |
| B04-T2 | T | Stored bytes differ from the declared upload. | Verification job re-hashes the object. Redemption does not re-hash. | `TestObjectUploadAtomicEvidenceCreate_Integration`. | mitigated |
| B04-T3 | T | Modified bundle (CWE-353). | Upload digest re-verified; complete, sorted checksum inventory; signature files fail closed. Checksums are unkeyed. REQ-04-047. | `TestArchiveStream_Unit_AdmittedUploadDigest`, `TestBundleManifestChecksumDeterministic_Unit`. | mitigated |
| B04-T4 | T | Source changes between reads. | Network Flow re-hashes the stream; staged objects verified against their seal. | `TestNetworkFlow_CSVParserEdgeOutcomes_Unit`. | mitigated |
| B04-R1 | R | Upload, import or bundle actions denied. | Lease issuer, job submitter, `created_by_user_id`, bundle actor. | Upload and import integration tests. | mitigated |
| B04-I1 | I | Evidence left in the browser cache. | None. | None found. | partial |

### 5.5 B05: reference packs

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B05-S1 | S | Substituted pack and bootstrap on first install; silent trust addition by config edit. | Root must sign itself, which is not a spoofing control; conflicting roots fail startup; config-added repositories audited as `system`; content needs administrator import and activation. RP-REQ-061 to 063. | `TestCanonicalCoordinatorLeasedJobsAndTerminalReplay_Integration` (system audit); none for an independent fingerprint. | partial |
| B05-S2 | S | A second trusted repository supplies content for another repository's `pack_key`. | Staged import plus explicit activation (RP-REQ-177). | None found. | partial |
| B05-S3 | S | Poisoned upstream data at the producer. | HTTPS, redirect allowlists, source locks; eleven sources unpinned. | Producer command tests. | partial |
| B05-S4 | S | Forged signer. | Ed25519 TUF; every signature from an authorized key; recomputed key IDs; at least three root keys, threshold two. RP-REQ-058, 064 to 067. | `TestOfflineTUFRequiresBothRootThresholdsAndRejectsExtraSignatures_Unit`, RP-AC-013. | mitigated |
| B05-S5 | S | Non-admin import or activation. | `deployment_admin` checked by the family policy and each handler; CSRF. | `TestUploadEnvelopeFailureCreatesNoDurableStateAndAdminIsRequired_Integration`, `TestJobsRequireDeploymentAdminAtPollAndCancelTime_Integration`. | mitigated |
| B05-S6 | S | An incident bundle supplying its own trust. | Destination verifies with its own frozen roots. | `portable_admission_integration_test.go`. | mitigated |
| B05-T1 | T | One stolen file compromises a repository. | Owner-only file mode checked; seeds kept out of public roots. The `Signer` port allows an HSM adapter, but none exists. A thief can also rotate the root and lock the producer out. | `TestPublicationRejectsAuthorityAndOutputMismatch` (private output); none for custody. | partial |
| B05-T2 | T | No recovery from a compromised online key or expiring root. | Runtime supports signed root rotation; producers cannot emit it. | None. | gap |
| B05-T3 | T | Forged root inserted through a compromised runtime role. | Current root checked for its own quorum; restore re-walks the chain. | None. | partial |
| B05-T4 | T | Signer revoked by rotation still usable. | Re-verification against the current root until `trust_valid_until`. | None. | partial |
| B05-T5 | T | Checksum, signature, completeness or expiry failure (CWE-353). | Fail-closed TUF and container checks. AC-052. | `TestOfflineTUFFailsClosedOnTamperingAndExpiry_Unit`, `TestOfflineTUFDescriptorAdmission_Unit`, `contracts/reference-packs/checks.v1.json`. | mitigated |
| B05-T6 | T | Downgrade or replay within a repository. | Sequence rollback and collision checks; metadata rollback checks; rollback activation admin-only and attested. | `TestLiveVerificationIdentityPrecedesContentAndRuntimeChecks_Integration`, RP-AC-016. | mitigated |
| B05-T7 | T | Archive traversal, links, special files or bombs. | Path validation; extension headers rejected; two-pass extraction of an admitted list. | `TestArchiveAdmissionRejectsAttacksAndLimits_Unit`, `TestArchiveRatioUsesCompleteContainerOnceAndHandlesOverflow_Unit`. | mitigated |
| B05-T8 | T | Symlink or rename races in storage roots. | `rootedfs` no-follow chains, identity revalidation, single-link files. | `TestRootedFSDetectsComponentAndRootReplacementRaces_Unit`, `TestOperatorReferencePackClosedTransport_Unit`. | mitigated |
| B05-T9 | T | Change between verification and use. | Members re-hashed on read; revision guards at publication; retained bytes rechecked at activation. | `concurrent_publication_integration_test.go`. | mitigated |
| B05-T10 | T | Changed bootstrap file replaces retained trust. | Only unseen repositories installed; conflicting roots fail startup. | None for the conflict path. | mitigated |
| B05-R1 | R | Import, activation or rollback denied. | Attributed attestations and audit. Local operator imports carry no human identity (RP-REQ-182, accepted). | RP-AC-051, RP-AC-052. | mitigated |
| B05-I1 | I | Enrichment credentials in packs or clients (REQ-04-040). | No credential configuration (`reference_packs` has only `clock_trusted` and `trust_bootstrap_path`); closed schemas; no runtime enrichment client. Offline producers fetch public sources without credentials. | None specific. | mitigated |
| B05-D1 | D | Archive, metadata or root-history bombs. | Limits; one operation per key; admin-only. Untrusted clock refuses work (RP-REQ-075, accepted). | `archive_limit_test.go`, `tuf_limit_test.go`. | mitigated |
| B05-E1 | E | Pack content executed. | Media-type allowlist; closed schemas; runtime never imports producer code. | `content_admission_test.go`. | mitigated |

### 5.6 B06: extensions

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B06-S1 | S | A fake extension profile or route claim. | Profiles compiled in; claims from configuration only; unclaimed families return 404. EXT-REQ-002, REQ-04-143. | `TestNewHandler_KeepsUnclaimedReservedExtensionRootsUnavailable`, `TestBuiltinBindingClosesIdentityAndShape_Unit`. | mitigated |
| B06-T1 | T | Encoded-path bypass of family routing. | Raw and cleaned spellings both matched. | `family_routes_test.go`. | mitigated |
| B06-T2 | T | Swapped staged extension object. | Bound to operation, profile, size and digest; proofs unkeyed. | `finalizer_integration_test.go`. | mitigated |
| B06-E1 | E | Extension code runs with the server's privileges. | No separate extension host. | EXT-REQ-002. | accepted |

### 5.7 B07: render sandbox

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B07-E1 | E | A renderer exploit gains the Node stage's power. | bwrap namespaces with no capabilities and a cleared environment; an allow-by-default inner filter for networking and namespace calls; the app container's seccomp profile and dropped capabilities. Chromium sandbox disabled; same UID as the server; no per-attempt memory or PID limit. | `TestRenderProcessIsolation`, `TestRenderNetworkPolicy`; none for a compromise scenario. | partial |
| B07-E2 | E | Server compromise reaches the user-namespace kernel surface. | Outer seccomp admits only the exact all-private clone mask; kernel checks remain. REQ-04-046c. | `application-seccomp.v1.json` package qualification. | accepted |
| B07-E3 | E | Escape from the inner sandbox. | Irreversible filter: no namespace flags, `unshare`, `setns`, `ptrace`, `userfaultfd` or io_uring; AF_UNIX and TCP only. | `TestRenderNetworkPolicy` subtests. | mitigated |
| B07-E4 | E | Caller selects executables or arguments. | Fixed launcher argv; executables from the installation only. | `TestRenderProcessRejectsInvalidCapabilities`. | mitigated |
| B07-S1 | S | Renderer forges sandbox evidence. | Supervisor observation required separately; protocol bound to request, source, assets and file digests. | `TestRenderNetworkPolicy`, `TestReportingRenderStageRejectsUnboundOutputs`. | mitigated |
| B07-T1 | T | Altered render installation or host library substitution. | Complete-set hashing before and after each render; bundled loader. REQ-04-046c. | `TestRenderInstallationAdmission`, `tools/renderprobe`. | mitigated |
| B07-T2 | T | Hostile output files (links, FIFOs, oversize, active SVG). | `OpenRoot`, no-follow, regular single-link files, size cap; SVG allowlist checked twice. | `TestRenderProcessCancellationAndOutputAdmission`, `TestRenderedSVGClosedOutputBoundary`. | mitigated |
| B07-T3 | T | Markdown, Vue or Mermaid injection from incident text (CWE-79). | Escaping, JSON-quoted headmatter, inert text tokens, declared assets only, strict Mermaid grammar. | `slidev.test.ts`, `mermaid.test.ts`. | mitigated |
| B07-I1 | I | Secrets or network egress from the sandbox. | `--clearenv`; read-only root; private `/dev` and network namespace; loopback-only connect broker; local fonts. REQ-04-046a, 046b. | `TestRenderProcessIsolation`, `TestRenderNetworkPolicy`, `browser-policy.test.ts`. | mitigated |
| B07-I2 | I | Redacted content left behind after a hostile cleanup failure. | Fails closed as `ErrCleanup`; data not removed. | `assertAttemptCleanup` (normal paths). | partial |
| B07-D1 | D | Render attempt exhausts memory, PIDs or the shared tmp root. | Deadlines and output caps only. | `TestReportingStageEnforcesDeclaredLimits`. | partial |
| B07-D2 | D | Runaway processes or protocol floods. | 64 KiB protocol and stderr caps; 768 MiB request cap; process-group kill; parent-death signal. | `TestRenderProcessCancellationAndOutputAdmission`. | mitigated |

### 5.8 B08: release and export egress

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B08-I1 | I | Free text naming an unrecorded party released to an unrelated recipient (REQ-04-046). | Partition propagation and filter; an empty set is allowed everywhere. Recording the other party makes the whole release fail closed. | `TestDisclosurePartitionsAndCuratedSupportRefsFailClosed_Unit` (empty set not covered); existing tests set `public` explicitly. Reproduced in §8. | partial |
| B08-T1 | T | Active PDF content in an approved external release. | `%PDF-` prefix check only. | None for PDF structure. | gap |
| B08-T2 | T | Vue expressions evaluated when a recipient renders `slides.md`. | Braces neutralized only by Cartulary's renderer. | `slidev.test.ts` (in-renderer only). | partial |
| B08-T3 | T | Spreadsheet formula injection through copy (CWE-1236). | Grid range copy prefixes `'`; inspector copy writes raw text. AC-050. | `clipboardCodec.test.ts` (round trip only). | partial |
| B08-T4 | T | Release bytes substituted after approval. | Approval binds output, redaction manifest and recipients; external releases re-rendered and compared. | `TestExternalReleaseApprovalPublishAndStateConflicts_Integration`, `TestRenderBundleExternalReleaseRecordsDeterminismDigest`. | mitigated |
| B08-I2 | I | External release includes working material, raw bytes or unsupported narrative. | Content rules, recipient validation, defaults off, two distinct approvers. REQ-04-045, 046a. For the built-in profile the recipient match is tautological; two-person approval is the real control. | `TestExternalValidationRejectsOpaqueBytesAndWorkingMaterial_Unit`, AC-059. | mitigated |
| B08-I3 | I | Reveal maps exposed. | Separate tables; no read route; retained for recovery. | `TestRenderBundleSeparatesSensitiveRedactionArtifacts`. | mitigated |
| B08-I4 | I | Downloads served to unauthorized users or as active content. | Retained artifacts as attachment with `nosniff` and `no-store`; bundles need membership and `deployment_admin` per request. | Not located. | mitigated |
| B08-R1 | R | Approval without inspection. | None for native releases; a `deployment_admin` can reach the bytes only through an incident-bundle export. No download is specified. | None found. | partial |
| B08-R2 | R | Publish or invalidate actor not durable. | Idempotency record only. | None found. | partial |
| B08-R3 | R | Bundle exfiltration leaves no record. | None. | None found. | partial |

### 5.9 B09: telemetry

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B09-S1 | S | Environment or proxy redirects telemetry egress; collector impersonation. | HTTPS only with explicit port; pinned authority; redirects refused; no proxy; `OTEL_*` cleared during build. | `TestBuildOTLPHTTPURLsRejectsUnsupportedEndpointShapes`, `TestOpenTelemetryEnvironmentBindingParser`, `make otel-conformance`. | mitigated |
| B09-I1 | I | Exporter headers leak; browser configures or exports telemetry. | `secret_ref_v1` headers; redacted diagnostics; no OTel packages in the browser. | `make otel-conformance`, `make build COMPONENT=web`, `contracts/otel/import_boundary.json`. | mitigated |
| B09-I2 | I | A future call site records incident content. | `SafeAttributes` at every current call site; not enforced statically. | `TestSafeAttributesOmitsForbiddenValueFamiliesBeforeRecording`, OTEL-CORPUS-013, OTEL-CORPUS-018. | partial |
| B09-I3 | I | Raw environment value in startup diagnostics. | Integers and decimals pre-checked; booleans not. | None found. | partial |
| B09-I4 | I | Handler panic value in logs. | `net/http` recovery writes the value and stack through the structured logger, unredacted; job workers recover; socket read goroutines do not, so a panic there ends the process. | `TestServeLogsConnectionErrorsAsStructuredRecords` (connection errors only). | partial |
| B09-T1 | T | Conformance evidence points to a missing test. | Evidence rows required to be non-empty only. | `contracts/otel/config_hazard_fixture_matrix.v2.json` cites a file that does not exist. | partial |
| B09-D1 | D | Exporter failure changes product behaviour. | Bounded queues, drop-new logs, retry cutoff. | OTEL-CORPUS-017, `TestPlanRetryEnvelope`. | mitigated |

### 5.10 B10: PostgreSQL

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B10-R1 | R | Silent rewrite or deletion of history and custody. | Code convention only. REQ-04-051 ("attributed append-only history"); Core 02 ("Revisions MUST be append-only in normal operation"). | None for history immutability. | gap |
| B10-R2 | R | Audit rows altered. | Runtime INSERT and SELECT only; reject triggers. Recovery may bypass with `session_replication_role` (REQ-04-153, accepted). | `TestPostgresRolesOwnershipAndPrivileges_Integration`. | mitigated |
| B10-E1 | E | Runtime role runs DDL, truncates or changes identity. | No DDL, TRUNCATE, CREATE or TEMPORARY; `SET ROLE` with identity check per connection. | `TestPostgresRolesOwnershipAndPrivileges_Integration`, `TestPostgresEffectiveRoleMismatchClosesConnection_Integration`, AC-542. | mitigated |
| B10-E2 | E | Restore-verification credentials act on the primary database; production credentials reach the restored copy. | Application distinct-target checks only. REQ-04-153, REQ-04-167. | `make package-inspect CHECK=all`, `TestCanonicalOperatorRestoreVerifyLatest_Process`. Privileges confirmed in §8. | partial |
| B10-E3 | E | Broad extension routine access. | EXECUTE on every pgcrypto and citext routine. | Type privileges only. | partial |
| B10-E4 | E | `SECURITY DEFINER` search-path hijack. | All definer functions pin `search_path`; runtime cannot create in `public`. | Role tests. | mitigated |
| B10-T1 | T | SQL injection. | `sqlshape` and `sqltemplate` closed fragments; one allowlisted `Sprintf` site; static analyzer. | `TestAnalyzeSQL`, `TestClosedSQLFragments`. | mitigated |
| B10-T2 | T | Interception in transit. | TLS 1.3 with `verify-full` and `require_auth=none`; closed DSN grammar. | `TestPostgresCertificateDSNPolicy`. | mitigated |
| B10-S1 | S | Password or environment-driven login spoofing. | Certificate-only logins with null passwords; `hostssl` cert map; `PG*` variables rejected. | `TestPostgresDriverCertificateAuthenticationPolicy`, `TestPostgresPurposeConnectionsEstablishExactIdentity_Integration`. | mitigated |
| B10-D1 | D | Advisory-lock squatting blocks startup, backup or restore. | Certificate-only logins; every purpose login needs the advisory functions, so PUBLIC EXECUTE adds nothing (confirmed in §8). | None found. | partial |
| B10-V1 | T | Role tests drift from the packaged provisioning SQL. | Parallel copies without a parity check. | None found. | partial |

### 5.11 B11: object store

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B11-E1 | E | One admin S3 identity for every process. | None; threat policy asserts least privilege. REQ-04-051. | None examines credential scope. Admin scope confirmed in §8. | gap |
| B11-E2 | E, I, T, D | Credential-free read, write and delete of objects, and minting of S3 admin identities, from a peer container. | Ports not published to the host; under Docker Desktop, container addresses are unreachable from WSL and Windows (§8.5). | Host-publication check only. Confirmed in §8. | gap |
| B11-S1 | S | Endpoint impersonation or credential-chain confusion. | Static credentials; fixed endpoint and authority; configured CA; redirects refused. | `TestS3CryptographicPolicy`, `TestObjectStoreAdapterContractHardening`. | mitigated |
| B11-S2 | S | Restore-verification bucket credentials not distinct. | None; package forces the same endpoint. | Smoke uses equal keys. | partial |
| B11-I1 | I | Raw keys, buckets or presigned URLs reach browsers. | Same-origin tokens; presigning only in the startup probe; S3 not published; single CORS origin. | `TestPublicEvidenceResponsesDoNotLeakObjectStoreIdentifiers`. | mitigated |
| B11-T1 | T | Object or key tampering. | Canonical key grammar; SHA-256 upload checksums; digest verification. | `contracts/object-store/release-threat-policy.v1.json` storage-ref controls. | mitigated |

### 5.12 B12: container and host

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B12-T1 | T, D | Compromised app destroys backups and blocks start. | Authenticated envelopes prevent forgery only. | None found. | gap |
| B12-T2 | T | App rewrites its own image binaries. | Container recreated on package start. | None. | partial |
| B12-E1 | E | Operator containers and host units run unhardened. | Hardening applies to `app` only. | `package-platform.mjs` (app only). | partial |
| B12-E2 | E | App container privilege. | `cap_drop: [ALL]`, `no-new-privileges`, shipped seccomp profile, non-root user. REQ-04-046c. | Package qualification. | mitigated |
| B12-I1 | I | Plaintext incident data on unencrypted roots (CWE-312). | Backups sealed; other roots operator-provided. AC-055. | None. | partial |
| B12-I2 | I | Secrets visible in process environment. | Renderer gets an empty environment; `secret_ref_v1` supports `kind=env` only (REQ-04-111). | None. | partial |
| B12-I3 | I | Internal services exposed on the host. | Only `127.0.0.1:8080` published. | None: no release check asserts the published ports; the SeaweedFS evidence test only deny-lists SeaweedFS ports in fixtures. | partial |

### 5.13 B13: operator plane

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B13-S1 | S | Network caller drives backup or restore. | No listener; authority is OS execution rights plus secrets. REQ-04-106, REQ-04-151. | `TestPublicRouteAbsenceStaticInventory_Unit`, AC-402 (six literal prefixes only). | accepted |
| B13-T1 | T | Tampered or substituted backup restored. | Envelope v3 with per-artifact keys and bound associated data; sealed manifests; database digest cross-check; exact backup-set confirmation. | `TestEncryptedBackupStorageFailsClosedWithWrongKey_Unit`, `TestStreamingBackupArtifactEnvelopeFailsClosedAndBoundsMemory_Unit`, `TestCanonicalOperatorRestoreBundle_Process`, AC-400, AC-538, AC-601. | mitigated |
| B13-T2 | T | Restore into the wrong database. | Distinct targets; pristine check; target marker; serving lease. | `TestRecoveryRestoreInterruptionAndCompletionReplay_Process`, `TestTargetServingAdmissionCancelsOnLeaseLoss_Integration`. | mitigated |
| B13-T3 | T | `migrate up` over existing data. | Pristine-state inspection. | `TestCryptoAdmissionRejectsRetainedState_Integration`. | mitigated |
| B13-R1 | R | Recovery operation denied. | Encrypted journal and audit summary; generic operator actor. | `TestRecoveryEvidenceCompletionIsTypedEncryptedAndAtomic_Integration`. | partial |
| B13-R2 | R | Migration or object-store init denied. | Goose ledger; optional migration evidence capture. | `operator_migration_evidence_integration_test.go`. | partial |
| B13-I1 | I | Backup read without the key. | Sealed artifacts; key excluded from bundles. Plaintext digest beside the journal ciphertext. | AC-538. | partial |
| B13-I2 | I | Failed restore-verification copy left readable. | Due path resets the target; failed targets kept by design. The runtime login can connect to the verification database (confirmed in §8). | None found. | partial |
| B13-I3 | I | Operator output leaks detail. | Closed code and reason vocabulary. | `TestOperatorRecoveryFailureKindsMapExhaustivelyToClosedWirePairs`, `TestOperatorObjectStoreInitCommand_U_RedactsFailure`, AC-428, AC-536. | mitigated |
| B13-E1 | E | Concurrent destructive work. | Process and serving leases, package lock, migration lock; recovery lock unmonitored; migrate does not check the server is stopped. | `TestPostgresApplicationProcessLease_Integration`, `TestPostgresServingLeaseSharedExclusive_Integration`. | partial |

### 5.14 B14: configuration, secrets and keys

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B14-S1 | S, E | First-admin takeover with the shipped password. | Fixed after the review (§9): the example password `replace-me` fails provisioning, so an unedited install fails closed. MFA forced; 12-character minimum; app published on loopback. | `TestBootstrapManifestValidation_Unit`, `TestFirstAdminBootstrap_Integration`. | mitigated |
| B14-I1 | I | Fixture or shared master key in production. | Length check only; Revisions ring rejects its fixture. | `TestMasterKeyAdmissionAndHKDFPurposes` (length only). | gap |
| B14-I2 | I | Offline guessing of an unchanged initial password from the stored manifest digest. | Required by REQ-02-246. | None. | partial |
| B14-I3 | I | Raw database error text in bootstrap diagnostics. | None. | None found. | partial |
| B14-E1 | E | No overlap rotation for Auth and Recovery keys. | Recovery journal entries carry a key fingerprint and fail on mismatch; no ring or key ID for either key. REQ-04-165 is silent. | None. | gap |
| B14-R1 | R | Unattributed configuration and key-ring changes. | AC-401 verification-basis digest (no keys, `.env` or actor); trust-bootstrap additions audited as `system`; Recovery key fingerprint detects a change. | None found. | gap |
| B14-T1 | T | Config or manifest replaced through a link or loose mode. | Bounded no-follow reads for manifests (`securefile`); main config via `os.ReadFile`. | `TestConfigDiscovery_Unit`. | partial |
| B14-T2 | T | Sealed-value tampering or key-purpose confusion. | Per-message HKDF salt and key; AES-256-GCM; length-prefixed info; bound record, subject and purpose. | `TestKeyAdmissionAndDomainSeparation`, `TestSealingBoundsAndAdversarialInputs`, `TestAuthSecretEnvelopeRecordAndPurposeBinding`, `contracts/cryptography/vectors.v1.json`, AC-652. | mitigated |
| B14-E2 | E | Startup with weak or unknown configuration. | Unknown keys rejected; exact 32-byte keys; purpose registry; `.env` placeholders rejected. Core 04 §12.6. | `TestConfigDiscovery_Unit`, `TestMasterKeyAdmissionAndHKDFPurposes`. | mitigated |
| B14-E3 | E | Unqualified crypto module or weak randomness. | Execution admission in all three binaries; no `math/rand`. | `TestExecutionIdentityMatrix`, `TestExecutionActualIdentity`, AC-651. | mitigated |
| B14-E4 | E | Bootstrap replayed or raced. | Marker and audit in one transaction; unique constraints; exclusive process lease; no-follow bounded read. No lost-admin recovery (REQ-04-090, accepted). | `TestBootstrapFailures_Integration`, `TestBootstrapSkipAndRecovery_Integration`, `TestBootstrapManifestValidation_Unit`. | mitigated |
| B14-E5 | E | Runtime re-arms bootstrap by deleting its marker. | None; arbitrary runtime SQL could grant admin anyway. | None. | partial |

### 5.15 B15: release supply chain and build profiles

| ID | STRIDE | Threat | Control | Verification hook | Status |
| --- | --- | --- | --- | --- | --- |
| B15-T1 | T | Altered release archive or image. | `release-verify.sh` checks hashes, modes, membership, image IDs and platform before every operation; images pinned by digest; literal `.env` parsing. Authenticity rests on the delivery channel. | `package-common.sh` verification before operations. | partial |
| B15-E1 | E | Harness routes or hooks enabled in production (REQ-04-109). | `cartulary_harness` build tag; production rejects harness environment variables; module-boundary rule; separately named harness binary. | `TestServerRunnerRejectsHarnessEnvironmentBeforeConfigLoad`, `TestNewTestRouteGuardRequiresHarnessOwnedRuntime`, AC-413. | mitigated |

## 6. Coverage against REQ-04-051 and AC-048

| Required scope | Entries |
| --- | --- |
| Analyst sessions, provider identities, explicit system actors | B01-S1 to S9, B02-S1, B03-R1, B03-S1 |
| Object-store upload and download capabilities, direct-upload scope | B04-S1, B03-I2, B11-I1 |
| SeaweedFS endpoint identity, admin surfaces, anonymous access, wildcard credentials and CORS | B11-S1, B11-E1, B11-E2, B11-I1, B01-E1 |
| Reverse-proxy trust boundary | B01-S9 |
| Incident records and revisions | B03-E1 to E8, B03-R4, B10-R1, B10-T1 |
| Evidence blobs and previews | B04-E1 to E6, B04-T2, B04-I1, B03-I2 |
| Object metadata drift, overwrite and delete | B04-T2, B11-T1, B11-E2 |
| Backup manifests, artifacts and restore-verification extracts | B13-T1, B13-T2, B13-I1, B13-I2, B12-T1 |
| Reference packs and import bundles | B05 (all), B04-T3, B04-E5, B04-S2 |
| Snapshots, exports and generated presentations | B07 (all), B08 (all) |
| Evidence lifecycle actions and attach finalization | B04-R1, B04-E2, B03-R1 |
| Migration copy and validation events | B13-T3, B13-R2 |
| Secrets, portable runtime roots and flyaway encryption | B12-I1, B12-I2, B14-I1, B14-E1 |
| Oversized evidence, archive bombs, pathological imports | B04-D1 to D8, B05-D1 |
| Expensive report or preview jobs | B04-D6, B07-D1, B07-D2 |
| Object-store listing, storage exhaustion, range reads, probe cleanup | B04-D7, B11-E2; range behaviour accepted (REQ-01-463) |
| Destructive operations and role gates | B03-E5, B03-E6, B13-E1 |
| Job-worker storage access and least-privilege credentials | B11-E1, B12-E1, B10-E1 |
| Default-service confusion | B11-S1 |
| Telemetry endpoints, headers, source snapshots, constants, redaction, browser non-export, failure invariance | B09 (all) |
| Telemetry test hooks and environment autoconfiguration | B09-S1, B15-E1 |

Gaps against the minimum scope: "immutable change sets" (B10-R1), "least-privilege worker credentials" and "no wildcard bucket credentials for product runtime" (B11-E1), "no admin API exposure" (B11-E2), "attributed deployment-config changes" (B14-R1). Telemetry source snapshots, generated constants and golden corpora were not reread beyond confirming the `make otel-conformance` hooks exist.

## 7. Accepted residual risks

These residuals are stated by adopted specifications. They are recorded here so later reviews do not reopen them without a specification change.

| Residual | Source |
| --- | --- |
| The scanning sidecar is optional; none is shipped. | REQ-04-048 |
| Active content stays download-only; there is no isolated analysis path. | REQ-04-053 CWE-434 |
| XLSX ceilings apply after parsing; CSV is exempt from the column ceiling. | REQ-04-079 |
| Downloads may ignore Range requests. | REQ-01-463 |
| Bundle signing is unsupported; any signature fails closed. | Incident Portability |
| Incident-key and user-existence responses reveal existence to authorized callers. | Core 01, AC-174 |
| Membership-loss socket termination is process-local. | REQ-04-017 |
| Idle expiry may lag by up to one minute. | REQ-04-011 |
| `mfa_required` reveals that the password was correct. | Core 01 Table 3.3.2-C |
| The recovery role may bypass immutability triggers. | REQ-04-153 |
| Operator CLI authority is possession of execution rights and secrets; local pack imports carry no human identity. | REQ-04-106, REQ-04-151, RP-REQ-182 |
| No recovery when the last administrator is lost. | REQ-04-090 |
| Pack signatures authenticate the publisher, not the facts; clock trust is an operator assertion. | RP-REQ-275, RP-REQ-075 |
| Extensions run in-process with no separate host. | EXT-REQ-002 |
| The server process may construct user namespaces for the renderer. | REQ-04-046c |
| Secrets reach processes through environment references only. | REQ-04-111 |

## 8. Confirmation results (2026-12-08)

The first pass left four findings resting on upstream defaults or an unproven code path. Each was checked as follows. No product test, harness row or checkout file was involved.

### 8.1 PostgreSQL privileges (B10-E2, B10-D1, B13-I2)

**Setup.** The pinned `postgres` image (digest `d3e1620b…`, PostgreSQL 18.6) was initialized with the packaged `postgres-provision.sh` and `postgres-provision.sql`. A second database was then created and provisioned the way `deploy/mvp/scripts/package-verification.sh` creates the restore-verification database. The probe used local trust authentication in place of the packaged certificate HBA. The packaged HBA admits the same logins to every database (`hostssl all … all cert`), so the privilege results carry over.

| Check | Result |
| --- | --- |
| `has_database_privilege` on `cartulary` | All three purpose logins: CONNECT yes, TEMPORARY no. |
| `has_database_privilege` on `postgres` | All three: CONNECT and TEMPORARY yes (`datacl` is the PostgreSQL default). The runtime login connected and created a temporary table. |
| `has_database_privilege` on `template1` | All three: CONNECT yes. |
| `has_database_privilege` on the restore-verification database | All three: CONNECT yes, because the same script grants it to every purpose login. |
| `has_function_privilege` on `pg_advisory_lock`, `pg_try_advisory_lock`, `pg_advisory_xact_lock` | Runtime and recovery logins: EXECUTE yes. |

**Outcome.**

- B10-E2 is confirmed in both directions. The restore-verification certificate is a production migration or recovery credential (ident map), and the production runtime credential reaches the restored copy.
- B13-I2 is confirmed: a failed verification copy is reachable by the runtime login.
- B10-D1 is confirmed as stated but is not actionable as first proposed. Every purpose login needs the advisory-lock functions, so revoking PUBLIC EXECUTE would change nothing. It stays low and reduces to certificate custody.

### 8.2 SeaweedFS identity and internal listeners (B11-E1, B11-E2)

**Setup.** The pinned `chrislusf/seaweedfs` image (digest `4e61d15f…`, version 4.48) was started with the packaged `seaweed-entrypoint.sh` and the exact `docker-compose.yml` command flags, a throwaway TLS certificate and throwaway `AWS_*` credentials, on a dedicated network. Separate peer containers on that network ran the probes.

| Probe from a peer container | Result |
| --- | --- |
| SeaweedFS startup log | "Added admin identity from AWS environment variables" and "Registered IAM gRPC service on filer (unauthenticated; set jwt.filer_signing.key in security.toml to require admin Bearer token)". |
| S3 with the environment key: create two buckets, put an object, delete a bucket | 200, 200, 200, 204. |
| S3 with a wrong secret; anonymous S3 read | 403, 403. S3 signatures are enforced. |
| Master `GET :9333/dir/status`, volume `GET :8080/status`, no credentials | 200, 200. |
| Filer `GET :8888/buckets/`, no credentials | 200; lists the buckets. |
| Filer `GET` of an object written through S3, no credentials | 200; returns the object bytes. |
| Filer `PUT` of a new object, no credentials; then S3 `GET` with the environment key | 201; the planted object is served by S3. |
| Filer `DELETE` of an object, no credentials; then S3 `GET` | 204; then 404. |
| `weed shell` against the master: `s3.configure … -actions=Admin -apply`; then S3 `ListBuckets` with the new key | Identity created; 200 with the bucket list. |

**Outcome.**

- B11-E1 is confirmed: the environment identity is an administrator.
- B11-E2 is confirmed and wider than first stated. Any container on the Compose network can read, write and delete evidence objects through the filer without credentials, and can mint a new S3 administrator through the filer's unauthenticated IAM service. Per-purpose identities alone would not close it. The fix needs SeaweedFS's `security.toml` JWT signing for filer and volume, the filer IAM key, and an internal network that exposes only the S3 port to application containers.

### 8.3 Unlinked free text in external releases (B08-I1)

**Setup.** A static trace of the reporting module was followed by a throwaway test in package `internal/modules/reporting`, applied with `go test -overlay` so that no file was added to the checkout. The test built a snapshot with a recorded Party A and a timeline event whose `raw_activity_text` named Party B, with no partitions or support references. It then ran an external release to `party:A` through `RedactExportModel` and through the built-in template path.

| Variant | Result |
| --- | --- |
| Party B not recorded in the snapshot | Both paths succeeded. The released model contains the Party B text with disclosure partitions `[]`. |
| Party B recorded as a Party | Both paths refused the whole release with `redaction_manifest_invalid: disclosure_partition_unresolved`, because Party B's own fields carry `party:B`. |

**Path.** Only Party, Host and Identity subjects receive partitions (`subject_disclosure.go:57-77`). Timeline and evidence text keeps an empty set unless a relationship, tag, mention or support link adds one (`reference_disclosure.go`). `fieldDisclosureAllowed` treats an empty set as allowed (`redaction.go:1563-1570`). `ValidateRedactionResult`, retained-model validation and approval never compare a field's partitions with the recipients. Notes, communication logs, handoffs, status reviews, lessons, tasks and decisions are not exposed: they are working material, which external releases drop or reject.

**Outcome.** B08-I1 is confirmed and stays medium. A recipient receives any timeline or evidence free text that concerns a party not recorded in the snapshot, truncated to 120 characters per field. This conflicts with Reporting NLSpec Table 12-C, under which content without an adequate disclosure derivation "remains unresolved", and with REQ-04-046. The probe test can serve as the negative test, written inside an already-catalogued test such as `testSubjectAssignmentPermissions`. Its expected result would be `disclosure_partition_unresolved` or a dropped field.

### 8.4 Second pass: entries not yet reread or still inferred

**Setup.** Three read-only reviewers reread each entry below against the working tree, and their main claims were then spot-checked in the cited code. Two probes ran outside the checkout: a throwaway Go test applied with `go test -overlay`, and a throwaway container on a dedicated Docker network (§8.5), removed afterwards.

| Entry | Before | Result | After |
| --- | --- | --- | --- |
| B01-D3 | Medium, partial | Holds. The bound of two active and eight queued workflows is what REQ-04-166 requires; the slot is taken before the account lookup on purpose. | Medium (§8.6) |
| B01-I4 | Mitigated, inferred | Holds for text rendering. One inert `template.innerHTML` exists in the clipboard codec. AC-049 maps to no test, and Timeline notes, tags and cells have no script-bearing test. | Mitigated |
| B01-T4 | Mitigated, inferred | Holds. The manifest and its pin ship in the same binary, so provenance rests on B15. | Mitigated |
| B02-T1 | Mitigated, inferred | Holds and is stronger: even the harness profile never selects the verifier. The cited test checks harness variables, not the verifier. | Mitigated |
| B02-N1 | Not assessed | Libraries are past every known advisory; wrapping, DTD, unsigned and weak-algorithm cases are tested. Canonicalization algorithms are not restricted, and comment injection is untested. | Mitigated, low residual |
| B03-D1 | Not assessed | Two uncached membership queries per delivered message per subscriber, and per inbound frame; no rate limit or socket cap. | Medium, gap |
| REQ-04-170 | Not assessed | Admission precedes the target read, and every unavailable case shares one query and one response. Deleted, other-incident and wrong-surface targets are untested. | New B03-I5, mitigated |
| B04-D3 | Medium, partial | Partly wrong: a central-directory pre-scan does cap total declared size and ratio. Members are still read whole, the merged-cell check is quadratic and region requests re-parse. | Medium, text corrected |
| B04-D4 | Medium, partial | Holds. A plain 8 MiB body cap would reject valid escaped input, so the fix needs a streaming bound. | Medium |
| B04-D5 | Medium, partial | Holds and is worse; measured below. | High (§8.6) |
| B04-E2 | Medium, partial | The quarantine claim holds, but evidence can be withheld through its lifecycle state, reversibly. | Low (§8.6) |
| B05-T1 | Medium, partial | Holds; a thief can also rotate the root. The NLSpec permits single-file custody. | Medium |
| B05-S1 | Medium, partial | Holds; a self-signed root is not a spoofing control. A config-added repository still needs an administrator to activate content. | Medium |
| B05-I1 | Mitigated, inferred | Holds for the runtime; offline producers fetch public data without credentials. | Mitigated |
| B07-E1 | Medium, partial | Holds. The inner filter allows by default and the sandbox runs as the server's UID; the app container adds a seccomp layer the first pass missed. | Medium |
| B08-R1 | Medium, partial | Holds; a `deployment_admin` can reach the bytes only through a bundle export. Specification gap. | Medium |
| B09-I4 | Low, partial, inferred | Holds. A panic in a socket read goroutine also ends the process. | Low |
| B14-E1 | Medium, gap | Holds for Auth. Recovery has a key fingerprint but no ring. | Medium |
| B14-R1 | Medium, gap | Holds; trust-bootstrap additions are audited as `system` only. | Medium |

**CSV preview measurement (B04-D5).** The throwaway test passed a header-only CSV of commas to `analyzeGenericCSV` and read the Go heap statistics around the call.

| Header columns | Source size | Retained heap | Allocated |
| --- | --- | --- | --- |
| 262,144 | 256 KiB | 87.9 MiB | 118.6 MiB |
| 1,048,576 | 1 MiB | 351.4 MiB | 470.9 MiB |
| 2,097,152 | 2 MiB | 702.4 MiB | 937.0 MiB |

About 351 bytes stay on the heap per column, linearly. At the default `max_csv_source_bytes` of 32 MiB, one such file would hold about 11 GiB and allocate about 15 GiB in a single preview request, before JSON encoding. The full-size case was extrapolated, not run.

### 8.5 Container address reachability

**Setup.** The supported package runs on Docker Desktop's WSL2 backend (`deploy/mvp/README.md`); the probe host ran Docker Desktop 29.9.3. The Compose file declares no networks, so every service shares one default bridge, and only the app publishes a port, on `127.0.0.1`. A SeaweedFS 4.48 master from the pinned image was started on a dedicated network with no published ports.

| Client | Result |
| --- | --- |
| Inside the container | 200 |
| WSL distribution, `curl` | Timeout |
| Windows host, `curl.exe` | Timeout |
| Peer container on the same network | 200 |
| Container on another Docker network | Timeout |
| Container with `--network host` (the Docker Desktop VM) | 200; this needs Docker API access, which already controls every container |

**Outcome.** Under the supported profile, SeaweedFS's open listeners are reachable only from containers on the Compose network, not from the host, Windows or the LAN. The renderer cannot reach them either, because bwrap gives it its own network namespace. Native Linux Docker routes bridge addresses from the host, so a native install would widen B11-E2 to local host processes; the package does not support native Linux.

### 8.6 Rating decisions

- **B11-E2 stays medium.** It was put forward for high after §8.2. The scale keeps high for threats an ordinary user or an unauthenticated network client can reach, and §8.5 shows only a process inside the Compose network can. The precondition is a compromised app, operator or database container. Its impact beyond B11-E1 is reach and persistence: containers that hold no S3 key gain full access, and a minted identity survives rotating the environment key.
- **B04-D5 rises to high.** An editor's upload and any member's preview request reach it, and one request exhausts the memory of a service that has no memory limit and does not restart. This matches B04-D1 and B04-D2.
- **B04-E2 falls to low.** Evidence can be withheld through its lifecycle state; what is missing is a blob-level quarantine that an editor cannot undo.
- **B01-D3 stays medium.** An unauthenticated client can block every login, which reads as high on the scale. It stays medium because the package publishes the app only on `127.0.0.1`, existing sessions keep working, capacity returns about 2 s after the flood ends, and REQ-04-166 mandates the global bound. A deployment that exposes the listener through a proxy without rate limits would make it high.
- **B03-D1 enters at medium.** The cost is estimated, not measured. With B01-D4's missing socket cap, one viewer can multiply the query load on the shared 32-connection pool; a load measurement could justify high.

## 9. Limits and next steps

**Still unconfirmed.** No §5 entry is still marked inferred. Two results rest on estimates: B03-D1's query cost was read from the code, not measured, and B04-D5 was measured up to 2 MiB and extrapolated to 32 MiB. The client's behaviour after a failed evidence preview (REQ-04-170, third paragraph) was not checked.

**Not assessed.** Nothing from the first pass remains. Native Linux hosts, which route container addresses from the host, are outside the package's supported profile and were not tested.

**Suggested remediation groups.** Each group can be planned as its own slice. Items marked "spec" need a specification decision first, made as a labelled proposed block.

1. HTTP edge: global and per-route body ceilings (B01-D1, B04-D4); server timeouts and connection caps (B01-D2, B01-D4); security headers and `no-store` (B01-I1, B01-I2, B04-I1); `__Host-` cookies; Content-Type and Origin checks on public auth POSTs (B01-S2); constant-time CSRF comparison (B01-T1); server-generated request IDs (B01-R2); a streaming bound on `clipboard_text` (B04-D4); a per-session socket cap, an inbound frame rate limit and no per-message membership queries on socket delivery (B01-D4, B03-D1).
2. Authentication abuse: per-account backoff and TOTP lock (B01-S1, B01-D3); last-accepted TOTP step (B01-S3); equal-cost login failure (B01-S4); failure audit (B01-R1); step-up and notice for admin credential resets (B03-E3, spec).
3. Import bounds: a per-member XLSX size cap; CSV column and approval row ceilings (spec); duplicate member rejection (B04-D3 to D5, B04-T1). The per-session unit and cell caps were adopted as REQ-04-175 and enforced (B04-D2). B04-D5 is high, but REQ-04-079 exempts CSV from column ceilings, so a ceiling that rejects the file needs a proposed spec block first. A preview that bounds what it retains without rejecting the file may not.
4. Evidence isolation: byte-derived content types during verification; `nosniff` and CSP sandbox on redemption; a sandboxed preview iframe; an audited quarantine command (B04-E1, B04-E2).
5. Database integrity: append-only classes and reject triggers for history and custody (B10-R1); per-database HBA lines, separate restore-verification logins, and CONNECT on the verification database for verification logins only (B10-E2, B13-I2); CONNECT and TEMPORARY revoked from PUBLIC on `postgres` and `template1`; a provisioning parity check (B10-V1); narrowed extension grants (B10-E3).
6. Object store: `security.toml` JWT signing for filer and volume and a key for the filer IAM service; an internal network exposing only S3 to application containers; per-purpose S3 identities; release evidence that probes the internal listeners from the app network and rejects an admin identity for the runtime (B11-E1, B11-E2, B11-S2).
7. Package: per-process root roles so the app neither validates nor mounts backups (B12-T1); root-owned binaries and read-only root filesystems; app-level hardening on operator containers (B12-T2, B12-E1); bootstrap manifest mounted only for bootstrap and a forced first password change (B14-I2, spec).
8. Keys: fixture-key rejection; Auth and Recovery keys distinct; Recovery purpose registered; key rings with identifiers for both master keys (B14-I1, B14-E1, spec).
9. Pack trust: producer root and online-key rotation; split key custody; an independent root fingerprint at first install; `pack_key` namespaces bound to a repository (B05-T2, B05-T1, B05-S1, B05-S2).
10. Reporting: server-side PDF structure validation (B08-T1); empty partitions treated as unresolved in external scope, with the §8.3 negative test (B08-I1); approver retrieval of release bytes (B08-R1); actors on publish, invalidate and bundle download (B08-R2, B08-R3); per-attempt render resource caps (B07-D1).
11. Telemetry hook hygiene: fix the missing `config_otel_test.go` reference in the contract and resolve every cited test in the conformance tool; the same path appears in adopted Core 04 §4.4 lines and needs a proposed amendment (B09-T1, spec). Add a static `SafeAttributes` check and a fixed boolean diagnostic (B09-I2, B09-I3).

**Threat-model contract (2026-12-08).** REQ-04-049 asks for a maintained project-local threat model, and AC-048 asks each entry to carry a control and a verification hook. Because checks may not read `docs/`, the register now lives in `contracts/security/threat-model.v1.json`, under the schema `tools/schemas/cartulary.security_threat_model.v1.schema.json`. From here on the contract is the maintained threat model, and this document is the record of its first review.

- Each entry carries its boundary, STRIDE classes, threat, controls, status, requirement references and, when open, a severity.
- A hook names an active test-catalog row and, optionally, the tests or titles that row selects.
- The JSON shape check (`make source-check CHECK=schema`) validates the contract against its schema and resolves every hook against the catalog. A mitigated entry needs a control and a hook, an open entry needs a severity, and an accepted entry names the requirement that accepts it.
- Seeding resolved 208 hooks. It found no test for two controls the review had marked mitigated, B01-E1 and B12-I3; both are now partial and low.
- 50 entries had no hook at seeding: 32 partial, 17 gaps and B06-E1, which is accepted. After the fixes below, 48 remain (B04-D1 and B04-D2 gained hooks).
- REQ-04-050 still depends on people: the contract must be updated before a release that changes the surfaces it lists, and the check cannot tell when that is due.

**Fixes after the review (2026-12-08).** Three of the four high findings are fixed, and the contract marks each mitigated with hooks. B04-D2 was first reduced to a medium partial and closed once its spec block was adopted. The contract now holds 91 mitigated, 59 partial, 20 gap and 4 accepted entries, with 217 hooks.

- **B04-D1.** `httpapi` no longer has a parser that buffers the file part. `ParseStreamingUploadEnvelope` is the only one; it caps the metadata part and hands the file part to a receiver the route owns. The import-session receiver reads the leading bytes, which select CSV or XLSX as before. It keeps the source only up to that kind's ceiling plus one byte, and counts the rest without keeping it. The size rejection stays after the role check (REQ-01-473), and `requested_byte_size` is still exact. The metadata cap of 256 KiB reuses the incident-route JSON ceiling of REQ-01-166b, because no requirement names one for this route. On 2026-12-08 the maintainer raised the CSV ceiling to 512 MiB so that a 400,000-row flow export fits, and asked for uploads to stream. The receiver now writes the source to an unnamed private file on temporary_work as it hashes it, so a request holds no source in memory; the file disappears when the request ends or the process exits. Migration 37 (authorized for this change) stores the bytes in 64 KiB rows of `import_session_source_chunks`, which the request fills with one COPY from that file and every reader reads one chunk at a time. Concurrent uploads now multiply the per-request bound on temporary_work disk instead of memory, and the HTTP edge still has no body timeout or connection cap (B01-D2, B01-D4).
- **B14-S1.** The example manifest's `initial_password` is now `replace-me`, which `local_password_provision_v1` rejects for length, so an unedited installation fails at the private bootstrap gate instead of creating an administrator with a published password. No new runtime rule was needed. A unit test fails if the shipped example ever becomes a usable manifest. The package and operational-recovery smokes now generate a random password for each run instead of copying the example, and the reference-pack scenarios read it from the manifest. The deploy README says so.
- **B04-D2.** Discovery moved from the upload request into the `import.discovery_v1` job that REQ-01-473 already named. The request keeps the envelope, role and byte-ceiling checks and stores the session with its source; the job reads that source, then decodes and writes one unit at a time in the transaction that completes it, so it holds the rows of one unit rather than every unit. A workbook that breaks a row, column, cell or archive limit, or cannot be read, is admitted and then fails its job with `import_source_rejected` or `import_source_unsupported`, as AC-324 already allowed. The session becomes `failed` with that error as its blocking diagnostic and keeps no units. Migration 36 (authorized for this fix) stores each session's source once in `import_session_sources`; a unit's `import_source_streams` row is now only the capability that binds its reference to the session and unit, so every existing binding check is unchanged. Recovery covers the new table, and the source inventory reads each session source in bounded chunks instead of loading every copy into memory. The count was then bounded: the maintainer adopted both units of REQ-04-175 in Core 04 §12.3.1 the same day. `limits.imports.max_units_per_session` (default 1000) and `limits.imports.max_discovered_cells_per_session` (default 5000000) bound what discovery of one source creates. The job checks both against the located ranges, in discovery order, before it decodes any unit, and fails the job and session with `import_units_exceeded` or `import_discovered_cells_exceeded`.
