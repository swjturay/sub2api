# Development Journal

## CPR metadata before Responses overload (2026-12-01)

Keep `response.metadata`, `codex.response.metadata`, and `codex.rate_limits`
in the bounded Responses HTTP/SSE prelude so a following overload can trigger
one backup CPR attempt before model output. A successful stream still delivers
the original metadata in order. An output delta closes the retry window.

## CPR Responses stream overload failover (2026-11-30)

On the three Responses HTTP/SSE routes, detect known overload events in the
native CPR relay before the first client-visible event. Use the existing
scheduler for one backup CPR attempt. Exclude explicit continuation and
compaction requests. Keep the existing session binding until the backup
reports response.completed, then update it conditionally. CPR code and
configuration stay as deployed.

## Selective KLNO improvements (2026-11-30)

Save OpenAI image size tiers on CPR creation and when bulk editing CPR
accounts. Bound the translated Anthropic prelude with the existing
first-output stage and retain account failover before client output.

Show CPR quota age at read time, the last successful read, and the latest
query attempt and error. Add management-only refresh, reset-credit lookup
and confirmed redemption. Reuse the redemption UUID after an ambiguous
response and preserve the CCE credential-health and cooldown rules.

Record OpenAI first-frame latency, first-answer latency, and explicitly
reported reasoning tokens through nullable usage columns. The usage table
and Ops dashboard display post-first-frame TPS separately from full-request
TPS. Keep the existing first-token timer and billing counters.


## CCE production probes use the current public origin (2026-11-28)

The cutover preflight for release 37 found that the packaged engine still probed
the retired Sub2API hostname. Production serves the Backend and Insights paths
on `ai.2ray.wang`. Use that origin for all public probes and run the existing
checks before applying the Backend patch. Dry runs exercise the same checks.
Keep the existing rollout order, observation window, and rollback behavior.
The previous release bundle embeds its own engine and also needs a corrected
engine when preparing an operations-host rollback artifact.

## Upstream v0.2.26 integration (2026-11-28)

Merge the official v0.2.26 tag (9494105c7) into cce-deploy. Its previous
v0.2.23 import recorded the upstream changes as a single-parent commit, so use
the official v0.2.23 tree (5af9afb58) as the three-way content baseline. Set
the runtime VERSION to 0.2.26 because the new upstream tag still contains
0.2.25 in that file.

Keep the Insights call lifecycle ahead of request-body limit checks and apply
the upstream route-specific limits and conflicting-field check within that
chain. Preserve CPR raw relay responses, quota refresh, and model previews.
Keep request-scoped header variables out of the shared Codex model manifest
cache and include reported identity in the existing WebSocket pool key.
Preserve the Insights UI and CCE/CodeArts release tooling. This merge does not
change the database migrations.

The OAuth tool-search regression checks the existing `python_tool` alias for
both declarations and replay. The new image SSE regression exercises the
direct response handler while the deployed image route continues to use
Responses.

Validation: the core frontend passed 3,326 tests and Insights passed 127 tests.
Both frontends passed type checking, lint, and production builds. All 26 CCE and
CodeArts helper tests passed, as did `make test-unit` and an embedded Linux/amd64
backend build.

## CodeArts v0.2.21 preparation packaging fixes (2026-11-12)

Predeployment review found that the CodeArts source preparation omitted the
portable Python ZIP staged by the GitHub release workflow. Add a checksum-pinned,
size-bounded download using the Windows bootstrap's version/asset/hash metadata;
preserve a verified cache and never replace it with a corrupt download. Stage it
before either image is built so the existing same-site Windows setup fallback
remains available. No application or account behavior changes.

Align the CodeArts bounded release gate with the unit target's fresh-process
heap measurement. All request-path tests and the original heap assertion still
run; only that measurement receives its own process. The initial preparation
build was stopped for replacement, and the corrected source will be pinned for
a new build. No production deployment was started.

Validation: runtime-staging regression tests cover verified download/cache,
checksum rejection, invalid asset metadata and size limits. CCE/CodeArts helper
tests (10 CCE and 5 CodeArts), Python compilation and shell syntax checks pass.

The first staging attempt also exposed the executor's older Python: its
`Path.unlink` does not accept `missing_ok`. Use compatible cleanup and run the
download through curl with both transfer and parent-process deadlines. Prefer
the checksum-verified Huawei mirror with python.org fallback; both must match
the bootstrap's existing official SHA-256. A timeout/fallback regression keeps
the transfer bounded. The failure occurred before any production deployment.

## Upstream v0.2.21 integration (2026-11-12)

Merge the official v0.2.21 release (194 upstream commits since v0.2.19) into
the current cce-deploy head, retaining all subsequent CCE/CodeArts and Insights
work. Correct the tagged VERSION file from 0.2.20 to 0.2.21.

Resolve ingress-memory accounting against CPR's retained compressed wire
representation, scoped quota reads against credential snapshots and shared
management-only caches, and new cache-write TTL columns against the fork's
observation storage. Keep Insights send/final timestamps, CPR turn settlement,
Codex legacy-auth defaults, local setup and shared-ai OpenCode providers.
Retain upstream and fork regression cases at the new integration boundaries.

Security validation found GO-2026-6859 in upstream's Go 1.27.3 toolchain.
Raise the module, default backend/CodeArts images and CI version checks to
the fixed Go 1.27.4 together, preserving the release gate and controllers.
The unit target also isolates the existing heap-bound assertion in a fresh
process, matching the CCE gate without changing its limit. New native Codex
Images tests honor the fork's existing disabled endpoint gate.

Source, compatibility decisions, migrations and validation are tracked in
`docs/tasks/upstream-v0.2.21-merge.md`. This task only synchronizes source;
production resources and release images are outside its scope.

Validation: Go 1.27.4 full unit target, lint, vulnerability scan, native build
and embedded Linux/amd64 cross-build pass; frontend CI gate/build, Insights and
CCE/CodeArts helpers pass as detailed in the task record. An isolated local
PostgreSQL 16.15 database applies all 308 migrations and passes 74 selected SQL
integration tests / 206 pass records. GitHub accepts the source push but rejects
CI dispatch with HTTP 422 `Actions has been disabled for this repository`, even
though its permissions API reports enabled; cloud CI is not reported as passed.

## Insights cost summary regression fix (2026-11-05)

- Fixed a production `internal error` in the new cost `summary` view. The
  summary response intentionally removes account rows but retained a non-empty
  pagination slice (`start=0,end=1`), causing a `slice bounds out of range`
  panic before JSON serialization.
- Added PostgreSQL integration coverage for both `summary` and `details` cost
  views; the regression test failed on the buggy boundary and passes after the
  fix.
- Fixed a second cost-page loading issue where the deferred details observer
  ran before the conditional details section mounted, leaving account and
  department data permanently disabled. The deferred-load hook now reruns when
  the section becomes active and has a regression test for that mount sequence.

## Insights secondary pages progressive loading and cost mutation UX (2026-11-05)

- Deferred personal usage/error logs until the log region approaches the
  viewport (with an idle fallback), so today, heatmap and historical summary
  requests are not blocked by paginated detail data.
- Split gateway loading into request-quality-first and secondary user,
  retention and model-preference requests. The existing combined API remains
  available for compatibility.
- Added cost dashboard `summary` and `details` views. Summary/trend and filter
  dimensions render first; department flows and the account-month table load
  when their lower-page region approaches the viewport.
- Cost month save/stop mutations now return normalized mutation metadata. The
  editor closes and patches the visible account row immediately after a
  successful write; summary/detail refreshes run in the background and retain
  stale-data retry behavior on failure. Existing last-write-wins semantics are
  intentionally unchanged.

Validation: Insights ESLint, TypeScript, production build and 28 files / 117
tests passed. Backend Insights, handler and route tests passed and `go build
./...` passed. The pre-existing frontend single-chunk size warning remains.
No production deployment or data mutation occurred.

## Insights progressive loading and query reduction (2026-11-04)

- Replaced the Insights bootstrap dependency on the full 24-hour model analytics
  endpoint with a lightweight read-only model-options endpoint. Authorized
  analytics viewers fetch options and dimensions concurrently without loading
  duplicate catalog data; the full model catalog remains backward compatible.
- Added a department overview endpoint for first useful paint. Closed platform
  days read `insights_user_model_daily`, the current platform day reads raw
  usage, and the default unfiltered overview avoids the per-row call-fact
  LATERAL join. The existing complete department response remains available and
  now also uses daily rollups for closed days plus raw usage for the current day.
- Split the department UI into overview/trend first and secondary model,
  Pareto, member-ranking and performance analysis afterward. Secondary failure
  no longer blocks the first useful department content.
- Replaced the model catalog's serial per-model trend queries with one batched
  trend aggregation. Added user/role-scoped, bounded 60-second client caching,
  in-flight refresh coalescing, request cancellation on filter changes, and
  refresh scheduling from the previous request's completion. Route changes no
  longer revalidate `/auth/me`; timed, foreground and authorization-failure
  checks remain.

Validation: Insights ESLint, TypeScript, production build and 28 files / 115
tests passed. Backend handler, Insights and route tests passed; both Insights
PostgreSQL integration suites passed against an isolated PostgreSQL instance;
`go build ./...` passed. The production build still reports the pre-existing
single-chunk size warning. No production deployment or data mutation occurred.

## Adopt selected klno improvements (2026-10-30)

From `KlN-4096/sub2api:klno`, adopt only the safe CCE-scoped pieces. Preserve
OAuth non-stream response shape when ChatGPT returns SSE without Content-Type;
keep the caller's original `stream=false` decision while forcing upstream
transport streaming and add a regression for passthrough and legacy OAuth paths.

Add CPR connection discovery at the admin boundary. Discovery is read-only and
uses sanitized, bounded CPR Admin API responses. Saving a CPR account now
idempotently reuses or creates a single-account CPR group and a group-scoped
client key; an existing admin key is reused only when the configured admin
address is unchanged. Manual Client Key input remains accepted as a fallback.
The frontend exposes connect/discover/select and no longer requires operators
to create the client key manually.

Add CI concurrency cancellation for branch-local runs, unit-runner validation,
and a scheduled/manual upstream release check. The sync workflow performs a
non-publishing merge check by default; only an explicit `publish=true` input
pushes a clean tested merge to cce-deploy. No gateway-pool, turn-state recovery,
raw recording, or new database migration is included.

Validation: targeted OAuth/CPR tests, backend unit compile, frontend typecheck,
ESLint, and the existing account modal suite passed. Production was not changed.

## Upstream v0.2.19 intake (2026-10-30)

Merge official v0.2.19 `dece26153621959ccd7635814f4b2d08304e681a`
into cce-deploy `fe0858821300143dc98cfcbd72b1f2415750657e`, including 71
upstream commits. Preserve all cce-deploy-only CPR relay, credential health,
quota/accounting and Codex wire behavior; Insights source/access/statistics;
CCE image release tooling; local setup scripts; and their tests/docs/workflows.
The upstream release removes those fork-owned files, so the merge explicitly
restores them rather than accepting deletion.

Adopt scoped admin API keys, GPT-6.1 Terra, Gemini same-account retry settings,
new Gemini model catalogs and mapped model lists, per-image OpenAI/Composite
billing, Grok model-catalog diagnostics, model-list singleflight, DeepSeek and
Antigravity compatibility fixes, pagination hardening, and current dependency
updates. Preserve the malformed Antigravity diagnostic hook while taking the
upstream terminal-error detection. Set runtime VERSION to 0.2.19; the release
tag still stores 0.2.18.

Add migrations 247 (scoped admin API keys) and 248 (group image-count billing).
Existing migration bytes remain unchanged. Verify the full source CI, Insights
CI and Security Scan on the resulting cce-deploy commit before any image build
or deployment. This is source integration only; production is unchanged.
The release's frontend audit surfaced four new advisories: lock
`decode-uri-component` at 0.5.1, and record time-bounded exceptions for the
unpatched Vue I18n 9 stack because locale messages are repository-controlled and
never supplied to iframe srcdoc. Existing SheetJS exceptions remain unchanged.

## Upstream v0.2.18 intake (2026-10-24)

Merge official v0.2.18 `ac1b8f1271be0d674fa6f074403c1410f30a3a81`
into cce-deploy `768b8ecf893ea8aaf8a0dbcbab07b83e2c0c78b9`, including
45 upstream commits. Preserve CPR raw relay, received-usage accounting,
cancellation, management-only quota/credential checks, Insights permissions
and statistics, client setup, and independent CCE release automation.

Combine the upstream Chat/Responses compatibility usage submission with the
fork's explicit statistical timestamp. Interrupted streams retain their failure
outcome, and disconnected results with billable usage finalize as cancelled,
including Gemini's newly billable disconnect path. Handler regressions verify
one settlement, the final outcome, and identical usage/client-call timestamps.
A scheduler regression exercises actual in-process cache hits for CPR plan/model
policy and immediate invalidation on quarantine and explicit recovery.

Adopt upstream's paired TUI-to-CLI outbound identity normalization, including
removing the TUI trailer from the canonical CLI UA. Retain missing-originator
normalization, account/ForceCodex precedence, and the separate CPR transport.
Align the old canonical-UA builder assertion with the new CLI format; the first
full service test run caught its stale requirement for a TUI-style trailer.
Keep Go 1.27.3 and the fixed follow-redirects 1.16.1 override, while accepting
upstream DOMPurify 3.4.17. Set VERSION to 0.2.18; the release tag stores 0.2.17.

All 302 existing SQL migrations remain byte-identical. New migration 246 enables
Gemini/Antigravity image generation for existing groups; composite groups need
an explicitly enabled image switch. This is source integration only. See
[the intake report](tasks/upstream-v0.2.18-merge.md).

## Upstream v0.2.17 intake (2026-10-21)

Merge official v0.2.17 `060d0160417782cd962a0c7f460f6cd4565d4916`
into cce-deploy `87676430f40713cbe7fddbd46426fc4b84a288f3`, including
48 upstream commits. Preserve the CPR credential quarantine repair, native
relay and measured accounting, Insights access, and local setup features.

Keep Insights date validation alongside the new minimum-output-token setting.
Both WS forwarding paths still project the configured timezone before request
normalization removes message metadata, while passing the gateway config into
the new normalization entry point. Adopt upstream's inline account filters;
replace the obsolete compact-panel tests with a CPR selection regression and
include it in critical CI.

Extend GPT-5.5 retirement regressions across CPR support, account projection,
and mixed OAuth/CPR catalogs. Retirement applies to direct ChatGPT credentials;
CPR model availability remains governed by its existing mapping/provider rules.
The full backend suite exposed a stale Lite compaction fixture that expected a
retry to retired GPT-5.5. Exercise the original instruction-preservation checks
with GPT-5.4 and require no retry to GPT-5.5 across HTTP and both SSE paths.
Keep production retirement behavior unchanged and cover CPR scheduler and
compact-fallback decisions separately.
All 302 SQL migrations and Go module dependency versions are unchanged. Set VERSION to
0.2.17 because the upstream tag still stores 0.2.16. Source integration only;
see [the intake report](tasks/upstream-v0.2.17-merge.md).

The exact-source security scan found GO-2026-6809 in Go 1.27.2 and two
follow-redirects advisories. Update the Go toolchain, all compiler image defaults
and CI assertions to 1.27.3, and pin follow-redirects 1.16.1 with the locked
frontend override. Preserve the existing audit-exception policy without adding
waivers. Update the development guide to the actual Go/lint versions.

## CPR credential quarantine (2026-10-15)

Stop routing to a CPR binding after management confirms its credential is
invalid or its upstream account is disabled. The production failure was a
revoked OAuth token reported to Sub2API as no_available_provider; the native
relay only failed over and never synchronized credential health. Share the
check across HTTP/SSE/WS and a periodic management-only scan. Preserve manual
suspension and concurrent recovery with a conditional write plus atomic outbox.
See [the repair record](tasks/cpr-credential-health-fix.md).

## Manual CCE source validation (2026-10-13)

Allow manual dispatch of CI, Insights CI and Security Scan with unchanged jobs
and permissions. GitHub paused this fork's workflows with a usage-scale notice;
the maintainer re-enabled them before the v0.2.16 deployment. Explicit dispatch
lets operators validate a branch head whose original push did not run, without
creating an empty commit or weakening the release image's exact-source CI gate.
Document the recovery commands in the CCE release README. Runtime code remains
identical to `c35f17db2c830e01346c1b609356ebaa80dba32f`.

## Upstream v0.2.16 intake (2026-10-13)

Merge the official v0.2.16 tag `01842576b3d5c1e2545b5a99ad555d36e28ed306`
into cce-deploy `f5e50c18e21da5ac53c2ccfbea62d495cfc7a8c6`, bringing in
79 upstream commits. Include Gemini explicit cache management and storage
billing, Vertex/API-key support, Claude Haiku 5.5, group translations,
model-scoped temporary scheduling rules, and protocol/UI fixes.

Resolve the AccountUsageCell conflict by retaining the shared CPR/OpenAI usage
predicate alongside the new Gemini third-party/Vertex predicates. Preserve
Insights recording on cached inference; cache management remains outside
inference success/latency metrics, with middleware regression coverage.
Regenerated Wire matches the merge, including Insights and cache-service
construction/shutdown. All 298 existing SQL migrations remain byte-identical;
the four new upstream migrations have distinct full filenames.

Correct the runtime VERSION to 0.2.16 in a follow-up commit because the release
tag still contains 0.2.15. Push that correction separately from the upstream
merge to give CI a push without upstream's skip-CI version housekeeping.
See [the intake report](tasks/upstream-v0.2.16-merge.md) for validation and
upgrade boundaries. This is source integration only.

## Upstream v0.2.15 intake (2026-10-13)

Merge the official v0.2.15 tag `f2669c8cf62555cd92389b3f55920e9e6e7c6ff2`
into cce-deploy `9a1800821fb8cc4e1c4d39a3a6dcb21e2647c837`, bringing in
145 upstream commits. Adopt the shared platform/provider catalogs, Cline and
Command Code, current-group WebSocket pricing, protocol fixes, UI race fixes,
Go 1.27.2 and golangci-lint 2.14.0. Correct the runtime VERSION to 0.2.15;
the upstream tag still contains 0.2.14.

Keep direct OAuth/setup-token and CPR local token estimates alongside the new
profile-driven provider routing. Preserve Insights imports and statistics,
CPR account types and filters, and all CCE client setup features. Retain the
fork's complete lint diagnostics. Extend generated client configuration tests
to the two new platforms and include CPR in the upstream compact-filter test.

All 297 previously committed SQL migrations remain byte-identical. The new
upstream platform-constraint migration has a distinct full filename from the
existing Insights migration with the same numeric prefix. CCE release tooling,
Insights source, read-access rules and the Python setup helper are unchanged.
See [the intake report](tasks/upstream-v0.2.15-merge.md) for validation and
upgrade boundaries. This is source integration only.

## Insights read access without system administration (2026-10-08)

Use the existing user attribute tables for a protected `insights_access`
select value. Migration 244 seeds its definition without changing `users` or
granting existing users access; conflicting definitions stop migration.
Administrator-managed user values grant read access to department, gateway
and cost data together. Preserve the existing display, personal-data scope
and admin-only cost mutations.

Expose effective access through `/auth/me`, adapt React routes and bootstrap,
and hide editing for viewers. Recheck permissions independently of chart
refresh and on foregrounding. Protect the attribute from generic definition
changes and DingTalk synchronization; persist grants before role downgrades.
See [the implementation record](tasks/insights-read-access.md) for validation.

## Local setup system Python compatibility (2026-10-08)

Lower the Unix/Windows bootstrap minimum from Python 3.11 to 3.8. Preserve
full TOML validation using the unmodified, checksum-pinned Tomli 2.2.1 pure
Python wheel served beside the helper. Python 3.11+ retains stdlib tomllib;
JSON-only clients do not download the wheel. Remove the helper's remaining
3.9-only string API. No pip install or global Python/configuration change is
needed to run the setup tool.

Bound Unix downloads and the copied bootstrap command with connection/request
timeouts. Display runtime selection and download progress, reuse executable
symlinked portable Python, and clean temporary helpers and partial files after
both successful and failed execution. Authentication-mode behavior is unchanged.

Exercise the actual piped bootstrap with real Python and isolated fixture
downloads, including malformed TOML preservation and corrupt parser rejection.
Add CI coverage on Python 3.8, 3.9 and 3.11. See the
[setup README](../frontend/public/scripts/README.md) for dependency provenance
and validation. This is a source fix; a new application release is required
before the public one-click command serves it.

## Upstream v0.2.14 intake (2026-10-07)

Merge upstream/main `3f1a2ea0a760730e3bc528105c00b4ee4f23e469` into
cce-deploy based on `24eca2f43d63d382660aeaea1f6bf3428c152827`. The eight
upstream commits include fresh-install admin credential hardening, EasyPay
callback/return-URL fixes, remote Codex catalog discovery and frontend dependency
and audit-policy updates. VERSION is 0.2.14. All 296 SQL migrations remain
byte-identical; Go dependencies, CPR transport/billing, Insights and CCE release
workflows are unchanged.

Resolve the four UseKeyModal conflict regions by adding remote-mode
`api_key_model_discovery` to the existing single features table in every Codex
configuration. Preserve CCE remote compaction, image generation, goals, standalone
web search, inline API-key headers, WS selection, OS defaults and OpenCode
provider names. Keep native Grok CLI settings separate. Local-file catalogs,
including the oversized-catalog fallback, omit remote discovery.

Expand generated-configuration regressions across routed providers, Windows and
Unix, HTTP/WS, legacy/API-key authentication and remote/file modes. The original
feature-preservation checks remain and now also verify discovery-table scope.
The full frontend run also exposed stale pre-existing five-platform auth-default
fixtures; include TypeSafe in their expected platform set and verify that its
configured quotas survive normalization and sanitization, without changing
production quota logic.
Validation and upgrade boundaries are recorded in
[the intake report](tasks/upstream-v0.2.14-merge.md). Source merge only; no image
release or production operation is part of this task.

## Upstream v0.2.13 intake (2026-10-03)

Merge upstream/main `b8dece9000c68815a5b867ca5a1e6f236e173905` onto the
latest cce-deploy `88c23e57030f2eb07e233e615ffc616897f1c529`, including 40
upstream commits after the previous intake. Resolve account validation by
retaining both CPR platform restrictions and TypeSafe API-key-only behavior.
Preserve CCE Codex defaults and automatic OS selection; TypeSafe uses its native
System One example without the local Codex installer. Keep both TypeSafe and
CPR in frontend account types and set VERSION to 0.2.13.

Wire the new System One route into Insights, carrying one explicit statistical
time into both terminal call facts and usage billing. Add regression coverage
for mixed account validation, native client instructions, transport recognition
and identical call/usage timestamps. Include UseKeyModal in critical frontend CI.
All 294 existing SQL migrations remain byte-identical; the two new upstream
migrations use distinct full filenames and require no renumbering.

Source integration only. Validation and migration details are in
[the intake report](tasks/upstream-v0.2.13-merge.md).

## Upstream v0.2.11 intake (2026-09-30)

Merge the official v0.2.11 tag (96f4c115c9749078f90cbf210a01d39baf3f53b6)
into cce-deploy, including the intervening v0.2.10 changes. Preserve the CPR
quota retry repair in a preceding independent commit (d7685f2c7). Retain CCE
Insights wiring, client setup and inline credentials, OS selection, shared-ai
OpenCode providers, native CPR forwarding, cancellation and measured billing.
Integrate upstream remote/local Codex model catalogs and new model metadata;
set the runtime VERSION file to 0.2.11 (the upstream tag still contains 0.2.10).

The upstream balance reservation adds a billing-task reference to the existing
CCE usage task wrappers, including mandatory fallback. Added regressions verify
that CPR failure capture preserves the reservation across all three HTTP/SSE
protocols and that cancellation does not release it before queued billing ends.
Regenerated Wire agrees with the resolved file, including Insights and the new
Claude reset service. No schema migration or production configuration changes.

See [the intake report](tasks/upstream-v0.2.11-merge.md) for conflict decisions,
validation and new default settings that matter at deployment.

## CPR exhausted-binding retry and cooldown (2026-09-30)

Fix the inherited direct OAuth 120-second retry/deferred-cooldown policy on CPR
without changing the common retry loop or configured counts. Structured quota
failures stop same-account retry and extend the existing rate-limit field and
runtime scheduling block. Ordinary concurrent CPR 429s also use the existing
atomic IfLater write, so they cannot erase a longer known quota reset.

Reuse the received-usage observer for HTTP/SSE and WS failure facts. Query the
exact management binding only when response reset evidence is missing, with a
two-second budget, singleflight and five-second success/error cache. Accept only
confirmed main quota exhaustion or account rate-limited state, preserving the
configured fallback and excluding model/key/capacity errors. Forward stream
failure frames before querying, retain measured usage and cancel upstream on
disconnect. Also cover images/alpha-search error paths without a relay capture.
No CPR kernel, schema, background reconciliation or production change.

Source correction to the earlier diagnosis: deployed CPR 3.18.2 (e30aad4)
preserves usage_limit_reached for selection-time quota exhaustion; capacity and
key-budget errors are separate. Its detail endpoint reads a stored snapshot,
and reset expiry does not guarantee quota_exhausted recovery. Account pause and
release statements in earlier entries describe those observation times only.

Validation and remaining environment limits are recorded in
[the repair task](tasks/cpr-quota-retry-fix.md).

## CPR quota refresh failures (2026-09-30)

Production account 40 lacked its CPR management key. The quota API swallowed
that configuration error, stamped the query time as fresh, and created zero
quota bars while attaching local accounting statistics. Preserve actual quota
freshness and missing windows, return sanitized admin error codes/messages,
and display the warning alongside cached values and the refresh button. A
failed refresh must not clear an account's recoverable error. The missing key
was repaired through the admin API after validating the exact bound account;
the account remains manually paused. Both displayed windows now match CPR.

The real failure reproduced before the patch, as did the backend regression
and two UI tests. Targeted CPR/account-usage tests and all 56 account usage
component tests pass; frontend production build and changed-file lint pass.
No billing, generation transport, retry policy or database migration changes.

Separate log diagnosis found 416 CPR routing rejections with `not_sent` from
14:18 to 14:58 CST. One converted request retried 230 times in 120 seconds
despite logging a limit of 3: CPR inherits the direct OAuth transient-429
deadline, which intentionally overrides the pool count and delays cooldown.
CPR quota failures are masked as generic capacity errors on this path. This
is inappropriate for an exhausted one-to-one binding. Recommended follow-up:
apply the configured retry count to CPR, switch bindings promptly and use
confirmed quota/reset information for cooldown. Keep direct OAuth policy and
no-replay-after-output/cancellation rules. Retry policy is unchanged here.

## CPR publication and database-test isolation (2026-09-30)

Published the native-relay implementation as `fb61caa11` on `cce-deploy`.
Deployment assessment found baseline CI `36652265720` failed two dashboard
integration assertions because the observation round-trip test retained two
records in the shared database. Keep its real batch-insert path and assertions,
but clean up its usage and owned fixtures at test exit. Include CPR completeness
in the real PostgreSQL JSONB round trip. Also remove an unused donor raw-switch
constant reported by exact-source lint; the API-key exclusion test keeps the
literal legacy key. No runtime behavior changes. Production deployment is still
pending exact-source CI, the release image,
additive migration preflight, and real CPR cancellation/accounting verification.

## CPR native relay and observed usage (2026-09-30)

Targeted intake from KLNO d75d6b87 onto CCE 6335c8a2, following the confirmed
[task scope](tasks/cpr-integration.md) and [cancellation ADR](adr/0002-cpr-cancellation-and-observed-usage.md). CPR native Responses now uses dedicated HTTP/SSE and WS relays; Chat/Messages
retain conversion, mappings and full history. Both CPR count endpoints estimate
locally. No CPR kernel changes, production switch or API-key raw switch.

Received usage survives downstream write failures, nil-result error paths and
client cancellation. Complete/partial/unknown evidence is stored in existing
admin-only observation JSONB. Independent attempt billing keys prevent failover
dedup collisions; Cyber uses one captured bill and preserves its risk event.
User/account execution leases stop releasing before CPR teardown; normal WS
close is cancelled, not an upstream error. Per-turn image policy, Insights,
passive provenance and existing mapping remain active. CPR inference headers
do not update quota snapshots or fabricate public route observations.

Validation: final `go test -tags=unit -p 2 ./...` and `go build -p 2 ./...` passed;
117 targeted top-level backend tests and 36 frontend table/i18n tests passed.
Frontend production build, final typecheck, changed-file ESLint, root repository
validation and diff checks passed. Local/remote state and live-validation limits
are recorded in the task report. The user subsequently authorized publication
to `cce-deploy` and a deployment-readiness assessment; production is unchanged.


## OAuth local token counting (2026-09-30)

OAuth and OpenAI setup-token accounts now estimate both Responses input_tokens
and Anthropic count_tokens locally before credential retrieval or refresh.
Model mapping, Anthropic conversion, tiktoken estimation and minimum fallback
are reused. Logs mark direct estimates with reason=oauth_local and upstream
status zero. API-key policy and CPR's distinct native/Anthropic paths stay as-is.

Production read-only evidence motivated this optimization: the retained ingress
window (2026-09-29 19:24 through 2026-09-30 08:37 +08:00) contained 28 Claude Code
count requests and no Responses input_tokens requests. In the shorter retained
application window, 11 OAuth requests received upstream 401 before local fallback
(0.55–5.78 seconds); 15 CPR requests returned upstream 405. This patch avoids the
OAuth round trip; it does not address CPR 405 or alter inference usage/billing.

Regression coverage exercises both endpoints for OAuth/setup-token accounts
without credentials, malformed input, zero transport calls and no account error
or temporary-unschedulable mutations; API-key and CPR transport boundaries remain
covered. Changes are local and have not been deployed.

Validation: full service and handler suites passed with
`go test -p 2 -tags=unit ./internal/service ./internal/handler -count=1`
(206.488s / 39.404s); `go build -p 2 ./...`, the operations repository validator
and diff whitespace checks passed. Local HEADs match remote main/cce-deploy;
existing unrelated working-tree changes were preserved. No commit or push.

## Codex protocol fidelity and passive observations (2026-09-29)

Selected intake from KLNO d75d6b8 onto CCE 6f23460, preserving the earlier proxy,
OAuth exchange-cookie isolation and Lite/compression changes:

- Preserve native `call_*` IDs and align existing turn metadata model values
  after mapping, in HTTP normal/passthrough bodies/headers and WS final frames.
  Preserve CCE ASCII handling, unknown metadata and reasoning selection.
- Relay safety hints through Responses and Chat/Anthropic bridges; persist
  presence separately from parsed enabled values. Native WS coverage remains
  explicitly unknown; WS-to-HTTP carries actual HTTP observations.
- Replace donor raw-cookie/shared-jar route logging with immutable per-attempt
  account-scoped HMAC digests. Separate sent and received values; only a bounded
  unverified gateway hint is decoded. No Cookie replay or routing-policy change.
- Add nullable JSONB migration 243 and adapt single/batch inserts, scan and
  admin-only DTO. Admin usage has an optional expandable observation column,
  including migration of existing column preferences.
- Review caught and fixed bridge observation/header omissions and Lite's second
  pass reverting finalized metadata. Regression tests cover these compositions.

OAuth local token estimation is intentionally unchanged. It is a count-endpoint
compatibility optimization, not inference acceleration or billing accuracy.
The research report in the operations repository records the value assessment.

Validation: `go test -p 2 -tags=unit ./...` passed; after review fixes, the full
service package passed again (198 seconds), followed by `go build -p 2 ./...`.
SQL mock roundtrip covers NULL/HTTP/WS observations, single insert shape and
batch argument wiring; admin-only JSON exposure and concurrent snapshot
regressions passed. Frontend table/view/i18n suites passed (49 tests), as did
typecheck, changed-file ESLint and production build. Existing bundle-size and
Browserslist-age warnings remain. The root operations validator and whitespace
checks passed. Standards review has no remaining blocker; Spec review's three
findings were fixed and re-reviewed successfully.

The real PostgreSQL integration test was compiled but explicitly skipped by
the harness because Docker remains unavailable, even after attempting to start
Docker Desktop. Migration 243 and database roundtrips still require execution
before release; local Go lint is unavailable. No production deployment,
commit, push, Cookie replay or Guardian injection is included.

## Selective KLNO reliability intake (2026-09-29)

Compared CCE `6f23460cff9ef2aff144a11654457b842c01c286` with KLNO
`d75d6b870697e6380f9f81765b73c0f36a9ea4f9`. The user selected three changes:

- Refresh-token import fails before network access on proxy lookup errors or
  missing proxy objects.
- OpenAI token exchange/refresh disables cookie storage and replay while keeping
  pooled connections. Cookie policy separates cache entries. Browser and Codex
  management-plane factories retain their existing behavior.
- Lite payload edits retain valid zstd encoding, length and replay bytes. Native
  Lite requests omit synthesized instructions only within the existing device
  profile and unchanged-model boundary. All three compact fallback paths restore
  missing instructions; explicit client instructions remain authoritative.

Adapted selected code and Lite regressions from KLNO, without taking its raw
relay, turn-state, cookie replay, Guardian, token-estimation or database changes.
Added proxy nil/error tests, a two-account cookie replay test, and real HTTP
captures for compressed builders and native OAuth/setup-token Lite requests.

Validation: targeted regressions passed, followed by `go test -tags=unit ./...`
and `go build ./...`. Additional HTTP capture tests for native OAuth/setup-token
Lite requests passed after review. The operations repository validator and
whitespace checks passed. Local Go lint is unavailable; container-backed
integration and exact-source CI remain release gates. No commit, push, image
publication or production deployment is part of this intake.

## Insights release validation correction (2026-09-29)

The release CI caught unchecked type assertions in the department bucket regression helper. Added explicit response/bucket type checks with test failures and helper attribution, preserving the existing regression coverage and production behavior. The release remains gated on all exact-source CI checks; no lint rules were weakened.

## Model plaza annotation refinements (2026-09-29)

- Replaced routing-platform presentation with manufacturer classification across filters, counts, cards, lists, details and comparison. Gemini contains only Gemini families, Claude appears under Anthropic, and OpenCode's DeepSeek entries appear under DeepSeek. Backend identities, distinct routing entries and their measured values are preserved; no aliases or performance averages are merged. Gemini uses the existing Gemini star mark in blue.
- Expanded capability filtering from three to nine options using declared input/output modalities and an explicit 128K-token context threshold. Removed the requested sidebar explanation, price-count summary and global performance note.
- Fixed catalog/comparison performance to 24 hours. Moved the independent 24-hour/7-day control into model details, with fresh default selection on reopening, request cancellation, no stale values under a new period and in-place error retry. Detail subtab changes preserve its selected window.

Validation: Insights lint, 26 test files / 104 tests and TypeScript/production build passed. Regressions cover manufacturer separation, inferred capability boundaries, independent detail windows, late responses, retry and closing pending requests. Browser preview confirms Gemini-only results, combined image-generation filtering and the moved detail control. The local preview retains clearly labeled example performance/prices. No commit, push or production deployment in this refinement.

## Model catalog discovery and presentation (2026-09-29)

- Reorganized the Insights model plaza around a search header, platform/capability/input filters, four sort modes, card/list views and 12-item pagination. Used the [New API pricing catalog](https://github.com/QuantumNous/new-api/tree/f116414284162ad15d8925f7bca494c109b83e93/web/src/features/pricing) as an information-hierarchy reference; no New API code, artwork or dependencies were copied. Platform marks reuse the existing repository frontend artwork.
- Cards and rows expose both display names and invocation identifiers, context/capabilities, reference-price summaries and aggregated performance. Unknown capability metadata does not satisfy a supported filter; absent measurements sort last, genuine zero remains zero, and conditional prices point to full details instead of appearing unconditional.
- Kept 2–4-model selection across filtering, paging and view changes. Model details now use a right-side dialog with specification/performance and pricing/source views, retaining full tier conditions, safe source links and focus restoration. Fixed inherited dialog translation after browser inspection and disabled sticky filtering on short desktop windows.
- Updated the design and Insights conventions. API contracts, catalog contents, authentication, aggregation and production configuration are unchanged.

Validation: Insights lint, 25 test files / 99 tests, TypeScript and production build passed. Browser checks covered platform filtering, card/list switching, latency sorting, comparison, details, price/source access and focus restoration. DOM checks found no horizontal document overflow at 1366, 1440 and 1920 desktop widths; inspected light/dark screenshots, the list and the corrected detail drawer. Local preview at `http://127.0.0.1:4189/insights/models` uses the repository's 89-model catalog with explicitly labeled example prices/performance. Preview fixtures are ignored and cannot enter the production bundle. No live paid inference or deployment was performed. The existing large-bundle build warning remains.

## CCE upstream v0.2.9 intake (2026-09-29)

Base: `5019d448a90043b5c358482c0b35b0916106beb7`. Upstream: `v0.2.9` (`4c00df2e0183e2c70b7fa8ba45914205e36aad0c`). Target: `cce-deploy`.

- Merged the upstream release, including wildcard model allowlists, Responses Beta forwarding and context-window rollover, client-disconnect classification, quota reset/backoff, billing corrections, protocol conversion fixes, model-plaza video pricing and CC Switch import fixes.
- Resolved the client-configuration conflicts by retaining CCE's default config without a mandatory `model_catalog_json` file. Preserve the optional catalog download and Windows save-path display; verify that the generated TOML contains no `%userprofile%` path. Existing local client setup, authentication modes and shared-AI providers remain intact.
- Updated the CCE wire-entry regression to expect independent Beta tokens on both forwarding paths. Default-instruction synthesis still proves that the two paths are distinct before their cache keys are compared.
- Preserved CPR transport/identity boundaries, platform quotas, gateway observations, Insights costs/retention and CCE release tooling. No database migration or production configuration changed. Set `VERSION` to `0.2.9`; the upstream release tag still contains `0.2.8` in that file.

Validation: the full backend unit run passed except for the obsolete Beta assertion and three missing-`sh` environment failures; after correcting the assertion and adding Git's `bin` to PATH, both complete failing packages passed. `go build ./...` passed. Frontend lint, typecheck, all 338 files / 2,556 tests and production build passed; the updated 37-test client-configuration suite passed separately. Insights lint, 90 tests and TypeScript/production build passed. CCE release-helper tests and Compose security, gateway environment and runtime-resource checks passed. Whitespace checks passed. Docker Desktop is unavailable locally, so container-backed integration and Go lint remain for the exact-commit CI after pushing. This change synchronizes source only; no image release or production deployment was performed.

## Cost completeness and monetary trend (2026-09-28)

- Matched summary and contribution-department completeness to monthly table usage eligibility. Zero-request accounts no longer enter either numerator or denominator, including historical months; the current-month zero-token rule is unchanged. Preserve explicit zero versus missing spend, stored amounts, historical cost totals and contribution-account counts.
- Removed the completeness series, legend entry and secondary percentage axis from the cost trend. Keep estimated price, actual spend and savings, including gaps for missing entries and confirmed-zero values.
- Added dashboard regressions for historical/current months, pagination, table-only search, all-unused months, paid/unpaid unused accounts and department completeness. Added real PostgreSQL and rendered-page checks.

Validation: backend completeness tests and the chart-series assertion failed before the fix and passed after it. Insights lint, 90 tests and TypeScript/production build passed, as did focused backend Insights/handler/routes tests and the isolated PostgreSQL 18 cost suite. The temporary database container was removed; no production data was changed. Browser verification confirms the monetary-only trend. The local page still proxies production, so new completeness counts require backend deployment. Deployment is separate from this code change.

## Gateway duration units and timing diagnosis (2026-09-28)

- Display both gateway quality durations in seconds, converting the millisecond API values only at the page boundary. Preserve null, zero and small positive values; other metrics and API units are unchanged. Rename the gateway metric to pre-forward time and explain both timing boundaries in tooltips.
- Read-only production audit of the selected September 22-28 window found mean pre-forward time about 1.689s, median 0.201s, P95 7.517s and P99 32.309s. The 5,955 samples at or above 10s (about 4.2%) contributed 69.1% of the total elapsed time. Matching usage identifies DeepSeek Flash in 4,463 of those tail samples. September 27's mean was 3.929s versus September 28's approximately 1.115s.
- The collector measures from middleware entry to the first transport send, including preparation/authorization/scheduling/concurrency waits. It is not pure CPU time or model response time. Persisted successful-request evidence does not break this interval down by phase, so queueing is not asserted as the sole cause. No production data, concurrency settings, forwarding code or instrumentation was changed. Private aggregate audit output is retained in `/root/insights-followup-20260928/timing-audit-*.json`.

Validation: page regression reproduced `1.9万ms` before the change; Insights lint, 89 tests and TypeScript/production build passed. Local browser shows approximately 18.7s and 1.7s. This turn's frontend changes remain local and undeployed.

## Gateway repair tail and historical retention backfill (2026-09-28)

- Found and repaired 129 missing-hook Chat outcomes between the original repair cutoff and old backend retirement, after an explicit-failure check and rollback rehearsal. Existing failures, usage, tokens and costs were unchanged.
- Lifecycle rebuild now reuses historical usage and nonempty daily activity for trusted, launch-scoped anchors and returns. Prefer exact timestamps over same-day rollups and retain milestones after cleanup; coverage gates and batch isolation are unchanged.
- Backfilled existing history under the lifecycle lock with before/after backups. The 119-user funnel now has 105 first users, 99 next-day returns, 92 seven-day returns and 68 thirty-day returns. One/23 users are still younger than seven/thirty days. Local charts show confirmed positive counts and explain immature users in the tooltip.
- Private evidence and guarded rollback scripts are in `/root/insights-followup-20260928`; see [the follow-up audit](INSIGHTS_GATEWAY_AUDIT_2026-09-28.md). At 15:08 the live September 28 success rate was 90.31%; most remaining failures were recorded as request rejections, not the repaired Chat signature.

Validation: the new PostgreSQL regression failed before the fix; all Insights tests including real PostgreSQL integration passed after it. Focused backend unit tests and full build, Insights lint, 85 frontend tests, TypeScript/build, production API/history reconciliation and health check passed. The isolated test container was removed. Local browser shows the restored funnel. Production data backfills are complete without a service restart; this turn's code and tooltip changes remain local, uncommitted and undeployed.

## Historical gateway outcome repair (2026-09-28)

- Applied the explicitly approved historical policy to missing-hook Chat Completions candidates before `2026-09-28 13:35:27.598476+08:00`: preserve explicit failures and classify remaining candidates as success. This assumption does not constitute reconstructed terminal evidence.
- Rehearsed with rollback, then atomically repaired 45,873 call outcomes, removed their stale error facts and rebuilt call-only daily aggregates. Five candidates with explicit failure evidence and all other failure classes were retained. Usage, tokens, billing and costs were unchanged.
- Production API confirms September 25 success rate 96.65% (previously 44.50%) and September 26 93.85% (previously 31.05%). Raw/daily counts reconcile and no target stale errors remain.
- Backup schema `insights_repair_20260928`, private ops dump and guarded rollback are retained. See [the audit and executed repair record](INSIGHTS_GATEWAY_AUDIT_2026-09-28.md).

Validation: post-commit database assertions, authenticated production API reconciliation and public health check passed. No restart, commit, push or deployment. New handler hooks remain local; the old production code can still misclassify requests after the fixed cutoff until deployment.

## Gateway measurements and presentation (2026-09-28)

- Read-only production diagnosis found missing Chat Completions identity/success hooks. September 25/26 have 8,058/19,456 interrupted records with default transport, missing model/provider and matching Chat usage; most are DeepSeek Flash streams. Added explicit successful-terminal recording and the shared usage timestamp; errors with partial usage are not upgraded to success. Historical outcomes were not rewritten.
- Corrected retention coverage: trusted users without observed calls are inactive, not missing history. Genuine missing first/return coverage remains visible, and immature milestones remain pending.
- Department preferences recover legacy composite providers from unambiguous, identity-scoped usage records without changing counts. Daily-only legacy identities stay unknown. Catalog-aware frontend normalization merges equivalent series without guessing ambiguous providers.
- Removed the unclassified-user card and moved gateway/panel prose to accessible tooltips. Kept missing-collection warnings separate from frequency categories.
- See [the read-only audit](INSIGHTS_GATEWAY_AUDIT_2026-09-28.md) for counts, evidence limits and historical-repair requirements.

Validation: frontend lint, 84 tests and build; focused backend unit tests and full build; real PostgreSQL integration including the previously pending zero-request cost-table tests passed. The isolated test container was removed. Browser checks passed against the local frontend; its API still targets production, so backend changes are not live. No commit, push, deployment or production data change.

## Hide unused account-month table rows (2026-09-28)

- Historical account tables previously retained zero-request accounts because only the current month's zero-token rule excluded unused rows. Apply a request-count check to the table in every month, before table filters and pagination.
- Keep persisted monthly records and historical summary/trend/department costs unchanged. Historical requests with zero tokens remain visible; the existing current-month zero-token accounting rule remains in effect.
- Added dashboard regressions for historical pagination, all-unused empty results, searching an unused account, current-month behavior and unchanged historical spend. Updated PostgreSQL fixtures to keep ownership/stop scenarios backed by actual requests.

Validation: the new dashboard regression failed on the original code and passed after the fix. Focused Insights, migration, handler and route unit tests and whitespace checks passed. PostgreSQL integration was explicitly attempted but skipped because `INSIGHTS_TEST_DATABASE_URL` is unset. No production data or deployment changes.

## Cost test lint gate (2026-09-28)

- Exact-source PostgreSQL integration tests passed for the mixed-version contributor trigger. The CI lint gate also checked newer cost regressions and flagged unchecked test cleanup and type assertions.
- Matched the existing explicit cleanup pattern and added checked dashboard assertions. Focused Insights and migration tests passed locally; publication remains gated on a fully green final-source CI run.

## Mixed-version cost contributor writes (2026-09-28)

- Before deploying migration 242, added a monthly-write trigger that synchronizes account-wide ownership in the same database statement. Both the old backend and the new backend now update the same account record during a gradual rollout or application rollback. Stop events do not erase ownership.
- Kept the application write as a single monthly upsert so both backend generations take locks in the same order. Added integration checks for a legacy writer, transaction rollback, and replaying the initial backfill without overwriting current ownership.
- Migration 242 has not yet been applied to production. Release deployment is gated on the exact final commit's PostgreSQL, application, frontend and security CI.

## Searchable cost contributor selection (2026-09-28)

- Replaced the cost editor's contributor Select with a single-choice Command/Popover using existing design tokens. Search matches Chinese names, email addresses and departments without case sensitivity; candidates show department and email to distinguish duplicate names and use user IDs as their identity.
- Added empty results, existing-selection display, disabled-state preservation, automatic search focus, keyboard navigation, close-on-select, Escape cancellation and search reset on reopening. Filtering stays local and does not mutate saved account configuration.
- Aligned Radix Dialog and Select with the existing Popover focus/dismissable-layer versions. The older Dialog had a separate focus-scope stack that immediately dismissed the nested search popover; nested modal mode instead caused conflicting focus traps. The matching primitives support the non-modal search layer without additional scroll locking.
- Added eight component regressions inside the actual editor Dialog, including duplicate names, empty/current initial selections, missing current users, no results, focus restoration and the adjacent payment Select.

Validation: frozen-lockfile install, Insights lint, 19 files / 81 tests and TypeScript/production build passed. Restarted local Vite with dependency re-optimization. Browser checks verified Chinese-name filtering, duplicate-name email display, keyboard selection, trigger summary and the payment dropdown; all test edits were canceled without saving. The local preview remains at `http://127.0.0.1:4178/insights/costs` with the production API proxy. No production data change or deployment.

## Account-wide cost contributors (2026-09-28)

- Added migration 242 for one contributor per logical account, shared across all accounting months. Backfill selects the latest edited registered monthly record (month breaks timestamp ties), ignores stop records, and preserves every monthly amount. Legacy monthly contributor snapshots remain for compatibility; dashboard attribution now reads the account-level record.
- Historical months before the first registration use the earliest registered configuration for registration/payment defaults, without copying actual spend. Existing stop events take precedence over future registration. Stopping an account never clears its shared contributor.
- Account tables, contributor/department filters, contribution summaries, usage flows and trend attribution use the same account-wide contributor. Saving the shared contributor and the selected month's record is atomic. The editor labels the field as account-scoped and explains the historical impact in its tooltip.
- Added transaction commit/rollback regressions and migration contract tests. Expanded the PostgreSQL integration fixture to execute the actual migrations and cover historical defaults, changing ownership from an earlier month, independent spend, department/trend/flow attribution, failed-save rollback, stop/restart boundaries and idempotent backfill conflict resolution.

Validation: `go test -tags=unit ./internal/insights ./migrations ./internal/handler ./internal/server/routes -count=1`, `go build ./...`, Insights lint, 73 frontend tests, TypeScript/production build and `git diff --check` passed. PostgreSQL integration was skipped because `INSIGHTS_TEST_DATABASE_URL` is unset and Docker Desktop is unavailable. No production data or deployment changes; local preview still uses the production backend, so account-wide attribution requires the new backend and migration 242.

## Cost month picker and department coverage (2026-09-28)

- Replaced the native cost month input with the shared analytics Button/Popover styling, calendar icon, bounded year navigation and a twelve-month grid. Selection closes the popover; Escape cancels without changing the filter. Existing statistics start/current-month limits are retained.
- Fixed the cost endpoint leaking the department binding status `configured` into coverage metadata. Healthy bindings now return `complete`; missing/invalid bindings retain their status and diagnostic detail. The frontend narrowly accepts the legacy `department_attribute/configured` pair so the local preview works with the deployed backend without hiding genuine warnings.
- Added regression coverage for backend binding states, frontend healthy/invalid/missing/partial coverage, month bounds, year navigation, selection and Escape/focus behavior. Both healthy-coverage regression tests failed before the fix.

Validation: Insights lint, 18 files / 73 tests, TypeScript/production build, backend Insights tests and `git diff --check` passed. Browser verification covered month changes and restoration, keyboard interaction, removal of the false warning and unchanged toolbar/scroll geometry on opening. Checked the 1024px desktop layout and the month popover at 390px; the existing application-wide 1024px minimum width remains unchanged. Local Vite uses the production API; only read-only dashboard requests were made. No production deployment or data changes.

## Hide idle accounts from current-month costs (2026-09-28)

- Exclude logical accounts with zero total monthly tokens from the ongoing month's account table, summary, completeness, contribution departments, usage departments, flow matrix, and trend point. Count input, output, cache-write and cache-read tokens after rolling child accounts into their parent. Use one platform-timezone month value per dashboard request.
- Retain saved contribution settings and actual spend. Accounts become visible again when usage arrives; historical months keep all accounts and costs. Department usage queries use the same included root account IDs as the summary.
- Added query regressions for zero-token paid accounts, cache-only activity, historical cost retention and restricted department aggregation. Extended the PostgreSQL fixture for child-only activity, a timezone month boundary and automatic reappearance without re-entering cost.

Validation: Insights, handler and routes package tests, `go build ./...`, and `git diff --check` passed. PostgreSQL integration execution is unavailable because Docker Desktop is not running and `INSIGHTS_TEST_DATABASE_URL` is unset. The local Vite preview still proxies the production backend, so this backend change requires a backend rollout to appear there.

## Subscription requests share user platform quotas (2026-09-27)

Base: `b359b2b30883b839968f55b8f7180b05c383b493`. Branch: `cce-deploy`.

- Removed the subscription exemption from user platform quota admission and from both committed and legacy usage accounting. Subscription requests still consume their subscription allowance and do not deduct the user's balance; the same `ActualCost` also counts toward the user's daily, weekly and monthly platform quotas.
- Reused the existing quota records, Redis counters, flusher/direct persistence and administrator controls. Quotas are shared across a user's keys, groups and billing modes; Composite requests use their resolved provider. No migration, new switch or model-level quota was introduced. Existing usage is preserved; historical subscription usage is not backfilled.
- Updated the Chinese and English administrator subscription notice. Existing zero limits now block subscription requests too; unconfigured limits, free usage and simple-mode exemptions retain their existing semantics. Post-request accounting and its in-flight overshoot/failure behavior are unchanged.
- Added regressions for subscription/platform limit enforcement, daily window reset, Composite DeepSeek accounting, cross-key/group/mode sharing, provider/user isolation, actual-cost accounting without balance deduction, billing replay deduplication, both persistence modes and the legacy fallback.

Validation: full backend `make test-unit`, targeted quota regressions with `go test -race -tags=unit`, `golangci-lint run ./...` (0 issues), backend `make build`, frontend `make test-frontend` (lint, typecheck, 30 files / 423 tests) and frontend production build including all locale compilation checks passed. Local backend validation used Go 1.27.1 and golangci-lint 2.13.0; frontend dependencies used the frozen lockfile with pnpm 9.15.9. `git diff --check` passed; the local base and remote `origin/cce-deploy` both remained at the revision above. PostgreSQL/Docker integration tests and live production validation were not run. No production deployment or production data change was performed.

## Insights cost data dashboard (2026-09-24)

- Added the administrator-only `成本数据` module for internal shared-account cost management. Monthly account events inherit contributor and payment method until an administrator stops the contribution; exact-month actual USD spend remains nullable so missing input is distinct from confirmed `0.00`.
- Reused the existing account statistical cost formula and rolls linked Spark child usage into the logical root account. The dashboard exposes monthly completeness, a 12-month cost/savings trend, contribution and usage department summaries, and a contribution-to-usage department cost-flow matrix. All historical department attribution follows each user's current department.
- Added direct monthly editing for existing Sub2API users, payment methods `订阅` / `即用即付` / `其他`, last-editor metadata, unconfigured-account discovery, bounded pagination, and account/contributor/payment/status/completeness filters. Credentials and user-side billed amounts are not queried or returned.
- Added migration, validation, aggregation and adapter regressions, including missing-versus-zero spend, negative savings, deleted-account status, and a PostgreSQL fixture for parent/child account rollup. Browser checks covered 1440x900 and 1024x768, edit inheritance and confirmed-zero preview, chart rendering, and document-level overflow.
- Follow-up UI review aligned the monthly cost filters with the shared compact analytics controls, replaced the two top-level Radix Select menus with stable non-modal popovers, and renamed the user-facing calculated amount to `预估价格` with an explicit standard-price-times-usage tooltip. The loaded-page browser probe confirmed zero change in scroll position, toolbar position, main-content width, and horizontal offset while opening the platform menu.

Validation: full backend `go test -tags=unit ./...`, backend production build, Insights ESLint, TypeScript, 18 files / 66 tests and production build passed. The PostgreSQL integration fixture compiled but was skipped because `INSIGHTS_TEST_DATABASE_URL` was unset and the local Docker Desktop daemon was unavailable. No production deployment or production data change was performed.

## CCE 0.2.8 deploy branch intake (2026-09-24)

Base: `8996837eb845015c1f14f7632b414ac63ea7de19` (`cce-0.2.7`). Upstream: `v0.2.8`. Target: `cce-deploy`.

- Integrated the complete upstream 0.2.8 release while preserving the CCE CPR boundary. CPR remains an AI-traffic passthrough, while Sub2API continues to own quota enforcement, scheduling, model availability, and rate limiting; CPR quota state is read only through the CPR Admin API.
- Kept `CodexBackendClientFactory` and `PrivacyClientFactory` as separate transports. Codex/WHAM usage, quota reset, and spendable-credit traffic uses the Codex backend identity; privacy, account, subscription, and referral traffic uses the browser-oriented privacy identity without silent fallback between them.
- Combined the upstream Codex metadata serializer with CCE raw-preserving behavior: HTTP headers are ASCII escaped, while opaque WebSocket and request-body metadata preserves the original JSON text. Preserved the CCE shared-AI OpenCode providers and added the upstream GPT-6 variants and Claude Opus 5.5 catalog entries.
- Made `cce-deploy` the sole CCE deployment source. Manual release dispatch rejects other refs, and release commits must be reachable from the remote deployment branch. Also made the upstream release-matrix tooling deterministic under UTF-8 and portable to Windows test environments.
- Removed the unused whole-object Codex metadata marshal wrapper reported by the production CI lint gate; active header and opaque-body serialization paths remain unchanged.

Validation: full backend unit suite and build; frontend lint, typecheck, 423-test critical suite, targeted regressions, and production build; release Python compilation and 10 tests; workflow YAML parsing, `actionlint`, release shell syntax, and whitespace checks passed. The Compose simple-mode runtime test could not run because the local Docker Desktop daemon was unavailable.

## Insights fixed statistics start (2026-09-24)

- Removed the persisted and API-visible `trusted_since` boundary. User-facing statistics now use only the configured system launch date, exposed as `statistics_start_date`; all dates from launch through today are complete, and absent usage rows are zero-use days.
- Added `INSIGHTS_STATISTICS_START_DATE` / `insights.statistics_start_date`, fixed production CCE to `2026-06-01`, and made the release patch remove the obsolete trusted-history environment variable during rollout.
- Scoped first-request and retention anchors to the launch window, including accounts created before launch, and removed the heatmap's data-gap state. Internal collection health remains available for operations but cannot move the statistical range.

Validation: targeted and package-level backend tests, backend production build, Insights TypeScript/Lint/58 tests/production build, CCE release tests, Compose configuration, and whitespace checks passed. PostgreSQL integration tests compiled but were skipped because the local Docker daemon was unavailable; production data was not modified during validation.

## Personal Insights production launch boundary (2026-09-24)

- Confirmed **2026-06-01** as the Sub2API production launch date in the platform timezone. The CCE release command now sets both trusted Insights collection and `INSIGHTS_TRUSTED_USAGE_HISTORY_FROM=2026-06-01` on the backend Deployment.
- This boundary certifies the existing billing ledger rather than backfilling raw data. Existing Token and amount rows are aggregated as recorded; calendar dates on or after launch with no usage rows are zero-use days. Dates before launch are marked `统计范围外`, while explicit post-launch collection gaps remain `数据缺口`.
- Heatmap coverage evaluation starts at the launch boundary, so pre-launch dates no longer make an otherwise complete year appear partially collected. Operations documentation records the same rule and requires the repository-owned CCE release command to be refreshed before rollout.

## CPR Composite Codex image capability (2026-09-23)

- Fixed Codex model-manifest capability aggregation for Composite groups that mix OpenAI OAuth and CPR accounts. CPR accounts now use the same known GPT image-input fallback as OAuth when their model metadata omits modalities, so a schedulable CPR account no longer downgrades `gpt-5.6-sol` to text-only.
- Kept explicit upstream metadata authoritative: a CPR snapshot that declares only `text` still narrows the Composite group capability to text-only. The conservative all-candidates intersection remains unchanged.
- Added regression coverage for both the missing-metadata fallback and explicit text-only behavior.

Validation: targeted Codex manifest regressions, the complete `internal/service` plus `internal/repository` unit suites, and the backend production build passed. No deployment or production configuration change was performed.

## Personal Insights clarity and history certification (2026-09-23)

- Simplified the personal dashboard by moving statistical-time, coverage and chart explanations into keyboard-accessible tooltips. Renamed the daily section to `今日实况`, added today's actual amount beside total Token, and hides the daily cache-write item when its value is zero. The heatmap now distinguishes zero use, explicit data gaps, pre-launch dates and future dates.
- Audited production read-only usage history: the billing ledger contains 2,576,729 rows across 112 distinct dates beginning on 2026-06-02, while explicit Insights completeness tracking began on 2026-09-23. Added the operator-only `INSIGHTS_TRUSTED_USAGE_HISTORY_FROM` boundary so audited ledger history can certify Token, amount and idle calendar days without inventing historical success, failure, error or retention facts. The later operational confirmation established 2026-06-01 as the actual production launch boundary.
- Preserved the concrete selected-account provider when an API key belongs to a composite routing group. Historical usage queries also ignore `composite` and `antigravity` fact values and fall back to the concrete account provider, correcting existing `composite:gpt-6-astra` personal logs to the OpenAI provider.
- Widened the bounded desktop canvas for 2K displays and retained the fixed log-column contract. Browser checks at 1920×1080 and 2560×1440 found no horizontal document overflow; the filter row remains intact, Token/performance columns remain separated, and opening the account menu does not move the shell.

Validation: full backend `go test -tags=unit ./...`, React ESLint, TypeScript, 17 files / 58 tests, production build, Docker Compose configuration and whitespace checks passed. Browser fixtures were synthetic; production access was read-only and no deployment was performed.

## Independent CCE release automation (2026-09-23)

- Split the release boundary permanently: GitHub builds linux/amd64 backend and Insights images, pushes only immutable Alibaba ACR images, and archives a combined schema-v2 release manifest. GitHub has no SSH, kubeconfig, or operations-host credential and never starts a deployment.
- Added the repository-owned `deploy/cce/release.py` operations-host command. One invocation validates the manifest, rolls out the backend and current Insights image, runs a single 30-second public observation, writes an audit record, and rolls both Deployments back to their previous Kubernetes revisions on failure.
- Removed the frontend bridge/final sequence from the maintained flow. The direct Insights patch deletes compatibility init containers, the `previous-assets` volume, and old-version mounts, and restores the stable direct-only Nginx ConfigMap.
- Increased the backend HTTP server's bounded graceful shutdown default from 5 to 60 seconds, disabled keep-alives when shutdown starts, and made the timeout configurable through `SERVER_SHUTDOWN_TIMEOUT_SECONDS`. The CCE patch allows endpoint propagation before Kubernetes sends SIGTERM.
- Added release patch/manifest unit tests and CI syntax checks. Pushing a `cce-v<version>` tag now automatically creates the ACR images and manifest; deployment remains an explicit independent operations-host action.

Validation: release unit tests, Python compilation, backend server tests, shell syntax, workflow `actionlint`, whitespace checks, and production-shape dry-run validation passed. No GitHub-to-operations-host connection or cluster credential was introduced.

## Insights official model catalog completion (2026-09-23)

- Replaced the channel-derived Insights model directory with a 77-entry version-controlled allowlist of formal production models across OpenAI, Anthropic/Antigravity, Gemini, DeepSeek/OpenCode and Z.AI. The catalog now includes previously omitted current families and variants while excluding internal names such as `codex-auto-review`.
- Added read-only profiles sourced from official vendor documentation, including descriptions, use cases, context/output limits, modalities and capability declarations. Existing Sub2API pricing resolution still supplies reference prices and remains independent from catalog membership.
- Removed admin profile PUT/DELETE routes, database-backed profile reads/writes, the frontend edit form and the client mutation API. The legacy migration-239 table remains untouched for compatibility; no automatic discovery, scheduled sync or periodic validation was introduced.

Validation: full backend `go test -tags=unit ./...` passed with Git's `bin` on PATH and Go temp/cache redirected to the D drive; catalog/route regressions passed without an `insights_model_metadata` fixture. React ESLint, TypeScript, 17 files / 57 tests and production build passed. No production write, deployment or paid inference request was performed.

## Insights coverage and navigation fixes (2026-09-23)

- Replaced permanently hard-coded partial status on personal usage, usage logs, error logs, daily rollups and the heatmap with range-aware coverage derived from the trusted collection interval and verified daily rollup rows. Partial responses now include the trusted start/observed-through boundary so the UI can explain exactly which earlier dates cannot be certified; unavailable pre-activation history is not fabricated or silently labelled complete.
- Renamed the independent application brand to `AI基础设施看板`. The account dropdown is non-modal so opening it no longer applies document scroll locking or shifts the page.
- Moved the original Sub2API navigation entry out of both user and administrator sidebars and placed it immediately after the announcement bell in the desktop header.
- Gave the personal usage log a fixed column contract, wider Token detail column, separate performance column, borders and subtle group background so token and latency details remain distinct.

Validation: PostgreSQL-backed Insights query tests, handler/route unit tests, React tests/lint/typecheck/build, original Vue targeted tests/lint/typecheck/build and whitespace checks pass. A real 1440×900 local browser session confirmed zero shell movement when the account menu opens, one header Insights link directly after the announcement bell, no sidebar Insights link, and non-overlapping Token/performance columns. Browser fixtures are synthetic.
## Insights PC composition and component redesign (2026-09-23)

Base: 4eb2620eadf2ebe56134ffd6fffeb105222de50e. Branch: codex/insights-pc-polish.

- Implemented the approved PC redesign with three gpt-5.6-sol/high development workers and independent gpt-5.6-sol/high browser validation.
- Added shadcn/Radix composition primitives, cmdk search multi-selects, a timezone-safe range calendar, self-hosted Inter Latin and production license notices. RareUI remains an interaction reference; no RareUI source was vendored.
- Replaced the tall header/filter stack with a 64px header and 60px toolbar. All nine department metrics remain in a 3+6 hierarchy; the main trend fits in the first 1440x900 viewport beside compact model distribution.
- Reworked personal quota/logs and gateway analysis sections without changing their metrics, permissions or backend. Model cards now feed a persistent comparison tray and wide accessible dialog; price units and tier labels preserve source values.
- Fixed date preset anchoring, native-option text compatibility, actual multi-select checked state, dialog focus restoration and keyboard access to automatic refresh. No exports or member drill-down were added.

Validation: 17 test files / 56 tests, ESLint, TypeScript and production build passed. Independent checks cover 24 desktop/theme combinations and final filter, comparison, pagination and ordinary-user flows. Direct local personal/admin-role checks return 200/403. All browser data is synthetic; no production operation or paid inference request occurred. See docs/INSIGHTS_PC_POLISH_VALIDATION.md for evidence and limits.


## Insights v1 bounded release workflow

Source: dee8a2aecd3bd5400df95183cc60c8f9e9822354. Branch: codex/insights-v1.

- Added the registered `cce-clean-image.yml` manual workflow for an exact full source SHA. Dispatch inputs are validated before use and the checked-out commit must equal the requested SHA.
- GitHub builds and pushes separate linux/amd64 backend and Insights images to GHCR with version-plus-full-SHA tags and OCI source, revision and version labels. Only the backend build stages the existing checksum-verified portable Python asset.
- The Insights production build disables source-map emission so the standalone static image does not publish application sources alongside its assets.
- Each pushed image is pulled by immutable digest and exported as a gzip Docker archive with a SHA-256 checksum and JSON transfer manifest. The per-image GitHub artifact is the bounded handoff for the separate ops-host SWR import; the workflow contains no SWR credentials or deployment step.

## Insights v1 and PC visual refinement

Base: af4fa53d3bd6a1bf80924bcbd54212dc983354c3. Branch: codex/insights-v1.

The user approved implementation with gpt-5.6-sol development and independent validation workers, then required a top navigation and a stronger visual design focused on PC. The independent React/TypeScript/Tailwind/ECharts application now provides personal analytics, the system model catalog/comparison, current-department analytics and gateway/user analytics under the original origin's `/insights/` path.

- Sub2API owns JWT, refresh, roles, quota and pricing. Original password, 2FA and existing OAuth completion paths use the shared independent-app navigation helper. Model catalog responses project only permitted model information; ordinary users cannot access admin analytics or other users' logs.
- Request-derived metrics share statistical record time. Retry-aware HTTP/WS collectors preserve actual terminal outcomes and measured timing boundaries; async image/batch/realtime paths retain their separate units. Pure WebRTC and unobservable VAD boundaries explicitly degrade coverage instead of inventing facts or timings.
- Migrations 239/240 add independent call/error facts, user/model daily data, per-source coverage, safe usage archives, model profiles and lifetime observations. Known activity is distinct from a trustworthy true-first anchor. Retention, repeated cleanup, partial coverage, late records and replica gap merging have PostgreSQL regressions.
- PC refinement replaces the sidebar with top module navigation, consistent theme/control/chart tokens, deliberate KPI grouping, readable tooltips, precise small values and platform-timezone display. Department metrics include all nine agreed values. No exports, invented comparisons, member impersonation or model probe calls were added.
- Deployment and validation records are in `docs/INSIGHTS_OPERATIONS.md`, `docs/INSIGHTS_VALIDATION.md` and `insights/DESIGN.md`. Local helper scripts, synthetic fixtures and screenshots stay outside Docker/Git production artifacts.

Validation:

- Backend full `go test -tags=unit ./...` passed. Final changed-package regression (`internal/insights`, `internal/handler`, `internal/server/routes`, `migrations`) passed with real PostgreSQL fixtures; the production embed build passed.
- Original frontend lint, typecheck, production build and the expanded 26-file / 348-test critical suite passed.
- React lint/typecheck/build and 13 files / 43 tests passed. Independent PC checks cover 1366/1440/1920 widths, real same-origin login/API integration, roles, filters, model comparison/profile conflict, chart/theme behavior, unknown data, heatmap selection and refresh retention.
- Docker Compose configuration validates. Docker daemon execution, real external OAuth/2FA callbacks and production data/load were not tested. All database/browser fixtures are synthetic; no paid model inference or production deployment occurred.

## Insights release lint closure (2026-09-23)

- Closed the full uncapped lint inventory by making database row, transaction and test-fixture cleanup handling explicit and validating response contracts at every type assertion.
- Replaced unchecked combined-department response assertions with validated contract errors and removed unused aggregation locals.
- Matched the shared Codex helper to its existing unit-test build tag and removed an unreferenced dialer stub. No production identity behavior, lint rules or actual test cases were removed. CI now reports the full issue inventory without truncation.

## CCE 0.2.7 Selective KLNO Intake

Base: 20d0294f9ec8945ee9933d320a127a3861d1de46.
Target: codex/cce-sub2api-v0.2.7-setup-klno.

- Cherry-picked a7c353703, then adapted model-discovery UA to preserve CPR and
  API-key boundaries. Replaced synthetic header tests with production builders;
  covered bridge originator removal, setup tokens, and ForceCodexCLI precedence.
- Extracted CPR endpoint display from f6cae16ab without turn-state dependencies.
  Added direct/unknown transitions, strict redaction and observation timestamps.
  Kept display freshness separate from quota freshness and scheduling.
- Extracted status-expiry behavior from f0075be5b using a scope-owned shared clock
  rather than one timer per account row. Covered expiry and final-unmount cleanup.
- Added the existing full locale compiler suite to check:i18n and critical CI,
  with fixtures for malformed messages and valid plural/literal syntax.
- Preserved CCE setup scripts, Antigravity fixes, WS provenance guard and the
  extra proxy-log redaction. No token or deployment operations were performed.
- Full-suite validation exposed the pre-existing Gemini keepalive timing race.
  Applied upstream 8f6bbb59c's test-only idle-wait correction (1.2s to 2.2s).
  Repository tests on Windows require Git's bin directory on PATH for sh.

Validation passed:

- Complete service and repository unit suites (195.275s and 5.876s).
- Backend production build: go build ./....
- Frontend lint, typecheck, full locale compilation and production build.
- Critical frontend suite: 23 files, 324 tests.
- Diff whitespace checks and unchanged setup/WS-guard/proxy-log protection files.

Commands:

~~~text
go test -tags=unit ./internal/service ./internal/repository
go build ./...
pnpm run lint:check
pnpm run build
make test-frontend-critical
~~~

## Personal insights live subscription preview (2026-09-24)

- Added subscription-scoped usage aggregation for the latest 60 one-minute buckets. The personal Today response now includes exact request counts and actual cost per subscription minute without changing the existing quota totals.
- Added an abstract recent-hour activity pulse beside each subscription's used amount. It conveys relative activity without exposing minute-level values, while a clearly labelled Vite-only preview fixture supports testing against an older backend.
- Reworked the annual calendar heatmap into one state-aware series. Zero-use hover no longer highlights out-of-scope cells, and the usage-depth and data-state keys now share one legend row.
- Added per-bucket model usage to personal analytics and made the stacked model bar chart the default trend view. The local preview derives a deterministic stack from aggregate model totals when connected to an older backend.
- Applied the requested personal-page copy and card cleanup: `Token用量`, `额度用量`, removed the redundant quota note, and moved reset time beside the subscription name.
- Grouped total, output, daily-average and cache Token metrics before request/activity metrics. Long department, model and API-key log values now stay on one line, truncate visually and expose the full value on hover.
- Simplified the Today token breakdown label from `普通输入` to `输入`. Kept the API-compatible 20-row log pagination, tightened row spacing, and capped the table viewport with a sticky header so the log section no longer dominates the page.
- Fixed `unknown:gemini-3.8-flash-high`: usage SQL had incorrectly excluded `antigravity` even though the model catalog uses it as the production identity. Composite remains excluded until a concrete call-fact provider is available; the frontend also reconciles old-backend `unknown` identities against a unique catalog match during mixed-version previews.

Validation: Insights ESLint, TypeScript, 17 files / 63 tests and production build passed; backend `internal/insights` and `internal/handler` unit suites passed. A 1569x1270 local browser check confirmed both recent-hour pulses, the combined heatmap legend, stable zero-use hover, the default stacked model bars and no horizontal overflow. Preview-only recent and model-bucket data are used only because the connected production backend does not yet expose the new response fields.


## Department consumption classification and overview grouping (2026-09-29)

- Addressed the department-page browser annotations: added a full-width department Token trend above the model Token trend, with independent total/output and line/stacked-bar controls. The request-based model distribution remains adjacent to model consumption.
- Reorganized all nine overview metrics into membership/usage, Token scale, and consumption composition columns, with one primary and two supporting values per column.
- Added actual department and provider-qualified model breakdowns to each department analytics bucket using the existing filtered aggregate rows. Daily/detail hybrid merges retain both breakdowns by identity and recompute model ratios. No migrations or additional database queries.
- Kept category sums conserved when grouping the tail, distinguished same-label identities, retained incomplete bucket labels, and preserved absent breakdowns/null token values as unavailable instead of deriving synthetic production time series.

Validation: Insights lint, TypeScript, all 23 test files / 93 tests, and production build passed. `go test ./internal/insights` passed, including day/week/month bucket merge and classification-conservation regression coverage; PostgreSQL integration tests were skipped because INSIGHTS_TEST_DATABASE_URL is not configured. Browser verification used a loopback-only fixture API and the actual production frontend build, explicitly labelled as example data. Inspected 1366x768, 1440x900 and 1920x1080 desktop layouts in light/dark, confirmed no horizontal document overflow, independent chart controls, and department filtering; browser console reported no warnings/errors. Preview remains at http://127.0.0.1:4188/insights/departments. These changes have not been deployed.

Follow-up: Both department and model Token trends default to stacked bars, with the stacked-bar option before line. The filter toolbar orders date, granularity, department, then model. Rebuilt and reloaded the local preview to verify both default selections and control order. Before committing, reran Insights lint, all 93 tests, production build (including TypeScript), and the backend Insights suite successfully; PostgreSQL integration remains unverified without its test database.

## Blue Zone gateway home page (2026-11-04)

- Replaced the generic default landing page on `cce-deploy` with a dedicated Vue home page for the Blue Zone AI gateway. Admin-provided `home_content` and the compact-home setting retain their existing precedence and behavior.
- Kept the implementation frontend-only: promotional request/Token figures, model families, capabilities and Agent entries are fixed presentation content. No API, backend route, migration or production data dependency was added.
- Added a viewport-aware four-example code-generation loop covering embedded-oriented C and Rust examples plus Java and Python. Prompts describe the task without naming the language; reduced-motion mode renders one complete static example.
- Reused existing login/dashboard routing, registration availability, locale switching, theme state and optional public model-plaza access. Added matching Chinese and English message trees and focused homepage regressions.

Validation:

- Frontend focused tests: 18 passed.
- Frontend lint, typecheck, locale compilation and production build passed.
- Critical frontend suite: 40 files / 689 tests passed. Existing SettingsView jsdom network warnings remained non-fatal.
- Browser validation against the local Vite app with production read-only public settings covered Chinese/English, light/dark, desktop, 390px mobile, mobile menu, section anchors and all four code examples. Browser console reported no warnings or errors. No login, write request, paid inference, deployment or production mutation was performed.

## CCE release frontend audit gate refresh (2026-11-04)

- Updated the existing `follow-redirects` override from 1.16.1 to 1.16.2 after the exact-source Security Scan reported GHSA-mrwp-f3q8-3g9p. No audit exception was added.
- Regenerated only the matching lockfile entries. The production dependency audit now validates against the existing exception policy; frontend lint, typecheck, locale compilation and production build pass.
- This change prepares the release source only. No image build, registry publication, Kubernetes change, migration, traffic cutover or production request was performed in this step.

# HiSpark CodeArts production pipeline (2026-11-05)

- Added the versioned CodeArts release assets under `deploy/cce/codearts`.
  CodeArts pins the public `cce-deploy` head, runs CCE-relevant checks, builds
  immutable Backend, Insights and release-runner images in ACR, and renders one
  Artifact-backed in-cluster release Job. ACR credentials stay in a private
  CodeArts endpoint/parameter and are not stored in Git or generated manifests.
- Added a namespace-scoped release ServiceAccount and blue/green slot
  controller. The inactive slot must pass internal checks before both Services
  switch. Public checks continue for the fixed three-minute drain window; probe
  failure restores the prior selectors, while deadline cleanup scales the old
  slot to zero and records `forcedDrain=true`.
- Preserved CodeArts Deploy native rollback by retaining the exact image pair
  in every historical artifact and giving completed release Jobs a short TTL.
  Reapplying a prior successful record therefore runs the same state machine
  against the inactive slot. Migrations remain forward-only.
- Reduced the release gate to checks that exercise the production application
  and release transaction. Removed the Python compatibility matrix, Apple
  container, unrelated Compose/Caddy and GitHub release-matrix checks from this
  pipeline; the existing workflows remain independent and are not required by
  CodeArts.

Validation so far: CCE and CodeArts release unit tests, Python compilation,
shell syntax, JSON rendering and whitespace checks pass locally. The complete
containerized validation and production rollout are performed by the new
CodeArts pipeline on the exact published commit.

The first CodeArts run stopped in the validation image before any production
image build or cluster change because an unnecessary `apk add make` hit a
transient Alpine DNS failure. The validation image now invokes the frontend
commands directly, checks the audit in its existing Python image, and avoids
runtime package installation in all release-specific stages.

The next run completed all 382 frontend files and 3,086 tests, then exposed a
missing Docker stage marker before the audit stage. Restored the marker without
changing the checks; no production image or cluster resource had been created.

The following run again passed the complete frontend suite and showed that the
CodeArts Docker 20.10 builder uses the repository-wide `.dockerignore` instead
of the Dockerfile-specific file. The root ignore rules now expose only the
audit exception policy under `.github` and retain Go test files so the
validation image cannot silently omit backend tests.

The next run passed the complete release gate, including frontend, Insights,
backend, lint, vulnerability and real PostgreSQL checks. The production backend
image then stopped before compilation because CodeArts uses the classic Docker
20.10 builder and does not enable BuildKit `RUN --mount` cache syntax. Removed
the three cache-only mounts while preserving the same install, download and
compile commands; no production resource had been changed.

One subsequent run exposed the existing bounded-memory unit test as sensitive
to package-level parallelism on CodeArts' 2U8G executor (8.60 MiB measured
against an 8 MiB bound after passing in the preceding run). Match the project's
documented constrained validation by running Go unit packages with `-p 2`;
the test remains enabled and unchanged.

Package-level parallelism was not sufficient because other tests in the same
`internal/service` process still affected the heap measurement. The release
gate now runs every other unit test normally and executes only
`TestInflightEstimate_AccountMappingNoDBAndBoundedMemory` in a fresh process;
the assertion remains enabled without changing its 8 MiB bound.

After the bounded run passed the complete gate, the classic builder exposed
one more Buildx-only assumption: `BUILDPLATFORM` and `TARGETARCH` are not
automatically populated. CCE is fixed to `linux/amd64`, so removed the two
Buildx-only `FROM --platform` selectors and gave `TARGETOS/TARGETARCH` explicit
CCE defaults. Buildx can still override those arguments.

The production image then reached its normal Alpine dependency install but the
official Alpine CDN DNS timed out from the CodeArts China-region executor.
Point only the two existing `apk` operations at the Alibaba Cloud Alpine mirror
and add a five-attempt kubectl download retry for the runner. Dependency names,
checksums and runtime behavior are unchanged.

One fully successful gate plus Backend and Insights builds reached CodeArts'
60-minute task limit while the runner image was still downloading kubectl. The
runner itself had not failed. Restore the frontend gate to the repository's
existing CI contract: lint, typecheck and `FRONTEND_CRITICAL_VITEST`, while
retaining complete backend unit tests, lint, vulnerability scanning and real
PostgreSQL checks. The previously executed 382-file suite passed and is not
required a second time inside every production image build.

A later run again reached the 60-minute limit after a slow GitHub clone retry.
The source stage now resolves `refs/heads/cce-deploy` with `git ls-remote`, then
downloads the exact commit archive. The pinned full SHA remains authoritative;
the change removes unnecessary Git history transfer without adding a mirror or
GitHub service endpoint.

The bounded-source run completed the gate plus Backend and Insights builds but
again reached the 60-minute limit while `dl.k8s.io` stalled during runner
construction. Replace that download with a multi-stage copy from Huawei SWR's
public Kubernetes 1.32.7 kubectl image. The client is same-minor compatible
with CCE 1.32.9, and the completed runner is still recorded by immutable ACR
digest.

The native CCE Deploy action keeps namespace and IAM choices in hidden UI
state, making API-created copies unsafe, while the generic Kubernetes action
does not expose a reliable dynamic Artifact parameter through the public API.
The final ConfigMap/Job apply now uses CodeArts Deploy's native CCE Manifest
action and its existing CCE service agency. The Build executor no longer holds
or uses Kubernetes credentials; the release Job retains its separate
namespace-scoped role and continues independently to a safe terminal state.

The first pipeline-owned build on the fresh CodeArts task completed the
frontend, Insights, backend unit and lint stages, then the 2U8G CodeArts
executor disappeared while `govulncheck` was still running after 37 minutes.
No production stage started. Split the validation contract so each release
runs the production request-path unit packages, complete builds, frontend
critical gate, Insights suite and release-controller tests. The slow all-package
Go tests, lint, vulnerability scan and PostgreSQL regressions remain in
`Dockerfile.full-validate` for an independent on-demand CodeArts build. This
keeps the expensive audit available without coupling executor lifetime to every
traffic-safe release.

## Department insights monthly reporting defaults (2026-11-12)

- Changed only the department analytics initial filter to start on 2026-07-01,
  end on the platform-timezone current date, and use monthly granularity. User
  selections remain editable, and personal and gateway defaults are unchanged.
- Added a page regression that verifies the first department overview request
  receives the exact default date range and monthly granularity.
- Passed the selected granularity into both classified Token charts. Monthly
  department and model axes now use unambiguous `YYYY年MM月` labels while day
  and week labels retain their compact format; incomplete-bucket text remains
  visible on a separate line.
- Changed the department Token trend from a department-stacked breakdown to a
  single total series over the selected department scope. Bar and line modes
  now show compact localized values directly above each bucket; the model Token
  chart keeps its existing model breakdown and interactive legend.
- Normalized overview aggregate bucket keys to the configured platform timezone
  before grouping. Equivalent monthly instants returned with different Go
  location identities now merge into one bucket. The React adapter also
  coalesces duplicate monthly overview buckets so local previews and rolling
  frontend/backend upgrades remain correct while an older backend is serving.
- Removed the department page coverage-status chip and moved its nonessential
  explanatory copy from persistent subtitle rows into keyboard-focusable help
  tooltips beside the page and section headings. Standardized help targets to
  24px for web pointer accessibility. Coverage data remains in the API
  contract; only this page's presentation changed.
- Replaced the approved design prototype with the fixed equal-width B layout
  and removed all variants, switchers and synthetic data. The first row now
  shows real month-end platform user growth and the current all-user department
  distribution; the second shows department Token totals and model-family
  Token distribution. Model-family pie mode supports all/single months, while
  bar mode shows month-by-month family stacks.
- Added real per-bucket member Token breakdowns for the scrollable heavy-user
  TOP20 month selector, plus the existing all-range member ranking. The adjacent
  cost card reuses read-only cost trends, excludes the current month and keeps
  the approved managed-account estimation disclosure. Department overview KPIs
  move directly above model performance; the Pareto and redundant model-call
  distribution panels are removed.
- Extended the department overview with current all-user department counts and
  reused the existing gateway user endpoint for true month-end cumulative user
  counts. Native month selectors avoid page movement from portal scroll locks.

Validation: the bounded release backend packages and build passed, including
the isolated memory test. A local PostgreSQL 16.15 instance passed Insights,
handler, route, migration and statistical-time integration suites. Insights
lint, TypeScript, all 30 test files / 126 tests and the production build passed;
the production asset contains no prototype markers. The original frontend
lint/typecheck and 40-file / 703-test critical suite passed, as did the
production dependency audit policy and all CCE/CodeArts release helpers. The
local Vite preview served the formal page at
`http://127.0.0.1:4178/insights/departments` through the existing same-origin
proxy workflow.

## Department cumulative cost display (2026-11-12)

- Added a cumulative cost KPI to the department cost card. It sums the same
  past-month `actual_cost` values rendered by the bar chart, so the current
  month remains excluded from both the bars and cumulative total.

Validation: Insights lint, TypeScript, all 30 test files / 126 tests and the
production build passed.

## Department dashboard responsive and cost preview refinement (2026-11-12)

- Refined the uncommitted B-layout preview so the cost card defaults to CNY,
  places the cumulative amount before the currency switch and exposes the
  fixed `1 USD = 6.7 CNY` rate through a keyboard-focusable help control next
  to the CNY option. The persistent managed-account disclosure remains short
  and stays on one line at the desktop dashboard width.
- Ordered the cost switch as CNY then USD and shortened the disclosure again
  to preserve chart height. The cumulative-cost label and value now share one
  horizontal row to reduce header height. Reduced the heavy-user label column
  so the ten directly visible rows use the card width more efficiently.
- Moved the cost disclosure into the title block so it sits directly below
  “支出成本”. Lifted the monthly cost-summary request to the page-level load
  path, allowing it to run in parallel with the department overview and user
  growth requests instead of waiting for the larger department-detail response
  before the card could even begin loading.
- Folded the synthetic `__unassigned__` department bucket into the chart's
  “其他” slice. Model-family grouping continues to inspect the actual model
  identity before the routing platform; OpenCodeGo-wrapped DeepSeek/OpenAI
  models join their real families, while an unidentifiable wrapper joins
  “其他” instead of appearing as an OpenCodeGo family.
- Removed the global 1024px minimum document width that forced phone users to
  zoom out. The mobile shell now uses a two-row header, full-width wrapping
  filters and a single-column date-range editor while preserving the desktop
  card matrix. Department and model selectors shrink to the available phone
  width instead of widening the document.
- Kept all ten heavy-user rows directly visible for screenshots and preserved
  the confirmed aggregate and model-family chart behavior.
- Increased dashboard chart typography for axes, legends, tooltips, pie labels
  and direct data labels, with overlap hiding retained for enlarged pie labels.
  Heavy-user rows now use the same readable small-body scale. CNY cost totals
  and tooltips use Chinese ten-thousand units such as `¥9.16万` rather than
  thousands separators.
- Increased the chart typography one additional step to 14px for the local
  review pass while keeping the heavy-user ten-row density unchanged.
- Swapped the B-layout positions of the model-usage and cost cards: cost now
  sits beside the department Token trend, while model usage sits beside the
  heavy-user ranking.

Validation before publication: Insights lint, TypeScript, all 30 test files /
127 tests and the production build passed. The original Vue frontend lint,
typecheck, all 391 test files / 3185 tests, locale compilation and production
build passed. The complete Backend unit target, its isolated memory regression
and production build passed. All 26 CCE/CodeArts release-controller tests,
Python compilation and release shell syntax checks passed. Browser layout
checks at 375px portrait, 844px landscape and 1473px desktop reported document
widths equal to their viewports with no overflowing dashboard elements; CNY
was selected by default at every size and the desktop disclosure occupied one
line. A load-order regression asserts that the cost request starts before
department details resolve. Docker/PostgreSQL validation is unavailable on
this host and remains part of the exact-source remote release workflow;
production deployment is recorded separately by that workflow.

## Durable SRE-host release and parallel CodeArts gate (2026-11-12)

- Made `flexusx-hispark-sre` the only production mutation seam. CodeArts keeps
  build/archive authority but no longer renders an in-cluster Job or requires
  a runner image, CCE Manifest application, slot controller or namespace
  release ServiceAccount.
- Added a reproducible operations-host Artifact bundle containing the immutable
  two-image manifest and exact `release.py`, with outer and inner SHA-256
  verification and a fixed member contract.
- Added the root-owned `sub2api-cce-host` interface. `preflight` checks host,
  context, source/replica health, Service selectors, disk and the release lock;
  `stage` is idempotent for identical bytes; `start` delegates to systemd;
  `status` and `wait` read durable state independently of the initiating SSH
  session. Terminal results retain stdout, stderr, duration and release audit.
- Split the former serial validation Dockerfile into independent release,
  frontend, Insights and Backend tasks. The reviewed pipeline definition runs
  those four tasks and Backend/Insights image builds in one parallel stage.
  After all six succeed, the controlled orchestrator resolves the two immutable
  image references and invokes the Artifact finalizer with one non-secret input.
  Every Build task is rendered with the same explicit full source SHA.
- Added checked-in generators for the seven single-responsibility CodeArts
  Build task request bodies and the parallel Pipeline definition. ACR secrets
  remain in the orchestrator; the finalizer receives only immutable digests.

Local controller, bundle, renderer, pipeline-contract, release patch and setup
runtime tests pass. Final CodeArts timing and production release evidence are
recorded after the exact source is published and exercised through the new
path; this journal entry does not pre-claim that external validation.

## Department cost trend query optimization (2026-11-13)

- Added a lightweight `view=trend` cost response for the department dashboard.
  It loads only the historical trend and coverage metadata, skipping account
  rows, contributor dimensions, full pagination and usage-department flows.
  The frontend now requests this view for the cost chart; the full cost API
  remains unchanged for the cost-management page.
- Pushed platform and department filters into the trend roots CTE so the
  monthly aggregate scans fewer accounts before joining the 12-month series.
- Added concurrent-safe indexes for the time/account usage-log range and
  department attribute lookup used by the trend path.
- Added regression coverage proving the trend view does not issue the full
  account/dimension query chain, and that the frontend requests `view=trend`.

Validation: Insights lint, TypeScript, all 30 test files / 127 tests and the
production build passed. Backend full unit tests including the isolated memory
regression, Insights/handler/routes/migrations suites and production build
passed. PostgreSQL EXPLAIN/latency comparison and the index rollout remain
part of the deployment validation because this host has no Docker/PostgreSQL
integration environment.

## Department cost trend rollup and request coalescing (2026-11-13)

- Added `insights_cost_monthly_usage`, an account/month cost rollup refreshed
  by the Insights maintenance worker over the recent twelve-month window.
  Trend SQL uses the rollup when all requested months are available and keeps
  the raw-log path as a correctness fallback during backfill.
- Added a five-minute per-process trend cache and `singleflight` request
  coalescing so concurrent dashboard loads share one database query. Cost
  configuration mutations invalidate the cache.
- Added migration, advisory-lock, calendar-range, and concurrent-load
  regression coverage.

Follow-up production verification found the rollup and raw fallback branches
were UNIONed with different `platform_cost` types (`numeric` versus `text`).
The rollup branch now casts to text before the existing decimal parser; backend
unit tests and production build pass after the correction.

## Department user-growth chart axis spacing (2026-11-18)

- Added category-axis padding and explicit month-label intervals to the user
  growth chart so the final month label remains fully visible at narrow panel
  widths.
- Insights typecheck, lint, and the full 30-file / 127-test suite pass.

## DeepSeek new-session reasoning replay compatibility (2026-11-16)

- Chat→Responses conversion now emits both `summary_text` and full
  `content[].reasoning_text` for non-streaming responses and streaming terminal
  output items. The stream wire encoder preserves the reasoning content array.
- Added regression coverage for non-streaming conversion, streaming terminal
  output, wire serialization, and a new Responses session that receives a Chat
  503 before succeeding through a native DeepSeek Responses account.
- This patch intentionally does not migrate old sessions or change protocol
  routing/failover policy.

Validation: `go test -tags unit ./internal/pkg/apicompat` and the focused
`TestForwardResponses_` service tests pass. The complete service package suite
was attempted locally but remains noisy/failing in unrelated OAuth/Gemini/
Antigravity coverage.

## Signup default API key bootstrap (2026-11-17)

- New email and first-time OAuth registrations now attempt to create one
  `default-<userID>` API key only when the user has no existing API keys.
  Key contents continue to use the existing random generator.
- The bootstrap selects the first active group available to the user using the
  repository's `sort_order`, then ID ordering, grants that group to the user,
  and binds it to the key. If no group is available, the key is created without
  a group; registration remains successful and no repair job is introduced.
- The authentication hook is optional and fail-open: bootstrap errors are
  logged without blocking account creation. An in-process singleflight guard
  coalesces repeated initialization calls for one user.

Validation: focused service unit tests cover email/OAuth registration, any
existing API key skip behavior, first available group binding, and the no-group
unbound key case. `go test ./internal/service ./cmd/server` passes.
