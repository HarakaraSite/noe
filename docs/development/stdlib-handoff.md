# Standard library session handoff

Updated 2026-12-17 after v2.35.0 publication and local installation. Filesystem
streaming and HMAC/JWK are included from `f4a1418`; completed implementation
checks are reused. Managed Responses WebSocket implementation is committed as
`7209bc4`; the v2.29.0 tag points to `260c60a`. SQLite row iteration is committed
as `aa79508`; the v2.28.0 tag points to `4d72c30`.
Blob/File/FormData corrections and managed context-analysis reuse are included
from `e2c8cfc`. Both local executables now run v2.35.0.
JavaScript guidance is published as part of the built-in agent instructions.
The prior provider SDK updates remain included. Managed Responses WebSocket
continuation is published for ChatGPT OAuth and API-key providers.
Standalone session APIs remain memo-only. Linked
implementation and release records remain canonical.

## Current release — v2.35.0 published and installed

Per-model `catalog.defaultMaxTokens` from `949a195` applies to `noe:agent`
and `generate()` in `noe:model`. Explicit limits, including zero, take
priority. Children inherit explicit settings but resolve defaults for their
own models. No built-in model sets a default.
[Release notes](../releases/v2.35.0.md)

The tag points to `43dcbeb0b52f09fc3d6b566a6d5fa2d84ab9fdc7`. All six
binaries passed checksum and build metadata checks. The verified Linux
amd64 binary passed the loopback generation checks and is installed at
both local paths on vm200. The previous user binary is retained; the
project path was new. The external Go consumers passed against the tag.
[Publication and installation record](../releases/release-checkpoints.md#v2350-publication-and-installation--2026-12-17)

## Previous release — v2.34.0 published and installed

JavaScript can run an ACP v2 preview adapter per instruction and resume a
conversation using its saved session ID. This release includes the embedded
`noe:acp` client, go-quickjs v0.46.0 with JIT disabled, and updates to the
OpenRouter, OpenAI, SQLite and gjson dependencies. [Release notes](../releases/v2.34.0.md)

The tag points to `8e39329c81a3c8313e5d7dfcfd6bf1cc5c9d60c7`. All six assets passed checksum and build
metadata checks. The published Linux amd64 binary passed the ACP create,
resume and cancellation checks and is installed at both local paths.
The v2.33.0 executables are retained under `/var/tmp/noe-v2.34.0-install-p9_q3n0o`.
[Publication and installation record](../releases/release-checkpoints.md#v2340-publication-and-installation--2026-12-02)

## Previous release — v2.33.0 published and installed

Named live instructions from `6f985e2` can be added, replaced, and removed
on an owned instance. They enter the system prompt at the next model step
and survive trimming and queued tasks. The first task loads the base
system prompt. [Release notes](../releases/v2.33.0.md)

The tag points to `0409f7dce4f53065821cbac244fd2ae41761bec7`. All six
binaries matched the published checksums and tagged build metadata. The Linux
amd64 asset and a direct Go consumer passed the instruction lifecycle smoke.
[Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/76)

The verified asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report `noe v2.33.0` and match SHA256
`54355b8882717d9b65d56201c1be1bce172cb65cf0aff1fb43e800c8ec6f7549`.
PATH resolves to the former. Previous v2.32.2 binaries are retained in
`/var/tmp/noe-v2.33.0-install-h5daf_sq`.
[Publication and installation record](../releases/release-checkpoints.md#v2330-publication-and-installation--2026-11-24)

## Previous release — v2.32.2 published and installed

This release updates go-quickjs to v0.43.0 and refreshes the provider, SQLite,
image, and system dependencies. Standard builds have JIT and CGO disabled.
The release includes the API contract corrections from `9e28f96`.
[Release notes](../releases/v2.32.2.md)

The tag points to `cd66dccbbe8b27e5a862d1ea5f0ca370b711626e`. All six
binaries matched the published checksums and tagged build metadata. The Linux
amd64 asset passed version and JavaScript evaluation checks. Direct Go
consumers passed the stdlib and agent tests.
[Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/75)

The verified asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report `noe v2.32.2` and match SHA256
`6963ae37ba9ca4c5e49fe0982f9de775ac550460f880addd361b8f300e3be619`.
PATH resolves to the former. Previous v2.32.1 binaries are retained in
`/var/tmp/noe-v2.32.2-install-2z8kd8ql`.
[Publication and installation record](../releases/release-checkpoints.md#v2322-publication-and-installation--2026-11-24)

## Idea — Background conversation summaries in noebot

Keep the main conversation running while a separate job summarizes work
when the context budget is under pressure. A `beforeModelRequest` hook could
check `api.context.get().executionContext` and hand the source material to
the noebot host. The main conversation would wait for job acceptance and
then continue through trim and the next model request. The host would run
an independent job with `notify: false` and save its Markdown result for
later use within the same conversation.

Capture the source material before trim. Existing response and tool hooks
could collect progress, decisions, and unresolved work as it happens. A
variant that summarizes the exact blocks about to be trimmed would need
NOE to expose those blocks before deletion. The trigger, input selection,
and reuse of completed notes are open design questions.

## Previous release — v2.32.1 published and installed

Managed OpenAI Responses requests retry on
`websocket_connection_limit_reached`. The new WebSocket receives the current
history with completed tool results. The regression test verifies one tool
execution and successful task completion after the provider's HTTP 400 event.
[Release notes](../releases/v2.32.1.md)

The tag points to `349fa1d8335d41e096e629c6c5fb089a8be2fd3d`. All six published binaries
matched their checksums and tagged build metadata. The Linux amd64 asset
passed version and evaluation checks, and a direct consumer ran the published
GoHost module. [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/74)

The verified asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report `noe v2.32.1` and match SHA256
`492aed62a8ad6c23c4e5ed4d0a82341ab533f31836c53c44837de8135bb02adf`.
PATH resolves to the former. Previous v2.32.0 binaries are retained in
`/var/tmp/noe-v2.32.1-install-mzquax7x`.
[Publication and installation record](../releases/release-checkpoints.md#v2321-publication-and-installation--2026-11-23)

## Previous release — v2.32.0 published and installed

This release adds `searchDocs` to `noe:docs` and adds per-call deadlines,
saved default exports, and live progress to `run_js`. It reuses built-in
programs, improves stdlib execution paths, and reduces repeated agent
context, request, and log processing. [Release notes](../releases/v2.32.0.md)

The tag points to `bcc0b082b2c52521186cf36e70329ab65be79f3b`. All six
binary hashes and tagged build metadata matched. The published Linux
amd64 binary passed API search in the main runtime and a Worker and the
stdlib smoke checks. Direct Go consumers passed stdlib and agent checks.
[Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/73)

The verified native asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report noe v2.32.0 and match SHA256
`3dbeafff02062b88d808731435031d687db196179f0d52fbf50c872b181baf5d`.
PATH resolves to the former. Previous v2.31.1 binaries are retained in
`/var/tmp/noe-v2.32.0-install-660ta3xl`.
[Publication and installation record](../releases/release-checkpoints.md#v2320-publication-and-installation--2026-11-18)

## Previous release — v2.31.1 published and installed

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.31.1)
includes the CLI startup timeout correction from `38dc168`. File watcher
initialization propagates the context error, preserving exit code 124 for
the CLI's own deadline. The two CLI race failures recorded for v2.31.0 are
resolved. The full CLI race suite, watcher race tests, and timeout E2E passed.

The tag points to `bf7f68d27eed45e49f96bb24c6ce7c4fcf2cbda4`. The
[workflow](https://forge.harakara.site/littleisland/noe/actions/runs/72)
published six binaries and SHA256SUMS. All binary hashes and tagged build
metadata matched. The Linux amd64 binary passed startup and execution
timeout checks for both run and eval. Direct Go consumer checks passed.

The verified native asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report noe v2.31.1 and match SHA256
`30be49588797c661661fc41e1e317532f84b8dbd57353ecadbbf947c0d9b20b2`.
PATH resolves to the former. Previous v2.31.0 binaries are retained in
`/var/tmp/noe-v2.31.1-install-ewhdq8jq`. See the
[publication record](../releases/release-checkpoints.md#v2311-publication-and-installation--2026-11-18).

## Previous release — v2.31.0 publication and installation

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.31.0)
includes provider retries and measured context (`b06d8b0`), saved agent tool
output (`1622a8b`), and GPT-6.2 Sol and Astra catalog entries (`fa6e8cc`).
The tag points to `f059c06c577af9e87b1ccb3a003eb0b28020f668`.
The [release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/71)
passed. All six executable checksums and build metadata match the tag, and
the native Linux amd64 asset passed nine smoke checks. Published stdlib and
agent Go consumers passed eleven checks.

The verified native asset is installed at `/home/agent/.local/bin/noe` and
`/home/agent/projects/noe/noe`. Both report noe v2.31.0 and match SHA256
`9e3fe2fd8fa1d20301be2ebab092b51dba3783bb4d7a6e14f00be1efd9e100b2`.
PATH resolves to the former. The previous v2.30.0 binaries are retained in
`/var/tmp/noe-v2.31.0-install-etu3qblg`. See the
[publication record](../releases/release-checkpoints.md#v2310-publication-and-installation--2026-11-18).

## Published in v2.31.0 — saved tool output

The user selected the third candidate from the pi comparison. The Go Host
and CLI can save entire stdout and stderr streams when run_js exceeds the
per-stream capture budget. The usual head and tail preview stays bounded.
Storage is enabled by an existing directory in HostConfig.ToolOutputDir or
NOE_AGENT_TOOL_OUTPUT_DIR. Saved references are available to later tools via
noe:fs and to users via live or saved observations. The host chooses the
location and the caller manages retention.

The [configuration and result contract](../execution-results.md#saved-stream-output)
covers virtual paths, afterTool replacements, model result budgets, and
storage errors. The implementation is committed as `1622a8b`.

Whole-tree unit/E2E, vet, types, lint, checkout/artifact Go consumers, and
Windows amd64 and macOS arm64 compilation pass. The CLI end-to-end fixture
reads the omitted range of both streams from a later tool. The cancellation
fixture verifies both saved files after the task ends. The Go consumer uses
a rooted read-only profile. The affected race run passes outside two CLI
100 ms timeout tests. Both fail with the same filesystem-watch startup
diagnostic on the unchanged `b06d8b0` baseline. The v2.31.1 patch resolves
both failures. Evidence and final source
hashes are at `/var/tmp/noe-tool-output-_zw_eqop`.

## Published in v2.31.0 — provider retries and measured context

The user selected candidates 1 and 2 from the installed pi 1.5.2 comparison:
provider retry hints/classification and usage-anchored context estimates.
Implementation and validation are complete on `main`. See the
[contract and decisions](agentlib-retry-context.md). LLM
summarization/compaction was explicitly rejected and must not be introduced
as part of this work.

Generation preserves three maximum transport attempts and logical-request
accounting, honoring bounded server retry hints before jittered exponential
fallback. Machine codes distinguish quota from temporary usage/user lookup
failure consistently across HTTP/SSE/WebSocket. Measured context anchors an
unchanged sent prefix; cached input remains included, new input is estimated,
and changed inputs/trim invalidate the anchor. Display and trim share the
calibrated total. Repeated managed preparation retains its analysis reuse,
and queue continuation holds no extra transcript or image bytes.

Whole-tree results pass by package. Two trim E2E fixture failures were corrected
to return input-size-dependent usage, and the entire E2E package passed again;
unchanged passing packages are reused. Provider and affected core/public race,
vet, types and lint pass. The final provider error-event delta has its own
unit/race/vet evidence. Checkout/artifact consumers and a native CLI loopback
retry/tool/context/quota fixture pass. Independent bounded context review
reported no actionable findings. Evidence and source hashes:
`/var/tmp/noe-agentlib-pi-9y8pf8ac`. Dependencies and public Go/JS function
signatures are unchanged. The changes are committed as `b06d8b0`.

## Current continuation — HMAC generation and JWK

The user selected the previously memoed Web Crypto candidate. HMAC generateKey
and JWK import/export are implemented locally, with the same private key
authority, normalized hash/length/usages, and selected host Random reader.
JWK metadata conflicts reject without broadening key capabilities. Raw/KDF
paths remain available; byte streams/BYOB remain memo-only.

Focused main/Worker tests and actual jose 6.2.15 Node/main/Worker interoperability
pass. Public types, embedded reference and Go consumers are updated. Contract
review identified the JWK/BufferSource union category and error-ordering edge;
both are corrected and covered by regressions. Unit/E2E checks pass by package:
the initial run's consumer-fixture usage error was corrected, stdlib was rerun,
and the other passing packages are reused unchanged. Crypto race, vet, types,
lint, embedded member references, and checkout/artifact consumers pass.
Final source hashes and SDK/verification records are at
`/var/tmp/noe-hmac-jwk-pfai1v01`. See the
[contract and follow-up](stdlib-webcrypto.md#hmac-generation-and-jwk--2026-11-18).
Dependencies and public Go signatures are unchanged. This implementation is
committed as `f4a1418` and published in v2.30.0. The prior
filesystem source checks remain reusable unchanged.

## Current continuation — filesystem streaming

The user authorized bounded-memory copyFile and lazy directory iteration after
the txiki.js comparison. copyFile/copyFileSync share a native/bounded copy path,
preserving source-error handling, same-file aliases, overwrite permissions,
special writable targets, and the existing filesystem authority.

The additive noe:fs.iterateDir(path, {batchSize = 128, signal}) returns a lazy
async iterator of Dirent values. It opens on first next, reads one batch at a
time in filesystem order, and serializes next calls. EOF, early return, close,
abort, errors, execution/runtime/loop cleanup release its descriptor. The
existing FileHandle host owns the resource; owner cancellation also closes
idle handles. Existing readdir APIs keep their sorted-array behavior.

The reference, types and fixtures, main/Worker public consumer, and example
are updated. See the [implementation](stdlib-fs-streaming.md) and
[API](../../internal/apidocs/content/noe-fs.md#iteratedir). Whole-tree unit/E2E,
stdlib race checks, vet, types, lint, native CLI example/reference checks, and
checkout/artifact consumers pass, including main/Worker directory and copy
use. Independent bounded review reported no actionable findings. Final source
hashes and verification records are at `/var/tmp/noe-fs-streaming-u5ir24u_`.
Dependencies and public Go signatures are unchanged.
This implementation is committed as `f4a1418` and published in v2.30.0.
Both installed executables run the verified release asset.

Web Crypto HMAC key generation/JWK was subsequently selected and is recorded
above. Byte streams/BYOB remain a
[memo-only future candidate](stdlib-roadmap.md#deferred-candidates--2026-11-18).

## Previous release — v2.30.0 publication and installation

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.30.0) is published, neither draft nor
prerelease, and its [workflow](https://forge.harakara.site/littleisland/noe/actions/runs/70) succeeded.
Annotated tag v2.30.0 points to `3a132e2817f4fb73f1cc69bedc75a41319b0f872`;
tag object: `b7b26be6c7e6e1d7e499db310bb60050f81a19c6`. Filesystem streaming
and HMAC/JWK are included from `f4a1418`.

All seven assets were downloaded. Six binaries match SHA256SUMS, the immutable
revision, clean build metadata, target platforms, Go 1.27.2, unchanged pinned
dependencies, and disabled JIT. Other targets were not executed natively.
The clean candidate and published Linux amd64 asset each pass eleven checks:
version, arithmetic, help, filesystem copying/directory iteration/abort,
HMAC generation/JWK interchange, five embedded member references, and
unmodified jose interoperability. Node/main/Worker generated-key tokens pass
in all four directions, nine per direction. No paid provider request occurred.

Direct published stdlib/agent consumers pass eleven checks without replacements
or a synthetic proxy, including main/Worker filesystem and crypto, portable
and GoHost execution. All 23 changed source/reference paths match the tag
in both downloaded modules. Nested-module exclusions remain intact.

After publication verification, the native asset was staged and atomically
installed at `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`.
Both report noe v2.30.0 and match SHA256
`0d9f9d51e6901c815d9db0ba7a6927804c2b4131e541551cf0666ad788ea691b`. PATH resolves to the former.
Previous v2.29.0 copies are retained at `/var/tmp/noe-v2.30.0-install-1ar32utq`.
The identical asset's runtime results are reused after installation; installed
hashes, versions, and PATH were checked.

Evidence: `/var/tmp/noe-v2.30.0-release-x4woupol` and the
[publication record](../releases/release-checkpoints.md#v2300-publication-and-installation--2026-11-18).
All 927 implementation source/dependency hashes matched before release edits;
the sole later runtime change is the exact CLI version replacement. Completed
unit/E2E, affected race and other implementation checks were reused as recorded.
Publication and installation are complete. Running services, noebot, and other
hosts were not changed. This documentation follow-up leaves the tag unchanged.

## Previous release — v2.29.0 published and installed

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.29.0)
is published, neither draft nor prerelease, and its
[workflow](https://forge.harakara.site/littleisland/noe/actions/runs/69) succeeded.
Annotated tag v2.29.0 points to `260c60a06f33c82aab779066a22c7402d0fded75`.
All six binaries and SHA256SUMS match the immutable revision, clean build
metadata, target platforms, and pinned dependencies. Other targets were not
executed natively.

The clean candidate and downloaded Linux amd64 asset each pass six checks:
version, arithmetic, help, managed API-key WebSocket, managed ChatGPT WebSocket,
and explicit SSE configuration. Each transport case executes one real run_js
tool and two local model generations; WebSocket cases use one connection and
only new continuation input. No paid provider request was made for release.
Direct published stdlib/agent consumers pass eleven checks without replacements
or a synthetic proxy, including portable/GoHost execution. All 24 changed
source/configuration paths match the tag in both downloaded modules.

After publication verification, the native asset was installed atomically at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
noe v2.29.0 and match SHA256
`a40bb121452cd6c9062bc1e9198b59b2fca18086c6e45c436ff9a10423796129`.
PATH resolves to the former. Previous v2.28.0 copies are retained at
`/var/tmp/noe-v2.29.0-install-n_en9l0e`. The identical asset's runtime results
are reused after installation; installed hashes and versions were checked.

Evidence: `/var/tmp/noe-v2.29.0-release-zbxez98h` and the
[publication record](../releases/release-checkpoints.md#v2290-publication-and-installation--2026-11-18).
Completed implementation evidence is reused after source-hash comparison;
the only later runtime edit is the exact CLI version replacement. Publication
and installation are complete. Running services, noebot, and other hosts were
not changed. This documentation follow-up does not move the immutable tag.

## Current implementation — managed Responses WebSocket

The user approved production integration after both authentication spikes.
Each managed agent run owns its connection and releases it on finish,
cancellation, operation closure, or Host closure. The private scope crosses
the existing model service through context; no public Service/Request/session
API changes. Standalone Generate and independent model calls retain HTTP/SSE.
Queued and child runs own separate connections; borrowed services/clients stay
usable after run/Host cleanup.

Built-in openai-chatgpt/openai-api use transport=auto, resolving to WebSocket
for managed OpenAI Responses and SSE for other APIs. Custom providers default
to SSE; transport=sse explicitly selects the old route. Converted history and
configuration fingerprints select delta input; trim/replacement/reconnect
resends current complete history. Existing conversion, native output,
observations, quota classification, and logical retries are reused. Completed
local tools are retained during transport recovery.

Independent review and fix-only re-review resolved shutdown/history and HTTP
upgrade policy issues. GoHost and JavaScript-entry fixtures pass, including
tool execution, queue boundaries, active cancellation, and standalone SSE.
Live GoHost checks passed for both authentication routes with two model calls,
one actual run_js execution, and a single GET/101 exchange each. External agent
consumers pass in checkout/artifact and portable/GoHost modes. Full verification
and source hashes are recorded at `/var/tmp/noe-managed-websocket-nc1xtl0n`.
See the [implementation record](agentlib-openai-websocket-idea.md#managed-run-implementation--2026-11-18)
and [provider configuration](../providers.md#openai-responses-transport).

The implementation slice changed no dependencies or public function signatures.
The user subsequently authorized commit and release. It is now published and
installed in v2.29.0 as recorded above, reusing completed implementation checks.

## WebSocket spike — 2026-11-18

The user requested trying WebSocket continuation in a spike before production
integration. The existing openai-chatgpt OAuth credential works with the public
Responses WebSocket endpoint for custom run_js and function tools. Reconnect,
trim, and explicit stale-ID recovery work. Three paired synthetic comparisons
with 16 KiB context and three tool rounds measured median total time of
11.555 s for SSE and 7.500 s for WebSocket, including opening. Request JSON
drops from 71,975 to 19,660 bytes; input-token counts match per turn.

The tested stale ID produces a generic status-400 invalid_request_error with
no previous_response_not_found code. Receive cancellation does not close the
SDK socket; owned request cancellation must do so explicitly. Tests cover these
boundaries, conversation isolation, full replay after history/config changes,
credential rereading, opaque output, EOF/failures, and cleanup. See the
[spike](../../spikes/openai-websocket/README.md),
[results](../../spikes/openai-websocket/results.json), and
[integration memo](agentlib-openai-websocket-idea.md).

The user then authorized the openai-api follow-up. Both function and custom
tools work. Three paired comparisons measure median time 6.348 s for SSE and
5.618 s for WebSocket, with median request JSON 71,884 versus 19,776 bytes.
Input-token counts match per turn; cache counts vary. API-key responses report
fast for requested priority. This route returns previous_response_not_found
for a stale ID, allowing the prototype's known-code recovery; OAuth returns
the generic missing-code form. Reconnect, trim, and full-history recovery
pass. See [API-key results](../../spikes/openai-websocket/results-api.json).

Focused tests, race, and vet pass. Evidence is
`/var/tmp/noe-openai-websocket-whkqvrsv` and the API-key follow-up at
`/var/tmp/noe-openai-websocket-api-s12hj6ak`. Production code, public APIs,
dependencies, installed binaries, services, and the release were unchanged
during the spike; the managed implementation is recorded above.
The follow-up makes 33 explicitly authorized API-key response.create attempts
(32 completed generations and one deliberate rejection), with no OAuth
fallback. No automatic account switch, commit, push, or release is included.
Initial integration uses explicit managed-run/conversation ownership. On
2026-11-18 the user selected standalone model.Service.Generate WebSocket reuse
as a memo-only future candidate, outside this implementation scope. Keep its
public API and HTTP/SSE behavior unchanged; do not add a standalone session API.
The [deferred note](agentlib-openai-websocket-idea.md#deferred-standalone-model-service-reuse)
records the Go application use cases and future lifetime considerations.

## Previous release — v2.28.0 published and installed

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.28.0) is published, neither draft nor prerelease,
and its [workflow](https://forge.harakara.site/littleisland/noe/actions/runs/68) succeeded. Annotated tag v2.28.0 points to
`4d72c30ce98e15cc49fd9caee45dd67aceac8143`. All six binaries and SHA256SUMS were downloaded and
verified against the immutable revision and build metadata. Eight native
checks cover version, arithmetic, help, engine/EOL behavior, SQLite iteration
and cancellation rollback, Blob/FormData, and a local model/tool cycle.
Direct stdlib/agent consumers pass eleven checks without module replacements
or a synthetic proxy, including portable and Go-host modes; all 32 changed
source paths match the tag in both modules. No live provider request occurred.

After publication verification, the native asset was installed atomically at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both hashes and
versions match the published asset, and PATH resolves to the former. Native
SHA256: `b8ab6ea62380ce24020fd27dc7a8e2873a0b4b67bfa8920152dfc71e5f0c3ad3`.
Prior v2.27.0 binaries are retained at `/var/tmp/noe-v2.28.0-install-vr5mw9e7`.
Runtime verification is reused for the identical installed asset. Running
services, noebot, and other hosts were not changed.

Evidence: `/var/tmp/noe-v2.28.0-release-pxlju_92` and the
[publication record](../releases/release-checkpoints.md#v2280-publication-and-installation--2026-11-17).
Implementation checks remain reusable while their source hashes match.

## Completed continuation — SQLite row iteration

The user selected SQLite iteration as the next improvement. Database and
transaction handles now expose `iterate(sql, params, {batchSize, signal})`;
prepared statements expose `iterate(params, options)`. They return lazy
async iterators directly, with a default batchSize of 128. Parameters are
snapshotted at creation; native preparation/execution begins on the first
next. The public reference, TypeScript declarations and positive/negative
fixtures describe the additive contract. Existing callers need no migration.

EOF, break, return, close, async disposal, cancellation, statement/database
close, transaction exit, and execution shutdown release cursors. A transaction
iterator cannot outlive its callback. Caught iterator SQL failures and aborts
still cause rollback; normal early break does not. Fetches use the existing
queue and permit different SQL between batches. An active prepared cursor
alone makes its statement busy until native release. See the
[implementation record](stdlib-sqlite.md#batched-row-iteration--2026-11-17),
[reference](../../internal/apidocs/content/noe-sqlite.md#databaseiterate), and
[CSV example](../../examples/sqlite/README.md).

Row batching bounds buffered row count, not bytes or SQLite query workspace.
Early close cannot undo writes from RETURNING. Batching adds no isolation:
avoid changing data scanned by an active SELECT on the same connection.

Whole-tree unit/E2E, vet, TypeScript fixtures, JS lint, documentation links,
embedded API/runtime checks, and separate checkout/artifact stdlib consumers
pass. Independent lifecycle review found two transaction abort bookkeeping
windows; both are fixed and covered. After the final commit guard change,
all SQLite tests were rerun with race detection, API/runtime checks and both
external stdlib consumer forms were repeated. Other whole-tree results are
reused from before that localized guard; no dependencies changed. Agent
behavior uses the existing runtime and no provider changes are included.

Evidence: `/var/tmp/noe-sqlite-iterate-u1jr3bxw` and native cursor checks/
benchmarks in `/var/tmp/noe-sqlite-cursor-yk8oNw`. The verification record
tracks source hashes so completed checks can be reused for unchanged source.
Version v2.28.0 includes this slice and the earlier stream, binary-data,
reasoning, and context-cache changes. Publication and both local installations
are complete; see the [release checkpoints](../releases/release-checkpoints.md#v2280-publication-and-installation--2026-11-17).
No required release or installation work remains.

## Previous continuation — binary data contracts and context analysis reuse

The user approved both medium-sized improvements. Blob/File/FormData now use
private native data, normalize their supported Web inputs and preserve live
FormData iteration. Derived Blobs, byte-range slices and renamed Files share
immutable backing storage; author-visible reads and stream chunks receive
independent bytes. Fetch, multipart, WebSocket and structured cloning use the
private data path. Blob streams copy at demand in chunks of at most 64 KiB;
this chunk size is an implementation choice, not a caller-visible guarantee.

Compatibility: replace bare `new Blob(text)` with `new Blob([text])`. Filename
arguments to FormData append/set require a Blob even when the third argument
is undefined. File requires parts and name; text/name conversions follow Web
IDL, MIME types use printable ASCII, and native text endings are explicit.
Internal properties named `_bytes`, `_type` or `_entries` no longer supply
native state. No compatibility adapter is added. Examples, hidden JS sources
and the clean local noebot checkout were checked; its photo upload already
uses a Blob plus filename and needs no migration or deployment change.

The [embedded reference](../../internal/apidocs/content/stdlib-globals.md#blob),
public TypeScript overloads, main/Worker fixtures and external stdlib consumer
cover the contracts. Node comparison confirms the initial parts-sequence,
MIME-type, filename-overload and live-delete reproductions. File argument
conversion order and integral lastModified follow Web IDL/File API where the
checked Node v24.21.0 implementation differs. Private codec-hook and native
body-extraction tests check NOE's ownership contract rather than treating Node
as an exact oracle for every implementation detail.

With a 1 MiB existing Blob, the derived-data benchmarks have these medians
(three 200 ms runs, Go 1.27.2, Linux amd64, CGO disabled, `-cpu=1`):

| Operation | Time before | Time after | Allocated bytes before | Allocated bytes after |
| --- | ---: | ---: | ---: | ---: |
| `new Blob([blob])` | 13.88 ms | 6.68 us | 17,827,663 | 2,705 |
| `blob.slice(1, size - 1)` | 23.76 ms | 6.60 us | 18,877,506 | 2,254 |
| FormData filename wrapping | 13.43 ms | 8.90 us | 17,830,379 | 2,975 |

Before and after use the same operation and benchmark; a Go overlay restores
the pre-change Web API implementation for the baseline. Allocated bytes are
cumulative Go heap allocation per operation, not RSS or retained memory.
Immutable backing remains reachable through derived values: a small slice can
retain the larger original allocation. Reading bytes still copies storage.

The [agent optimization record](agentlib-optimization.md#revision-scoped-preparation-reuse--2026-11-17)
describes the one-entry run-owned analysis cache. Snapshot identity/revision,
owned tools and image estimates form the key. Unmanaged input still receives
full validation. Trim and run completion drop obsolete references; borrowed
model callbacks retain request-owned input. Cache-hit preparation of 256 x 4 KiB
messages measures 4.69 ms before and 1.35 ms after, excluding model/network time.

Blob evidence and shared verification: `/var/tmp/noe-binary-forms-h0lav1qm`.
Cache evidence: `/var/tmp/noe-context-cache-rQlzrH`. Whole-tree unit/E2E, focused
cache/Blob race checks, vet, TypeScript fixtures, JS lint, the embedded API
catalog, and separate checkout/artifact stdlib and agent consumers pass.
Agent consumers exercise portable and Go-host modes. Source/dependency hashes,
check descriptions and logs are recorded in the shared evidence directory's
`verification.json`; reuse completed checks while those sources match.

During test development, a combined Worker script nesting all contract groups
inside separate async IIFEs triggered a go-quickjs v0.38.0 internal index panic
(`after-contracts.log`). The final main/Worker tests evaluate each group as its
own module and pass. No engine fix or dependency change is claimed by this slice.

Both local improvements and verification are complete. No commit, publication,
installation or live provider call is included in this continuation. Installed
executables remain v2.27.0.

## Previous continuation — stream iteration and reasoning observations

The user approved both reproduced corrections. ReadableStream async iteration
now releases its reader on EOF and read errors. Early return releases the lock
before source cleanup settles and propagates cleanup failure. Iterator calls
are serialized, completed iterators stay completed, and `preventCancel` is
captured at creation. Shared public-runtime fixtures pass in main and Worker;
the same four fixture groups pass under Node v24.21.0. See the updated
[embedded reference](../../internal/apidocs/content/stdlib-stream-web.md#readablestreamvalues)
and [tests](../../stdlib/stream_iterator_test.go).

Chat observations now select the configured `reasoningField`, including
`reasoning_content` and custom names, without falling back to another top-level
alias when the selected value is absent, null or empty. Unconfigured callers
retain alias fallback. Mirrored detail text remains deduplicated; opaque data,
response assembly and request payloads are unchanged. Both OpenAI/OpenRouter
SDK fixture paths and an external public model-service probe pass. See the
[provider guide](../providers.md) and
[regressions](../../internal/agent/provider/stream_observation_test.go).

No imports, public signatures or dependencies change. Callers should handle a
failed iterator return or loop break when source cancellation fails; this error
was previously swallowed. No compatibility adapter is added.

Affected stdlib, agent core/provider/public/bridge/executor and runtime suites,
vet, and separate checkout/artifact stdlib and agent consumers pass. The agent
consumers exercise portable and Go-host modes. Evidence and source hashes:
`/var/tmp/noe-iterator-observation-_sp3nse5/verification.json`. Reuse these checks
for unchanged sources. No live provider request, release or executable
replacement was performed; installed binaries remain v2.27.0.

## Previous release — v2.27.0 published and installed

The user authorized committing and releasing the completed work. Fast-mode
documentation is committed as `0add3b1`; engine integration is `60bc1b7`.
Release preparation is `c99b9cc` and `0b2082a`. Immutable annotated tag `v2.27.0`
points to `0b2082ae710ca155daa326bdcda410c5d66e5650`; tag object
`8972e4a26b5033da4bb858424f11e9472fb17bb1`. Main includes the later publication
record. The [release notes](../releases/v2.27.0.md) describe the engine update,
Windows `os.EOL`, and existing OpenAI Fast configuration and investigation.

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.27.0)
is published, neither draft nor prerelease (ID 181).
[CI run 67](https://forge.harakara.site/littleisland/noe/actions/runs/67) succeeded
(API 248, job 269). All six downloaded binaries pass checksum/build-metadata
verification with the tag revision, vcs.modified=false, Go 1.27.2,
go-quickjs v0.38.0 / go-intl v0.9.0 and disabled JIT. The Linux amd64 asset
passes six checks: version, arithmetic, help, the captured-loop regression,
OS aliases/EOL, and a two-request loopback agent/tool cycle.

Direct published stdlib/agent consumers pass eleven checks without replacements
or a synthetic proxy, including portable/Go-host execution, dependency selection
and disabled JIT. Eight changed source/dependency/reference files match the tag
in each downloaded module. The seven recorded implementation-source hashes
match `/var/tmp/noe-quickjs-v0380-kjt3ylch/verification.json`; only the CLI version
changes afterward. Completed source and dependency checks are reused.

Both `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` contain the
verified Linux amd64 asset, SHA256
`67f729c9e13f38c4c5a6b1f1514f109d0575a10a4b055dbf1eec387955673591`.
Both report `noe v2.27.0`; PATH resolves to the first. Previous v2.26.1 copies
and `installation.json` are retained at `/var/tmp/noe-v2.27.0-install-d1tx5vaw`.
Runtime verification is reused for the identical installed asset.

Release evidence: `/var/tmp/noe-v2.27.0-release-rh8ai7_1`. See the
[publication/install checkpoint](../releases/release-checkpoints.md#v2270-publication-and-installation--2026-11-17).
Publication and both installations are complete. Other hosts, running services
and noebot were not changed. No required release/install work remains.

## Completed integration — go-quickjs v0.38.0

The user approved updating the engine and making NOE's `os.EOL` reflect the
host: CRLF on Windows, LF elsewhere. The checkout now selects v0.38.0 with
go-intl v0.9.0, Go 1.27.2, and JIT disabled. The
[integration record](go-quickjs-v0.38.0-upgrade.md) is canonical.

The OS implementation, host-aware export test, embedded reference, and public
TypeScript comments are updated. Eight compiler/parser cases reproduce against
v0.37.1 and pass against v0.38.0 in main, Workers, and repeated node:vm Script
execution, matching Node. Whole-tree unit/E2E, vet, module verification, focused
race, external stdlib/agent consumers, and all six compilation targets pass.
Independent module artifacts resolve the published engine without replacements;
all targets keep JIT disabled. Windows/macOS are compile-only verification.
Evidence: `/var/tmp/noe-quickjs-v0380-kjt3ylch`. Existing Fast-mode documentation
is retained. Implementation, verification, v2.27.0 publication and both local
installations are complete. Reuse these checks for unchanged source/dependencies.

## go-quickjs compatibility — AbortSignal lifetime

The v0.39.0 upgrade was deferred after an AbortSignal test required collection
within five seconds. The test now checks cancellation delivery, retention of
active observers, and listener removal according to the DOM specification.
ECMAScript leaves collection timing to the engine. The earlier retention
observations remain available in the
[dependency update record](dependency-updates.md#go-quickjs-v0390-deferred--2026-11-18).

## Latest investigation — OpenAI Fast mode

The [Fast-mode investigation](openai-fast-mode.md) and
[sanitized results](openai-fast-mode-results.json) record the 2026-11-16
configuration, external research, public Go model-service comparison, and
installed v2.26.1 agent verification. The local `openai-chatgpt` configuration
uses `parameters.service_tier: "priority"` with the existing public Responses
endpoint and ChatGPT plan-sharing OAuth. No source change was needed.

In four sequential equal-output runs, `priority` reduced mean total time from
18.643383 s to 13.705151 s; all responses reported `default`. The interpretation
that this echo alone proves Fast inactive is withdrawn. There are only two
samples per mode, with no universal speed or billing-multiplier conclusion.
The installed-agent tool cycle completed with `run_js`, answer `437`, and exit 0.
The [usage guide](../openai.md#fast-mode) documents the existing configuration.
The investigation changed documentation and local provider configuration;
v2.27.0 includes the documentation. Reuse the completed live verification.

## Previous release — v2.26.1 published and installed

The user requested publishing the small built-in instruction change. Annotated
tag `v2.26.1` points to `47710b9e074f93ef4f6587be165ef4e248bcd9f4`; tag object
`aef338d3fbea314b23d73ba3004ceb4564501d97`. The tag is immutable; main includes
the later publication record. JavaScript is now identified as the agent's primary
programming language, including without external instructions and with `--no-inst`.
The initial external-file edit was removed.

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.26.1)
is published, neither draft nor prerelease (ID 180).
[CI run 66](https://forge.harakara.site/littleisland/noe/actions/runs/66) succeeded
(API 247, job 268). All six downloaded binaries pass checksum and build-metadata
verification, including the tag revision and vcs.modified=false. The native
asset passes version, arithmetic, help, and a two-request loopback tool cycle
that verifies the built-in JavaScript guidance without external instructions.

An independent consumer downloads v2.26.1 directly without replacements, matches
the changed source and dependency files to the tag, and verifies the guidance
in Go-hosted parent/child agents and a queued task. Six focused implementation
tests are reused after source comparison; the configured-version unit passes.
No full source/E2E/race suite or local six-target build was repeated. Public API
signatures, execution logic, dependencies, and distribution definitions are unchanged.

Both `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` contain the
verified Linux amd64 asset, SHA256
`8de83a852914d96893920066e47bd24249ca3029fa7f2a9871a8ebda779168aa`.
Both report `noe v2.26.1`; PATH resolves to the first. Previous v2.26.0 copies
and `installation.json` are retained at `/var/tmp/noe-v2.26.1-install-iqifpj6p`.
Runtime verification is reused for the identical installed asset.

Evidence: `/var/tmp/noe-v2.26.1-release-idjbq1j5`. See the
[publication/install checkpoint](../releases/release-checkpoints.md#v2261-preparation-publication-and-installation--2026-11-15).
Publication and both installations are complete. Other hosts, running services,
and noebot were not changed. No required release/install work remains.

## Previous release — v2.26.0 published and installed

The user authorized commit, release and local installation. Implementation
`33f5c39`, release preparation `8a918e3` and preparation record `72cc4c5` are
published. Immutable annotated tag v2.26.0 points to
`72cc4c5e3659d60109d6b9fd99420bca1cb73710`; tag object
`b0eb35fcb63df021c5b34143af96fa37b6d9338c`. Main includes a later publication
record; the release tag is not moved.

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.26.0)
is published, neither draft nor prerelease (ID 179).
[CI run 65](https://forge.harakara.site/littleisland/noe/actions/runs/65) succeeds
(API 246, job 267). All six downloaded binaries pass checksum/build metadata
checks with OpenAI Go SDK v3.98.0, OpenRouter Go SDK v0.9.116, Go 1.27.2,
go-quickjs v0.37.1 / go-intl v0.9.0 and JIT disabled. The native asset passes
seven version/helper/loopback checks, including tool cycles for both Responses
SDKs and OpenRouter Chat. Direct published stdlib/agent consumers pass eleven
checks; all seven changed Go/dependency paths match the tag in each module copy.

Both `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` contain the
verified Linux amd64 asset, SHA256
`da420d03a5f77942e0c40488c5aa535ee182f1e8a6f276c11e41ab1c26126e6c`.
Both report `noe v2.26.0`; PATH resolves to the first. Installation checks pass,
and runtime verification is reused for the identical asset. Previous v2.25.0
copies and `installation.json` are retained at
`/var/tmp/noe-v2.26.0-install-n26nwhi2`.

Release evidence: `/var/tmp/noe-v2.26.0-release-9c__k3in`. Completed implementation
checks at `/var/tmp/noe-sdk-request-a5qnx1o2` are reused; only the CLI version
changed after implementation. No full source/E2E/race suite or local six-target
build was repeated. See the
[publication/install checkpoint](../releases/release-checkpoints.md#v2260-publication-and-installation--2026-11-10).
Publication and installation are complete. Other hosts, running services and
noebot were not changed.

## Previous continuation — provider SDKs and Responses request encoding

The user requested updating both provider SDKs and removing redundant request
JSON generation. On top of `8caefb2`, the checkout selects OpenAI Go SDK v3.98.0
and OpenRouter Go SDK v0.9.116. Go 1.27.2, go-quickjs v0.37.1 and disabled JIT
are unchanged. The [implementation and measurements](agentlib-sdk-request-optimization.md)
are canonical.

Shared request validation now returns normalized effort without encoding the
discarded Chat payload in the Responses path. Existing validation, including
model/cache-key UTF-8 rejection, and public/wire contracts are preserved. In
five alternating benchmark pairs, the synthetic 256 x 4 KiB history reduces
request-construction time by 14.0% and cumulative allocated bytes by 26.8%.
This does not measure model/network latency or whole-agent speed.

Provider and remaining agent/public/bridge/executor suites, focused CLI E2E,
vet and module integrity checks pass. External agent consumers build and run
in checkout and independent module-artifact forms, portable and Go-host modes,
with both new SDK versions selected. Evidence: `/var/tmp/noe-sdk-request-a5qnx1o2`.
Reuse completed checks while source/dependencies match. Publication, installation,
live provider requests and service changes are outside this local continuation.

## Deferred improvement — OpenAI Responses WebSocket continuation

The [improvement memo](agentlib-openai-websocket-idea.md) records a medium-sized
OpenAI Responses change: one connection per conversation, incremental input,
and explicit handling of trim, reconnect, cancellation and connection ownership.
Implementation has not started. OpenCode Go remains on HTTP/SSE; its WebSocket
support is unconfirmed. On resumption, first establish connection and tool
continuation with the intended OpenAI endpoint and authentication mode.

## Previous release — v2.25.0 published and installed

The user explicitly requested commit, release and binary replacement. Engine
integration `c29d466` and release preparation `f0b94b7` are published. Immutable
annotated tag v2.25.0 points to `f3ce20bce50e32b237698d66ec316f5caeaff1a2`;
tag object `e8279e708bf5644fa5df5a8b034382d6316a4bb1`. Main includes a later
documentation-only publication record; the release tag is not moved.

The [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.25.0)
is published, neither draft nor prerelease (ID 178).
[CI run 64](https://forge.harakara.site/littleisland/noe/actions/runs/64)
succeeded (API 245, job 266). All six binaries pass checksum/build metadata
verification, with Go 1.27.2, go-quickjs v0.37.1 / go-intl v0.9.0 and JIT disabled.
The native asset passes nine release checks, including 13 affected behavior
cases in each of main/Worker and node:vm timeout/reuse. Direct published stdlib
and agent consumers pass all eleven checks without replacements or a synthetic
proxy, with eight changed source/dependency paths matched in each module copy.

Both `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` now contain
the verified Linux amd64 release asset, SHA256
`cb97cb017892b3cd29d87b3208c8a425b61eae559b4bd7eab3171a9003975bee`.
Both report `noe v2.25.0`; PATH resolves to the first. Versions, installed hashes,
arithmetic and both authentication-helper help commands pass. Native runtime
verification is reused for the identical asset. Previous v2.24.0 copies and
`installation.json` are retained at `/var/tmp/noe-v2.25.0-install-lqrqy7g4`.

Release evidence: `/var/tmp/noe-v2.25.0-release-t7y1gqoz`.
Implementation evidence is reused after checking 864 source/dependency/reference
paths; only the CLI version changed. No full source/race/SDK suite or local
six-target build was repeated. See the
[publication/install checkpoint](../releases/release-checkpoints.md#v2250-publication-and-installation--2026-11-09).
Publication and installation are complete; no required follow-up remains.
Running services, other hosts and noebot were not changed.

## Previous continuation — go-quickjs v0.37.1 local completion

The user approved the dependency update with JIT disabled and upstream standards
behavior adopted. On top of `fc28b205`, the checkout selects go-quickjs v0.37.1
and go-intl v0.9.0. The [integration and validation record](go-quickjs-v0.37.1-upgrade.md)
is canonical. No release, push, installation or service change is requested.

The engine's nested-loop error is fixed in main, Workers and node:vm. The only
production adapter change explicitly rejects resizable backing in Web Crypto's
shared BufferSource conversion: new out-of-bounds DataView getters otherwise
made invalid input silently hash empty bytes. In-bounds resizable inputs are
also now rejected, as Web IDL requires; copy intended bytes to a fixed
Uint8Array. Error/DOMException stack inheritance and other standards changes
are accepted without WithNodeQuirks. Embedded references and tests agree.

Unit/E2E checks, affected race checks, standalone stdlib/agent consumers,
unmodified jose main/Worker interoperability, production interruption probes
and six disabled-JIT compilation targets pass. Two pre-existing HTTP E2E
expectations contradicted the approved patch method case contract; they were
corrected and pass with both engine versions. Evidence is retained at
`/var/tmp/noe-quickjs-v0371-4cwggjqx`; reuse completed results while source and
dependencies match. The unchanged Iterator.from wrapper closing divergence is
recorded separately in the integration record.

Both installed paths below retain v2.24.0 with go-quickjs v0.32.0/go-intl
v0.8.0. The development binary stays in the evidence directory. General
BodyInit/BufferSource work and the other bounded candidates remain separate.

## Previous session restart checkpoint — 2026-11-09

The current user request is to save state before recreating the session. No new
implementation slice or release is in progress. Publication, both installations
and the publication-record push are complete; no required follow-up remains.

Before this handoff-only update, `main` and the local `origin/main` tracking ref
both pointed to `b3c462e3a1bb6ae6df02b9bd4e96afd227bf0299`, with a clean working
tree. That commit records publication and installation; it is intentionally newer
than immutable tag revision `0ab4e4e`. This checkpoint is a local documentation-only
commit on top, without another push, tag, publication or binary update. The prior
session's verified remote state is retained in
`/var/tmp/noe-v2.24.0-release-n29lthrc/completion.json`; no new remote query was
needed for this checkpoint.

On vm201, both installed executables were rechecked for this checkpoint: they
report `noe v2.24.0` and match the native asset SHA256 below. PATH still resolves
to `/home/agent/.local/bin/noe`. Backups and release evidence remain at the paths
below. Runtime/source suites were not repeated for this documentation change.

To resume, read repository `AGENTS.md`, the [API policy](stdlib-api-policy.md)
and this checkpoint before the historical sections. Reuse the linked implementation
and release evidence when source/dependencies are unchanged. Future implementation
work remains limited to `/home/agent/projects/noe`; simplejs, other hosts, noebot
and service restarts are outside scope. A requested release includes both existing
local installations under the standing instruction.

No next improvement has been selected or started. If the user asks to continue,
choose another bounded, reproducible inconsistency affecting real callers.
Candidates remain multipart field-name/filename escaping and MIME parameters,
BodyInit/BufferSource conversion/error handling, and later BYOB/byte streams or
arbitrary-value cloneForBranch2. These are separate candidates rather than a
combined conformance requirement. Do not restart completed slices, add compatibility
layers or perform an unrelated whole-library audit.

## Previous repository and publication state (v2.24.0)

- Repository: `/home/agent/projects/noe`, branch `main`.
- v2.24.0 includes `66c5703` (Headers/Response), `efa3f82` (Body consumption),
  `48659fe` (tee lifecycle), `f280741` (clone bytes) and `6ca7ec2` (multipart).
- Immutable tag revision: `0ab4e4eb678e3d8614a7adae5e2bcadf7e63a2c1`;
  tag object: `dba177eae65fdb3eafa8f78122c12581350e8006`.
- [CI run 63](https://forge.harakara.site/littleisland/noe/actions/runs/63)
  succeeded (API 244, job 265). The
  [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.24.0)
  is published, neither draft nor prerelease (ID 177).
- All six binaries pass checksum/build metadata verification. The downloaded
  native asset passes eighteen version/contract/example/HTTP/Worker/reference
  checks. Direct published stdlib and agent consumers pass all eleven checks,
  including main/Workers and portable/Go-host modes, without replacements.
- `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` contain the
  verified Linux amd64 asset, SHA256
  `8027239c183ac11cc83236b3a08b3d4a9b8bae265ac4ea149209ab7831c5fc70`.
  Both report `noe v2.24.0`; PATH resolves to the first. Hashes, arithmetic and
  both authentication-helper help commands pass. Runtime evidence is reused
  for the identical installed asset.
- Previous v2.23.0 copies and the installation record are retained at
  `/var/tmp/noe-v2.24.0-install-78clp24q/installation.json`.
- Release evidence: `/var/tmp/noe-v2.24.0-release-n29lthrc`. All 888 selected
  source/dependency paths match the checked implementation apart from the CLI
  version. Completed implementation tests/race/types/reviews/SDK evidence is
  reused; no unrelated full-suite rerun or provider call occurred.
- See the [publication/install checkpoint](../releases/release-checkpoints.md#v2240-publication-and-installation--2026-11-08)
  and [v2.24.0 notes](../releases/v2.24.0.md). No required release/install work
  remains. The Go module stays `/v2`; services, other hosts and noebot were not
  changed. Other target binaries were not executed natively.

The following publication and local-completion sections retain their historical
state and evidence. Their v2.23.0 installation statements describe the earlier
completion points; the current installation is recorded above. Remaining bounded
candidates include full BodyInit/BufferSource conversion, BYOB/byte streams and
multipart name/filename/header handling; they are not release blockers.

## Previous publication state (v2.23.0)

- Repository: `/home/agent/projects/noe`, branch `main`.
- v2.23.0 includes `99f7f4b` (URL/query) and `68d9437` (Request URL/method).
- Immutable tag revision: `a2efaa4de9ffd0368c323a5da8a7802e75ccc9c8`;
  tag object: `16af6cc9e9428de469d73a9e18160dcd3924c7af`.
- [CI run 62](https://forge.harakara.site/littleisland/noe/actions/runs/62)
  succeeded (API 243, job 264). The
  [release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.23.0)
  is published, neither draft nor prerelease (ID 176).
- All six assets pass checksum/build metadata verification. The native asset
  passes thirteen runtime/reference/example/SDK checks. Direct published stdlib
  and agent consumers pass, including main/Workers and portable/Go-host modes.
- `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe` contain the same
  verified Linux amd64 asset, SHA256
  `7b7ff1dffbe40b35339e3f999b7a247442f4e91384104d211b6e226ed7cc4cd9`.
  Versions, hashes, PATH resolution, arithmetic and authentication-helper help
  commands pass. Runtime evidence is reused for the identical installed asset.
- Previous v2.22.0 copies and installation records are retained at
  `/var/tmp/noe-v2.23.0-install-rdk00efo/installation.json`.
- Release evidence: `/var/tmp/noe-v2.23.0-release-rzascld6`. See the
  [publication/install checkpoint](../releases/release-checkpoints.md#v2230-publication-and-installation--2026-11-08),
  [v2.23.0 notes](../releases/v2.23.0.md), and historical
  [v2.22.0 notes](../releases/v2.22.0.md). The Go module remains `/v2`.
- No required release/install work remains. Other hosts, services, noebot,
  real login and provider requests were excluded.

## User decisions to retain

Read the [standard library API policy](stdlib-api-policy.md) first.

- Web standards and usability take priority over Node compatibility. Web
  APIs retain their standard names and semantics; NOE-specific host APIs
  use explicit `noe:` module names.
- Preserve shared native backends, independently selected capabilities,
  Root/Cwd/ReadOnly, and resource ownership. Do not restore duplicate native
  implementations merely to restore convenient method names.
- Explain breaking changes before each new slice. The latest user instruction
  authorizes autonomous local standard-library progress with breaking changes;
  do not repeat compatibility approval prompts within that scope. Choose
  coherent contracts and migrate callers/types/docs/tests together. This is
  not a reason to rename all remaining useful Node utilities without a use case.
- For FS, the user chose removal of all four old imports without adapters.
- For process/I/O, the user chose the contract below and removal of
  `node:child_process`, `child_process`, `node:process`, and `process` imports
  without adapters. Global `process` is retained. Its module form is now
  the named `process` export; the default export is the module namespace.
- **noebot is handled independently by the user.** Do not investigate, edit,
  or test it for this work. An earlier read-only FS audit and
  [migration memo](noebot-noe-fs-migration.md) are available if requested.
- Documentation and explanatory source text are English; user replies may
  be Japanese. Follow AGENTS.md, including reuse of completed validation
  when the tested source and dependencies have not changed.
- A release includes installation of the verified native asset at both local
  executable paths above, unless the user explicitly limits the request.
  Do not ask for separate installation approval. Preserve previous copies,
  replace atomically, and verify hashes/version/PATH; reuse runtime results
  for the identical asset. Do not restart running services under this rule.

## Multipart boundaries and text values local completion

The user approved both selected improvements after `f280741`: preserve inline
boundary-like field/file data and normalize outgoing text-field CR/LF to CRLF.
The [contract and verification](stdlib-multipart.md) is canonical. Baseline
`before--fixtureafter` was truncated to `before`; delimiter recognition now uses
MIME lines, padding and closing syntax. Preamble/epilogue and chunk splits work.
File bytes, trailing line breaks and original FormData entries remain unchanged;
incoming text is preserved. Request/Response, fetch and noe:http share the path.
The example, embedded reference and main/Worker consumers agree.

Focused multipart, existing form/blob and receive-body ownership tests pass.
Real HTTP uploads are decoded by Go's MIME parser; fetched/server input generated
by Go's multipart writer retains inline markers and binary file bytes. The same
contract passes on Deno 2.9.7 and the development CLI. Catalog/lint/vet and checkout
and standalone module-artifact consumers pass, with source continuity recorded.
Unchanged type, stream/clone/transport and JSON SDK evidence is reused using source
fingerprints. No unrelated full-package, race or SDK suites were repeated.
The scoped diff was checked against primary MIME/HTML specifications and these
independent implementations. Evidence: `/var/tmp/noe-multipart-e_ykurvl`.

Local implementation, verification and commit are complete; all four prior commits
are preserved. Both installed paths remain v2.23.0 above. No push, release,
installation, service, simplejs or noebot change occurred. Field-name/filename
escaping, wider MIME header parsing, malformed-payload rejection, incremental
multipart parsing and broader BodyInit/BYOB work remain separate candidates.
Reuse completed checks for unchanged code/dependencies.

## Body clone byte isolation local completion

The user authorized a bounded next improvement after `48659fe`, preserving all
three prior commits and limiting work to this repository and local commits. The
[contract and verification](stdlib-body-clone-bytes.md) is canonical. Baseline
raw-chunk mutation or buffer transfer corrupts/detaches sibling Body clone data.
Request/Response clones now copy ordinary Uint8Array backing buffers before either
branch receives data, preserving full buffer contents and subview metadata.
Shared memory remains intentional; public tee retains its existing chunk identity.
The shared tee lifecycle and native backends remain. A private per-runtime factory
supports either installer order, pure byte consumers without WebAPIs and close
cleanup, without publishing a mode or factory. References/examples/consumers agree.

Both affected stdlib packages, focused race, catalog/lint/vet and seven CLI checks
pass. Actual Worker port transfer, incoming/fetched native HTTP clones, prior tee
cleanup and finite replay are covered. The prepared MCP SDK Unicode fixture passes
unchanged with no real provider call. Checkout and standalone module-artifact
main/Worker consumers pass; runtime/declaration source continuity is recorded.
Unchanged type evidence is reused; unrelated package-wide suites were not repeated.

The bounded independent review found no required finding. It also independently
verified exceptional cleanup rejection and captured-intrinsic copy behavior.
Evidence: `/var/tmp/noe-body-clone-bytes-xp2univ6`.

Local implementation, verification, review and commit are complete; `66c5703`,
`efa3f82` and `48659fe` are preserved. Both installed paths remain v2.23.0 above.
No push, release, installation, service, simplejs or noebot change occurred.
Full BodyInit/BufferSource/error conversion, arbitrary-value cloneForBranch2,
resizable-buffer metadata and BYOB/byte-stream controllers remain separate bounded
candidates. Reuse completed checks for unchanged code/dependencies.

## Stream tee lifecycle local completion

The user authorized a scoped next improvement after `efa3f82`, preserving both
earlier commits and limiting work to this repository and local commits. The
[contract and verification](stdlib-stream-tee.md) is canonical. Baseline tee
resolved the first branch cancellation before cleanup and delivered stale buffered
data after source error. Cancellation callers now share source cleanup/rejection,
ordered reasons and source-terminal completion. Errors discard unread branch data;
accepted pending reads keep their chunk. Demand and ordinary chunk identity remain.
Request/Response clone uses this same corrected path. References, example and
main/Worker consumers are updated.

Both affected stdlib packages, focused race, catalog/lint/vet and six CLI checks
pass, including real HTTP clone consumption and the unchanged prepared MCP SDK
Unicode fixture. Native cancellation releases the request context and closes a
blocked reader once. Checkout and standalone module-artifact main/Worker consumers
pass; runtime/declaration source continuity is recorded. Type validation is reused;
unrelated package-wide suites were not repeated.

A bounded independent review found one P2 in pending-read ordering. It is fixed
through an internal read-request helper preserving public read promise behavior,
with sync/next-microtask and no-reader regressions. The single fix-only re-review
confirms resolution and actual CLI/reference behavior. Evidence:
`/var/tmp/noe-stream-tee-1rb7gg8o`.

Local implementation, verification, review and commit are complete. `66c5703` and
`efa3f82` are preserved; both installed paths remain the v2.23.0 asset above.
No push, release, installation, service, simplejs or noebot change occurred.
BodyInit/BufferSource conversion, Fetch cloneForBranch2 byte isolation and
BYOB/byte-stream controllers remain separate bounded candidates, not a combined
completion requirement. Reuse completed checks for unchanged code/dependencies.

## Fetch body consumption local completion

The user authorized a concrete stdlib improvement after `66c5703`, with local
commit only and no push/release/install/service or other-project changes. The
[contract and verification](stdlib-body-consumption.md) is canonical. Baseline
reproductions showed finite helper reads bypassing reader locks and cancellation,
bytes results modifying clone storage, and non-byte chunks silently becoming
zeros. Helpers now read one current stream, distinguish locking from disturbance,
validate/copy chunks and retain producer errors. Finite input/clone/transfer
preserves native Content-Length/replay; unusable server responses enter onError
before sending headers. References, example and main/Worker consumers are updated.

Both affected stdlib packages, focused final units/race, catalog/lint/vet, actual
CLI contract and seven example/reference/SDK checks pass. Exa's 43 stub checks
and the prepared MCP SDK Unicode echo fixture pass without real provider calls or
fixture changes. Checkout and standalone module-artifact main/Worker consumers
pass; runtime/declaration source continuity is recorded. Unchanged type evidence
from `66c5703` is reused; unrelated full suites were not repeated.

A bounded independent review found two P2 regressions at the new buffering await:
missed immediate abort and late Request-header capture. Both are fixed, covered
for direct/clone/transfer and confirmed by the single fix-only re-review. Evidence:
`/var/tmp/noe-body-consumption-mxrejb5s`.

Local implementation, verification, review and commit are complete. The original
`66c5703` commit is preserved. Both installed paths remain the v2.23.0 asset above.
No push, release, binary installation, service, simplejs or noebot change occurred.
Full BodyInit/BufferSource and generic tee/scheduling conformance remain outside
this bounded correction; reuse completed checks for unchanged code/dependencies.

## Headers and Response local completion

The user approved both next improvements after v2.23.0 installation. The
[contract and migration](stdlib-headers-response.md) is canonical. Header inputs,
private lists, live iteration and cookie separation are corrected. Response
construction/static validation, readonly metadata, immutable error/redirect/fetch
headers and native clone metadata are implemented. Shared HTTP byte conversion,
HEAD/null-body cleanup and private server/101-upgrade factories retain existing
transport authority and ownership. Types, references, examples and main/Worker
Go consumers are updated.

Seven-package tests, focused race, types/catalog/lint/vet, nine CLI/reference /
example/SDK/reference-comparison checks and checkout/module-artifact consumers
pass. The prepared MCP SDK loopback fixture remains unchanged. A bounded review
found one P2 in no-Loop HTTP 205 handling; it is fixed, covered by a real payload /
limit regression and confirmed in the single fix-only re-review. Factory order /
lifetime, all byte values and null-body zero-read/one-close behavior were also
independently checked. Evidence: `/var/tmp/noe-headers-response-j6pkokoa`.

Local implementation, verification, review and commit are complete. No push,
release or installation is included. Both executable paths remain the verified
v2.23.0 asset above; reuse completed implementation checks on a later release.
Browser header/CORS/cache guards, full Body/BufferSource and broader Request /
signal conformance remain outside this bounded slice. Noebot/services are excluded.

## v2.23.0 URL and Request publication (historical)

The user requested publication and both local installations after the two local
slices. Publication/installation are complete. Reuse implementation and release
evidence for unchanged source and dependencies. The verified native asset is
`/var/tmp/noe-v2.23.0-release-rzascld6/assets/noe-linux-amd64`.

The subsequently approved Headers/Response continuation is complete locally above.
Full IDNA/IP / Windows file-URL, URLPattern grammar and broader Request/Body/signal /
browser-policy gaps remain outside the completed slices. Future stdlib work should
follow concrete caller needs and the API policy.

## Request URL and method completion (v2.23.0)

URL/query correction `99f7f4b` and Request correction `68d9437` are published and
installed in v2.23.0. Request URL/method behavior is described in
[its contract](stdlib-request-inputs.md). Shared URL parsing and method validation,
readonly private metadata, outbound transport snapshots and private incoming HTTP
initialization are implemented. Both installed executables contain v2.23.0.

Seven-package units, focused race, types/catalog/lint/vet and actual CLI contract /
example/reference checks pass. The existing MCP SDK loopback example passes with
its prepared bundle unchanged and no external service. Checkout and standalone
module-artifact main/Worker consumers pass; 225 runtime/declaration paths match.
A bounded independent review found no required finding and independently verified
both installer orders, incoming raw TRACK metadata/body clone/transfer, bridge
privacy and clean shutdown. Implementation, validation, review and local commit
are complete. Full Request/Headers/Body/signal and browser-policy gaps remain outside
this slice; see the canonical scope. Implementation evidence is reused for v2.23.0.
Evidence: `/var/tmp/noe-request-inputs-u_xbfrv4`.

## URL normalization and query encoding completion (v2.23.0)

The user authorized this continuation after v2.22.0 installation. The
[contract and boundaries](stdlib-url-encoding.md) is canonical. Component UTF-8
encoding, encoded dot segments, supported relative/setter transitions, private
URL state, stable linked query identity and form conversion/live iteration are
implemented. Types, references, example and main/Worker consumers are updated.

Final seven-package tests, focused race, types/catalog/lint/vet, actual CLI and
external checkout/module-artifact consumers pass, including main/Worker and Fetch
form helpers. Runtime comparisons cover six constructor and twelve setter cases
plus live query behavior; primary-only differences are retained in the contract.
Review found two P2 issues (rootless pathname dot removal, primitive pair inputs)
and one P3 (conversion precedence). All were fixed, along with reentrant setter
record lookup and primary sequence error behavior. One fix-only re-review confirms
no remaining findings in the fixes. Source continuity is recorded with the final
changed-source snapshot. Evidence: `/var/tmp/noe-url-encoding-87ffe6i1`.

This originally local continuation is now published and installed in v2.23.0.
Implementation checks/reviews remain reusable. IDNA/IP/full file-URL and URLPattern
grammar replacement are outside this normalization/encoding slice.

## Compression-interface and URLPattern completion (v2.22.0)

The user approved both next improvements. The
[contract and verification](stdlib-compression-urlpattern.md) is canonical.
Public declarations, reference pages, the route/compression example and main/Worker
consumer helpers are updated. The URLPattern input/baseURL implementation and
its single fix-only independent re-review are complete. Three P2 findings were
fixed: constructor string defaults, omitted credential password and relative
leading double slashes. Shared path normalization retains empty segments.

Compression review found three P2 issues in the initial implementation: shared
BufferSource acceptance, forbidden gzip/zlib header acceptance, and writes settling
before decoder validation. All three were fixed. Native writes now wait for codec
progress; validated header prefixes allow byte-at-a-time input without waiting
forever for the next write. Bounded output backpressure, cancellation and the
existing cumulative output limit are retained.

All seven affected packages, focused race, public types/catalog/lint/vet and actual
CLI primary/common/example/reference checks pass on the corrected native source.
The candidate matches Deno 2.9.7 on ordinary route/base cases, all three formats,
invalid writes and shared-buffer rejection. The single compression fix-only
re-review confirms all findings resolved, including progress/EOF/error interaction,
byte-at-a-time input, empty final writes, optional gzip headers and cleanup wakeups.
Checkout and standalone module-artifact consumers build/run successfully, including
main/Worker helpers; exact runtime/declaration source continuity is recorded.
Evidence: `/var/tmp/noe-compression-pattern-4xda37jx`.

Local implementation, verification and bounded reviews are complete. The retained
compiler/URL backend does not claim full pattern grammar or IDNA conformance; see
the canonical contract's boundaries. Reuse completed checks for unchanged source
and dependencies when a release is requested. The preceding local abort/text-stream
slice is committed at `edb5e73`; both continuations are after v2.21.0.

This originally local slice is now published and installed in v2.22.0. Its
implementation evidence above is reused. No services or noebot were changed.

## Abort-interface and text-stream completion (v2.22.0)

The user approved both next improvements. The
[contract and verification](stdlib-abort-text-streams.md) is canonical.
Implementation, validation and the bounded review follow-up are complete locally.
This originally local slice is now published and installed in v2.22.0. The
implementation evidence below is retained and reused for release verification.

Controllers expose branded readonly private signals; AbortSignal's public
constructor is illegal. Default abort/timeout reasons are AbortError/TimeoutError
DOMExceptions. timeout validates Web IDL conversion before allocation and accepts
0..2^53-1 after truncation, with staged internal deadlines over the existing Loop
queue to avoid ordinary timer/duration overflow. Public clearTimeout cannot
cancel them. Existing timer liveness and execution-scope cleanup are retained.
Legacy WebAPIs without a Loop supports synchronous abort and explicitly rejects
timeout TypeError. onabort preserves object-valued slots and registration order.
The shared handler correction also serves EventSource and WebSocket.

Text streams compose the existing TransformStream and UTF-8 codecs. Metadata /
endpoints are branded readonly getters, the encoder retains split UTF-16 pairs,
and the decoder requires BufferSource chunks and exposes fatal/ignoreBOM.
No new dependency, capability or Go Profile field is added. Public types,
reference pages, examples and main/Worker consumer helpers agree.

All seven affected packages, focused race, types/docs/lint/vet, actual CLI
primary/common/example/reference checks and checkout/standalone-module consumers
pass. The previous v2.21.0 binary reproduces the defects; ordinary cases match
Deno 2.9.7, with primary-only receiver/arity assertions preserved separately.
Evidence: `/var/tmp/noe-abort-text-streams-o4yke3sm`; its `noe` is a development
binary, not an installation. Source/consumer continuity is recorded there.

An independent bounded abort/timer review found two P2 issues: JavaScript's
safe-integer bound for 64-bit EnforceRange, and inert object-valued onabort slots.
Both were fixed and a single fix-only re-review found no material residual in
the fixes. The parent reviewed text-stream internals; that independent review
excluded them. Reuse the completed checks for unchanged source/dependencies
when a release is requested.

## Local UTF-8 decoder and EventTarget continuation

The user approved both next improvements. The
[decoder/listener contract](stdlib-decoder-events.md) is canonical for this slice.
The preceding slice is committed at `a5a52ed`; this correction is `2e7228f`.
Both are now published and installed in v2.21.0. The implementation-stage
evidence below is retained and reused for release verification.

Completed work covers UTF-8 replacement boundaries, streaming/BOM/fatal state,
BufferSource/options conversion, private decoder metadata, and shared event
listener identity/capture/once/passive/signal behavior. Worker globals use the
same listener records. No extra encoding family, DOM tree or host authority is
added. Evidence is retained at `/var/tmp/noe-decoder-events-uagwfg5_`.

All seven affected stdlib/profile/runtime/CLI packages, focused race, public
positive/negative types, reference catalog, lint/vet and the actual CLI example
pass. Checkout and standalone module-artifact consumers build and run, including
the main/Worker helper. The development binary is retained in that evidence
directory; use the current release asset above for published behavior. The previous local binary reproduces the
original UTF-8/BOM, duplicate/removal/signal/passive defects. The candidate matches
the primary expected comparison output. Deno differs on capture phase order and
synthetic abort removal; those are explicit reference differences, not weakened
NOE assertions.

The parent reviewed the decoder implementation and its focused tests. A bounded
independent EventTarget review found one private-abort early-check defect in
AbortController/timeout; it was fixed and independently rechecked during that
review. No actionable listener finding remains. The review did not include
TextDecoder internals or broader AbortSignal contracts. Source continuity and
publication/install boundaries are recorded in the evidence summary. Reuse
these results for unchanged source/dependencies when a release is requested.

## Local encoding, User Timing and CustomEvent

The user approved all three comparison follow-ups: correct TextEncoder.encodeInto,
implement useful Performance entries/query/clear methods, and add CustomEvent.
See the [contract](stdlib-web-basics.md). This slice is now included in the
published and installed v2.21.0 release; the evidence below records its earlier
implementation stage.

Implementation and verification are complete locally. The new encoding,
CustomEvent and Performance regressions fail against v2.20.0. Affected unit
packages, focused race, types/docs/lint/vet, actual CLI example/reference,
legacy installation without a Loop and checkout/module-artifact Go consumers
pass. Main/Workers have independent timelines and require no extra capability.
See `/var/tmp/noe-web-basics-ivf40e59` for source, command and runtime evidence.

A bounded independent review found three Performance binding defects; all
were fixed with regressions. One fix-only re-review found a residual default
option conversion through an ordinary object. The parent corrected defaults
for mark/measure/standalone marks, verified baseline failures and final focused
race, and aligned optional method arities. No further independent re-review of
those final defaults/arity adjustments is claimed. The consumer artifact
predates only that small Performance adjustment; 314 runtime paths were checked, with only that adjustment differing from the
consumer artifact. Exact continuity and targeted verification are recorded.

The development candidate is `/var/tmp/noe-web-basics-ivf40e59/noe`. Its common
fixture matches Deno 2.9.7; primary-specification deviations are separately
recorded, including Deno's undefined default CustomEvent detail versus the
specified null. Do not weaken standard behavior to reproduce those deviations.

PerformanceObserver, resource/navigation timing, new Timeline id/navigationId,
browser DOM trees, full EventTarget capture/passive/signal options, and more
TextDecoder encodings remain outside scope. Existing Node-like opaque Event
cloning is retained; new CustomEvent/Performance objects are non-serializable.
No release, push, installation, service or noebot change is part of this local
slice. Reuse the recorded checks for unchanged paths when release is requested.

## Previous release: v2.20.0 Web Crypto

The user explicitly requested release and placement on 2026-11-08. The verified
Web Crypto implementation `6c8a23d` plus error-order fix `2e8a197` is now
published and installed at both local executable paths above. No required
release or placement work remains. See [release notes](../releases/v2.20.0.md).

Release evidence: `/var/tmp/noe-v2.20.0-release-el4vn8lo`. Clean candidate
`a6b3bc7` passes the release build/metadata, version unit, embedded-doc catalog,
seven native checks and unmodified jose main/Worker/Node interoperability.
All 312 runtime/dependency/reference paths match the verified implementation
except version/availability wording; release preparation adds no runtime logic
or dependency change. See the
[preparation checkpoint](../releases/release-checkpoints.md#v2200-preparation--2026-11-08).

The immutable tag revision `6a2891d` is a documentation-only successor. Its
release is ID 173, neither draft nor prerelease. CI run 59 built all six targets
and checksums without repeating implementation suites. Downloaded assets pass
all hashes/metadata with vcs.modified=false. Native contract/review/example /
reference checks and the jose SDK fixture pass; main and Worker each run 27
checks, and deterministic tokens match Node in both directions. External
stdlib/agent modules fetch v2.20.0 directly, pass verification and consumer
execution, and match all 17 changed Go/JS/TS paths in the immutable tag.

Both installed paths match the published hash and version, with PATH resolution
and authentication-helper help verified. Previous v2.19.0 executables are
retained under `/var/tmp/noe-v2.20.0-install-9cx42on9`. Publication and placement
are complete; do not move the tag or repeat unchanged source suites.

## Local Web Crypto continuation

The user approved: existing Web Crypto contract correction, standard API gap
inventory, then real SDK validation. This work is implemented and verified
locally after v2.19.0, with no new algorithm family or Profile capability.
See the [contract, gaps and results](stdlib-webcrypto.md).

- Supported SHA/HMAC/PBKDF2/HKDF operations now use private snapshotted key
  state, independent operation usages, non-extractability, standard BufferSource
  handling and errors, cached readonly attributes, and native asynchronous
  computation with execution/Worker cancellation and joined cleanup.
- Original verify-only signing and extractability regressions fail on the
  earlier source. Prototype-hook metadata regression also fails on the earlier
  facade and passes with null-prototype private records and own-property copies.
- Affected unit packages, focused race, types/docs/lint/vet, public Go consumers
  from checkout and source artifact, and actual CLI examples pass. The jose
  6.2.15 SDK is unmodified: HS256/384/512 JWT/JWS, claim/signature rejection,
  main/Worker execution, and two-way Node interoperability pass. SDK happy paths
  also passed old v2.19.0, so SDK success alone is not conformance evidence.
- The initial reviewer stopped during automatic screening. A subsequent
  user-requested pi review of `6c8a23d` completed with `opencode-go/glm-5.3`
  and thinking `max`. The parent rejected two recalled-specification claims
  using primary text and runtime probes, and accepted one low-severity
  deriveKey error-precedence issue. Reports and dispositions are at
  `/var/tmp/noe-webcrypto-pi-review-dodw0o1o`.
- The follow-up checks base-key algorithm/deriveKey usage before the target
  get-key-length operation. The baseline-failing regression covers missing
  usage and algorithm mismatch, while a permitted key retains TypeError for
  zero HMAC target length. Focused Web Crypto/legacy subtle tests, lint, native
  build and CLI review cases pass; no independent fix re-review is claimed.
- Remaining gaps are explicit: key generation; JWK/SPKI/PKCS8 formats;
  encryption/wrapping/public-key algorithms; complete Crypto/SubtleCrypto IDL
  shape; CryptoKey structured cloning. Actual SDK probes confirm generation,
  CryptoKey JWK export, and AES-GCM JWE gaps. Do not treat this as complete jose
  or Web Crypto support.

Original evidence: `/var/tmp/noe-webcrypto-46m8xyzx`. Error-order follow-up
evidence and the current development candidate are at
`/var/tmp/noe-webcrypto-derivekey-qgsnbji4` (`noe` executable); installed
executables now contain verified v2.20.0 as recorded above. The implementation
task originally excluded publication and placement; the subsequent release
request authorized and completed both. Reuse results for unchanged code/dependencies.
Other hosts, noebot changes, service restarts, real login and application-provider
requests remain excluded.

## Published and installed v2.19.0 Web Storage

The user explicitly authorized releasing Storage implementation `dfa497e` and
updating both existing vm201 executable paths, including commits, push, tag,
Forgejo assets, verified backups, placement checks, and work records. Other
hosts, service restarts, and noebot remain outside scope.

Implementation verification is complete at
`/var/tmp/noe-web-storage-bvqxqjs1`. Affected units, focused race, CLI
process/Worker/example E2E, types/docs/vet/lint, and checkout/module-artifact
Go consumers pass. The review's prototype descriptor getter deadlock was
fixed, with a baseline-failing regression and a clear fix-only re-review.
See the [Web Storage contract](stdlib-web-storage.md).

Release evidence is at `/var/tmp/noe-v2.19.0-release-pmyv5yje`. All 309
implementation runtime/dependency/reference paths match except the exact CLI
version and availability text in three embedded reference pages. No runtime
logic or dependency changes are included in release preparation. Reuse the
implementation evidence; CI only builds six assets/checksums and publishes.
Publication verification and both installations are complete; the installed
binaries now contain the verified v2.19.0 asset.

Clean release candidate `885af1f` passes its CGO-disabled release build,
version unit, embedded-doc catalog, and seven native Storage/version/example
checks. Metadata is clean and retains the pinned engine/Intl/no-JIT settings.
See the [preparation checkpoint](../releases/release-checkpoints.md#v2190-preparation--2026-11-07).
The immutable documentation-only successor is `4e6721d`. All six downloaded
assets, direct published consumers, and seven native checks pass. Both vm201
paths are updated with verified backups. No required release or install work
remains; future stdlib work should follow concrete caller needs.

## Published and installed v2.18.0

- The user explicitly requested publication and local installation. Clean
  candidate revision: `666116dee34fa0b6d9fc4242f72132b4ac1ca5d3`.
  Runtime logic/dependencies match the verified UDP checkpoint; only the CLI
  version and two embedded-reference availability sentences changed.
- Candidate build/metadata, version unit, affected docs, and five focused native
  checks (version/arithmetic/TLS/UDP/docs) pass. The completed race/E2E, public
  module artifacts, and six-target implementation builds are reused.
- Evidence: `/var/tmp/noe-v2.18.0-release-ur4u1vbf`. See the
  [preparation checkpoint](../releases/release-checkpoints.md#v2180-preparation--2026-11-07).
  The immutable tag points to the documentation-only successor `51f08bc`.
  Release ID 171 is published, neither draft nor prerelease; CI run 57
  (API 238, job 259) succeeded.
- All six downloaded checksums, target/dependency metadata, and clean VCS
  markers pass. Unlike previous releases, all six report vcs.modified=false.
  Downloaded Linux amd64 passes the five native release checks. Public stdlib
  and portable/Go-host agent consumers fetch v2.18.0 directly, run, and pass
  go mod verify; all 27 changed source/declaration paths match the tag.
- Both local binaries were atomically replaced and verified against the
  published checksum/version. PATH, arithmetic, and both auth-helper help
  checks pass. Previous v2.17.0 copies and installed evidence are at
  `/var/tmp/noe-v2.18.0-install-ltin8afa`. No services or noebot were changed.

## Completed UDP datagram sockets (v2.18.0)

See the [contract and evidence](stdlib-udp.md),
[Go embedding guide](../go-embedding.md#udp-datagram-sockets), and
[round-trip example](../../examples/low-level/README.md#udp-datagram-round-trip).

- New `noe:sockets.bind({network: "udp", host, port, signal?})` returns a
  DatagramSocket with address, send, receive, shared async close, and async
  disposal. Stream connect/listen and their return types remain unchanged.
  Packets preserve binary/text/empty payloads and remote source endpoints.
- Send snapshots Uint8Array bytes before asynchronous work; size/routing limits
  follow the OS. Receive uses a 65,536-byte buffer and rejects receive errors
  or a full buffer instead of exposing a possible partial packet.
- Each signal owns only its bind/send/receive operation. Send/receive use
  separate direction gates, joining the cancellation callback and clearing its
  deadline before the next operation. DNS lookup is cancellable. Socket close
  cancels operations and joins native I/O; Host/Worker cleanup also reclaims
  bind results queued before owner-thread handoff.
- Reuses RawSockets selection and native Host workers/resource ownership;
  no additional Go field, capability grant, or dependency. No implicit FS,
  Fetch, HTTP, or WebSocket access. UDP reliability/retry/multicast APIs are
  not introduced by this slice.
- Verified packet boundaries/snapshots/source addresses, empty and maximum
  IPv4 packets, hostname destination selection, IPv6 loopback, operation
  cancellation isolation, close/disposal/port reuse, Worker/runtime cleanup,
  native late bind/blocked write/full-buffer cases, and affected race checks.
  Types, lint, docs, vet, CLI example, and checkout/standalone-module consumers
  pass. Consumers compile with CGO disabled for all six release targets.
  A bounded independent review found no actionable production issue.
- Evidence, source fingerprints, and development executable:
  `/var/tmp/noe-udp-mkdxtl0z`. v2.18.0 publication and installation are complete;
  use the completed verification for unchanged source.

## Completed raw TLS sockets (v2.18.0)

See the [contract and evidence](stdlib-raw-tls.md),
[Go embedding guide](../go-embedding.md#raw-tls-sockets), and
[round-trip example](../../examples/low-level/README.md#raw-tls-round-trip).

- `noe:sockets.connect/listen` accepts `network: "tls"`, reusing the existing
  Connection/Listener, native ownership, Web Streams, and disposal backend.
  Connect and accept publish connections after TLS authentication. Listener
  close cancels pending handshakes and undelivered results, while delivered
  connections keep independent ownership.
- Clients use system roots/hostname verification by default, with optional
  explicit `ca`/`serverName` and client identity PEM. Listeners take `cert`/`key`
  PEM or a Go host server configuration. TLS fields reject before dial/bind
  when invalid or conflicting with authoritative host configuration, without
  returning supplied PEM in diagnostics. No implicit FS/HTTP/WebSocket grant.
- `Modules.RawSockets` stays bool. New `Modules.RawSocketsTLS` configures
  `stdlib.SocketTLSOptions{Client, Server, HandshakeTimeout}` without selecting
  sockets. Configurations are cloned for profiles/runtimes/Workers/listeners;
  Go referenced objects remain immutable in use. Host ALPN is preserved.
  External unkeyed Modules literals must move to named fields.
- Writer close sends TLS close_notify; read cancellation stops local delivery,
  writer abort and full close interrupt the appropriate transport operations.
  A review found that TLS Read can wait to write a protocol alert behind an
  application writer, so read cancellation must not join that native read.
  A deterministic regression failed before the correction; final race checks
  and the bounded re-review pass. Full close still joins owned native I/O.
- Public tests cover trust/hostname failures, mTLS and host snapshots, option
  validation/capability isolation, listener and Worker cleanup, AbortSignal
  reason/ownership transfer, and handshake timeout. Native tests cover queued
  authenticated results, callback context cancellation, and blocked I/O.
  Affected race, CLI example, types, docs, lint, and vet pass. Public consumers
  run against checkout and isolated module artifact with CGO disabled, and
  compile for all six release targets. No dependency changed.
- Evidence, review repro, source manifest, and development executable:
  `/var/tmp/noe-raw-tls-940je7qo`. Reuse this implementation evidence when
  preparing a future release if source/dependencies remain unchanged.

## Published v2.17.0

- Clean candidate revision: `e7d8f5e418eba434d5d131dc31a2b9931669b7b3`.
  This changes version and documentation only after the verified HTTPS/WSS
  implementation. The default CLI version is v2.17.0. Public download/module
  instructions now target the authorized v2.17.0 release.
- The [release notes](../releases/v2.17.0.md) describe cert/key, host TLS,
  capability/cleanup behavior, and the keyed Go ServeOptions migration.
  Both READMEs and the release index identify v2.17.0.
- Implementation source continuity, configured-version unit test, a clean
  CGO-disabled release-flags build, metadata, and four native smoke checks
  pass. Full source suites and six-target consumer builds were reused rather
  than repeated. Evidence: `/var/tmp/noe-v2.17.0-release-yk3xb7im`.
- See the [preparation checkpoint](../releases/release-checkpoints.md#v2170-preparation--2026-11-07).
  The immutable annotated tag points to `438f0bf`; only documentation differs
  from the clean candidate. Release ID 170 is published, not draft/prerelease.
- All six downloaded checksums/build metadata pass. The Linux amd64 asset
  passes version/arithmetic, HTTPS validation/redaction, bundled docs, trusted
  HTTPS health/JSON, HTTP/1.1 ALPN, WSS text/binary/close, interruption cleanup,
  and port reuse. Public stdlib and portable/Go-host agent consumers fetch
  v2.17.0 directly without replacements, run, and pass go mod verify. All 17
  changed source/declaration paths match the tag in both downloaded modules.
- Publication verification is complete. The publication checkpoint and
  `/var/tmp/noe-v2.17.0-release-yk3xb7im` retain metadata, assets, and logs.
  Both installed copies now match the verified v2.17.0 asset. Installation
  checksum/version/PATH, arithmetic, and both authentication-helper help checks
  pass; previous v2.16.0 copies remain backed up. No service restart or noebot
  change was performed.

## Completed HTTPS/WSS listener addition (v2.17.0)

See the [contract and evidence](stdlib-https.md),
[Go embedding guide](../go-embedding.md#https-listeners),
and [HTTPS/WSS example](../../examples/http/README.md#https-and-wss-server).

- `serve({cert, key, ...}, handler)` accepts nonempty PEM strings as a pair.
  Invalid/mismatched input fails synchronously before Allow or bind, without
  including PEM material in diagnostics. Reading files is explicit `noe:fs`
  work; inline credentials grant no additional capabilities.
- `stdlib.ServeOptions.TLS *tls.Config` selects host-configured HTTPS, with
  Certificates/GetCertificate/GetConfigForClient. JavaScript credentials
  conflict with host TLS. Profile/runtime/Worker/listener copies snapshot
  configuration; referenced certificate/key objects and pools remain shared
  and immutable in use. External unkeyed ServeOptions literals must use fields.
- TLS listeners advertise HTTP/1.1, including callback-selected configurations.
  HTTPS request/server URLs and WSS upgrades use the existing HTTP, body,
  close/disposal, socket, and forced-cleanup backends. No new dependency or
  implicit FS/Fetch/WebSocket grant was added.
- HTTPS/HTTP, WSS binary/text/clean close, validation-before-bind, host TLS
  snapshots/callback ALPN, Worker inheritance/termination, stalled-handshake
  cancellation, and real CLI example tests pass. Race validation passes for
  the new cases. Public checkout and standalone-module consumers run, with
  CGO-disabled builds for all six release targets. Types, embedded reference,
  example lint, and affected-package vet also pass.
- One existing queued-WebSocket race test initially failed because Eval may
  drain the opening notification before the test pauses owner delivery. Its
  handshake response is now gated until Eval returns; the focused race test
  passes. This changes only test synchronization, not socket behavior.
- Evidence and the fresh CLI candidate are under
  `/var/tmp/noe-https-vm9c6p5e`. Reuse the successful results for unchanged
  runtime source/dependencies; the initial aggregate race failure and focused
  correction are retained there. Noebot and live credentials were excluded.

## Completed WebSocket connected close and interruption correction

See [contract and migration](stdlib-websocket-closing.md).

- Native transport Close interrupts a blocked writer without taking its
  serialization mutex. Concurrent closes still wait for the single native
  close. Idle writers observe context cancellation as well as queue signals.
- Established close remains synchronous at the API boundary and enters
  CLOSING immediately. It flushes earlier accepted sends, sends one close
  frame, and allows five seconds for the frame exchange. Peer-initiated
  closing discards unsent data and prioritizes the response after an
  in-flight frame. Runtime/execution/Worker force cleanup stays independent.
- `close()` now sends an empty frame; `close(1000)` sends an explicit normal
  status. Close events report the first peer code/reason, with 1005 for an
  empty frame and 1006/empty reason when no peer close arrived. `wasClean`
  requires successful close frames in both directions before native cleanup.
  Diagnostics remain on the error event rather than the close reason.
- Invalid close payloads and fragmented/oversized control frames fail instead
  of being labelled clean. Local closing has a serialized native reader that
  progresses while the JS owner is busy. Native completion stops the deadline
  before owner publication; an in-flight read/drain retains the first peer
  result even if a failure callback arrives earlier.
- The same global/factory/upgrade class, grants, native transport, and
  capability selections remain. No public Go field, dependency, or new JS
  method was added. Current docs/types and CLI/public-consumer fixtures
  reflect the changed default wire payload and completion behavior.

## Connected WebSocket validation and evidence

Validation is complete. Evidence: `/var/tmp/noe-websocket-close-apjtaav1`.

- A deterministic unread-pipe write barrier reproduced the baseline native
  deadlock; the fixed native tests and race checks pass. Seven public
  regressions also reproduced old behavior at detached `248e74a`. A separate
  baseline full-suite pass is incidental evidence, not a requirement to
  repeat every unchanged test for this correction.
- Eight public regressions cover delayed ACK and FIFO sends, empty no-code
  close, actual peer ACK, abrupt EOF, missing-reply timeout, simultaneous
  distinct peer results, and blocked-send cancellation in main and Worker.
  Peer fixtures hold unread payloads behind explicit cleanup barriers.
- Native owner-paused tests cover close before another receive, ordinary
  data queued before the ACK, and failure during an in-flight peer read.
  Existing opening, header/TLS, binary, and capability tests also pass.
- Final affected native/core/public tests pass with the race detector.
  Real CLI run/eval/Worker/fixture-agent modes and independent checkout/
  module-artifact Go consumers pass, including authenticated Blob exchange
  and a clean empty peer close. No platform/dependency change requires
  repeating the prior six-target builds.
- TypeScript fixtures, embedded catalog/reference checks, vet, and whitespace
  checks pass. Evidence includes command logs/JSON, verification and source
  manifests, baseline source, and independent-consumer artifacts.
- Independent review found an intermediate busy-owner timeout and a weak
  cancellation fixture; both were corrected. The same 5.5-second busy-handler
  reproduction now reports the peer's code/reason and clean true. The drain
  handoff, failure ordering, and force cleanup were re-reviewed with no
  remaining actionable finding. Initial/final reproduction notes are saved.
- Candidate: `/var/tmp/noe-websocket-close-apjtaav1/noe`, not installed.
  No noebot work, push, release, executable replacement, or service restart
  was performed.

## Completed WebSocket opening lifecycle correction

See [implementation and migration](stdlib-websocket-lifecycle.md).

- Closing during CONNECTING now cancels outbound dialing/handshake and
  rejects opening on the owner. Error precedes unclean close (1006), and
  both handlers observe CLOSED. Later results cannot reopen or deliver
  messages; messages are suppressed outside OPEN.
- The opening timeout covers TCP/TLS/HTTP together. Context cancellation
  interrupts a connected peer's blocked HTTP handshake, so execution and
  Worker cleanup do not wait for the configured handshake timeout.
- Completed handshakes remain owned while queued for owner delivery,
  including legacy loops without an execution scope. Scoped cleanup and
  active-socket hooks retain the shared native backend and Go-only force
  cleanup. Closing a reserved upgrade removes its token before attachment.
- Close arguments now use unsigned-short clamp conversion, permitted code
  checks, and the 123-byte UTF-8 reason limit. Invalid calls throw before
  changing state, including calls on CLOSING/CLOSED sockets. Callers must
  stop sending reserved/out-of-range codes or oversized reasons.
- This opening checkpoint retained the former established-close policy.
  The newer connected correction above replaces its default code 1000 and
  short drop allowance. No capability, public Go field, or dependency was
  added by either correction.

## WebSocket lifecycle validation and evidence

Validation is complete. Evidence: `/var/tmp/noe-websocket-lifecycle-P6J6DU`.

- A detached `3997dc0` checkout reproduced both CONNECTING close and
  execution cancellation waiting on a held HTTP handshake. Each failed
  within a bounded test and released its peer during cleanup. A separate
  deterministic test reproduced a successful handshake queued before
  close leaking the loop hold. These failures are fixed in the current tree.
- Public regression tests pass for held-response close/cancellation,
  Worker termination while opening, close validation in OPEN/CLOSED, and
  reserved-upgrade close before attachment. Core tests cover a completed
  handshake queued before explicit close or borrowed execution cleanup.
- Existing WebSocket/TLS/custom-header/binary and noe:http tests pass;
  affected core/public tests also pass with the race detector. Real CLI
  run/eval/Worker/fixture-agent modes cover immediate close and validation.
- Separate checkout and independent module-artifact public Go consumers
  build and run with CGO disabled. They include immediate CONNECTING close
  and argument validation. Prior six-target builds remain reusable: there
  are no dependency or platform-specific changes in this correction.
- TypeScript fixtures, embedded API catalog, vet, and whitespace checks
  pass. Bounded independent static review of cancellation, delivery,
  ownership, reservations, and validation found no actionable finding.
- Command logs/JSON, `verification.json`, and `source-manifest.json` record
  the final evidence. `baseline/` and `baseline-checkout/` preserve the
  comparison source. No push, release, installed-binary replacement,
  running service restart, or noebot work occurred.

## Completed Serve limits and lifecycle slice

See [implementation and migration](stdlib-serve-lifecycle.md) and the current
[embedded reference](../../internal/apidocs/content/noe-http.md).

- Request body overflow now rejects with `RangeError` and
  `code: "ERR_HTTP_BODY_TOO_LARGE"`. Exact-bound bodies succeed after actual
  EOF is verified with at most one extra probe byte. Zero retains the 32 MiB
  default and negative now means unlimited instead of an empty body.
- Uncaught overflow produces 413 before response headers. `onError` can
  supply another response. Once response streaming starts, overflow fails
  that transfer rather than turning a prefix into successful completion.
- HWM0 demand, bounded native reads, data/terminal-error ordering, GET/HEAD,
  Expect: 100-continue, early responses without implicit drains, and input
  cancellation/cleanup remain on the existing shared backend.
- `server.close()` now returns one shared `Promise<void>`, resolving to
  undefined after cleanup. It closes handler admission immediately and
  waits off the JS owner, allowing active handlers and timers to finish.
  The existing five-second graceful allowance and forced fallback remain.
- `server[Symbol.asyncDispose]()` delegates to close. `await using` cleans
  up on normal and exceptional scope exit. Runtime/execution/Worker force
  cleanup remains independent of a pending graceful close.
- Initiate close and return a Response from a shutdown handler; await close
  outside its own handler/response producer. Upgraded WebSockets keep their
  separate ownership. No closeSync alias or public Go field is added.
- NOE callers, public types, current guides/bundled reference, auth helper,
  HTTP examples, agent-server shutdown, and external consumers are migrated.
  Older phase/release records retain their original contracts. Noebot was
  not investigated, edited, or tested.

## Serve validation and evidence

Validation is complete. Evidence: `/var/tmp/noe-serve-policy-bOYsbk`.

- Full `internal/stdlib` and public `stdlib` suites, affected module-map,
  composition, execution, runtime, and CLI packages. Focused public tests
  cover shared Promise/undefined completion, active handler/timer progress,
  handler-initiated close, port reuse, normal/exceptional disposal, the
  graceful deadline, and cancellation during close.
- Receive tests cover actual EOF/overflow, negative/unlimited reads,
  collector/stream RangeError and code, default 413/custom onError, transfer
  abort after headers, data/terminal errors, and cancelled Expect probes.
- Relevant real-CLI Serve/HTTP/WebSocket/EventSource/docs E2E, Worker/fixture
  agent paths, targeted race checks, agent-server normal/graceful/SIGINT
  cleanup, auth-helper help, TypeScript/API catalog/lint/vet all passed.
- `consumer/` contains checkout and independent module-artifact consumers
  with CGO disabled and six release-target builds. The consumer exercises
  async disposal, receive overflow, and a handler completing its response
  after initiating close. After this runtime snapshot, standalone reference
  member headings were added; only docs/catalog tests changed and were
  checked separately with a fresh candidate. Do not repeat native consumer
  cross-builds solely for those documentation additions.
- The first focused lifecycle check exposed incorrect void-promise encoding
  (nil becomes null and zero Value becomes numeric zero in this engine).
  Capturing actual global undefined on the owner fixed it; the focused
  recheck and full public suite passed. No unresolved failure remains.
- Bounded independent static review found no actionable finding in graceful/
  force overlap, owner-thread hooks and Promise settlement, handler/body I/O
  joining, cap probing, cancellation, or streamed-response failure.
- `verification.json` records commands and resolutions;
  `source-manifest.json` records the final working-tree hashes. `baseline/`
  preserves the prior HTTP artifact source for this slice's comparison.

The Serve candidate is `/var/tmp/noe-serve-policy-bOYsbk/noe`, including the
final bundled close/disposal details; the newer WebSocket candidate above
supersedes it. It is not installed. The process/HTTP
and earlier native filesystem evidence below remain reusable for unchanged
implementation. No push, release, installed-binary replacement, or running
service restart was performed.

## Completed HTTP/WebSocket slice and response corrections

See [HTTP implementation and migration](stdlib-noe-http.md),
[Fetch limit correction](stdlib-fetch-body-limit.md), and the
[embedded host reference](../../internal/apidocs/content/noe-http.md).

- `noe:http` now exposes only host helpers, with no default/fetch export:
  Serve selects `serve`; WebSockets selects `createWebSocket`; both also
  select `upgradeWebSocket`. Fetch-only does not install this module.
- `node:http`, bare `http`, and installed global serve/upgradeWebSocket are
  removed without adapters. Bare `http` can be import-mapped; reserved
  prefixes remain independent. Standard Fetch, Request/Response, WebSocket,
  EventSource, and Streams stay global.
- Custom handshake headers now use synchronous
  `createWebSocket(url, {protocols, headers})`. It returns the same WebSocket
  class in CONNECTING state, using the existing validation/snapshot,
  authorization, TLS, events, native backend, and execution cleanup.
- The standard constructor has its two-argument surface. Its old third
  argument no longer supplies headers. Default binaryType is now `"blob"`;
  callers requiring raw buffers explicitly set `"arraybuffer"`.
- A final data-flow check found existing Blob sends were text-coerced. They
  now synchronously enter the native binary queue through the built-in Blob
  byte storage, preserving payload snapshots and message order. Default-Blob
  client/server echo plus a following text message is tested. File inherits
  the same supported path.
- Fetch response overflow now rejects in buffered/no-loop and streaming
  paths, instead of succeeding with a prefix. Exact cap is allowed after
  actual EOF; the check probes at most one extra byte, does not trust
  Content-Length, and releases the owned response. Zero stays 32 MiB and
  negative stays unlimited. Abort during the boundary wait releases the peer.
- Go options, dependencies, command/filesystem backends, and WebSocket native
  transports were unchanged by that slice. The subsequent Serve slice below
  replaces its former request-prefix cap and synchronous close contract.
- NOE's callers, hidden instructions, authentication helper, examples,
  declarations, references, and public consumers are migrated. Historical
  phase/release text keeps its original contracts.

## HTTP/Fetch validation and evidence

Validation is complete. Evidence: `/var/tmp/noe-http-policy-8FsuKH`.

- Individual command JSON/logs and `verification.json` cover core/public
  standard-library suites, affected integration packages, TypeScript/API
  catalog/lint/vet, selected HTTP/Serve/WebSocket/EventSource/docs E2E,
  targeted race checks, affected agent-server scenarios, auth help, and
  standalone bundled docs. New tests cover all eight capability selections,
  standard Blob/ArrayBuffer delivery, header-factory identity/validation,
  exact/over-limit reads and cancellation while the EOF probe is blocked.
- Initial full-suite failures were stale test bindings/import concatenation
  and a former docs wording assertion. Focused final rechecks passed; other
  successful tests were reused rather than repeating complete suites.
- The final Blob-send correction passed the WebSocket-focused tests,
  targeted race check, and real-CLI four-mode header E2E. An independent
  bounded static review and one narrow Blob-send re-review found no blocker.
- `consumer-final/` is the final checkout/module-artifact consumer snapshot,
  including authenticated binary Blob echo, with CGO disabled and all six
  release-target builds. The earlier `consumer/` is intermediate evidence.
- `source-manifest.json` records the final working-tree hashes. It includes
  the previously completed process migration, whose code is preserved.

The final fresh candidate is
`/var/tmp/noe-http-policy-8FsuKH/noe-final`; the earlier `noe` candidate predates
Blob-send correction. Neither is installed. Do not test new APIs with `./noe`
or an installed binary unless rebuilt. No external provider or noebot test
was run. Unchanged native filesystem/process results from earlier slices
remain reusable.

## Completed process and standard I/O slice

See [implementation, migration, and verification](stdlib-noe-process.md) and
[embedded API reference](../../internal/apidocs/content/noe-process.md).

- One `noe:process` module is installed if ProcessInfo, Stdio, or Commands
  is selected. With none selected it is absent. All three capabilities
  remain independently selectable, including in Workers.
- Commands exports `exec`, `execFile`, `execFileSync`, `execSync`, `spawn`,
  and `spawnSync` with their existing signatures, results, environment/cwd,
  authorization, timeout, output limits, and child ownership.
- Stdio exports the same `stdin`, `stdout`, and `stderr` byte Web Streams.
  Workers retain immediate stdin EOF and configured output destinations.
  Closing stream endpoints does not close borrowed host readers/writers.
- ProcessInfo exports named `process`, identical to global `process`.
  Arguments, environment snapshot, metadata, clocks, exit/exitCode,
  nextTick, events, and Worker exit behavior remain. With Stdio selected,
  process stream properties are the same named stream instances.
- The default object contains the selected named exports. Metadata is at
  `default.process`, not `default.env` or `default.cwd`; commands do not
  become properties of global `process`.
- All four legacy imports are removed without adapters. Bare `process` and
  `child_process` can now be import-mapped. `node:`/`noe:` prefixes remain
  reserved independently, including removed names.
- `internal/stdlib/process_module.go` composes metadata/captured commands;
  `internal/noestdlib` completes the same module with the native live-child
  and stdio adapters before user imports. No native backend, public Go
  configuration field, or dependency changed.
- NOE callers, hidden libraries/instructions, auth helpers, examples, public
  Go consumers, types, and current references are migrated. The MCP spike's
  NOE transport is migrated; its Node server keeps Node imports. Historical
  release/phase records retain their original contracts.

## Process validation and evidence

Validation is complete for this slice. Local evidence:
`/var/tmp/noe-process-policy-6fHylF`.

- Individual JSON/log files and `verification.json`: full core stdlib and
  native-I/O suites, public stdlib suite, affected integration/API catalog
  packages, selected real-CLI/Worker/fixture-agent process-I/O E2E, five
  affected offline libraries, affected example scenarios, auth-helper help,
  standalone bundled docs, lint, and vet.
- All eight capability selections verify exact exports, namespace/global
  identities, and removed imports. Existing permission, cwd/environment,
  cancellation, borrowing, Worker, disposal, and explicit-helper checks pass.
- `consumer/`: checkout and standalone module-artifact public consumers ran
  with CGO disabled. The artifact consumer compiled for all six release
  targets. Dependencies are unchanged from the completed FS slice.
- TypeScript positive/negative fixtures and the embedded API catalog suite
  passed. The initial integration failure was an export-inventory wording
  mismatch in the new docs; the inventory was fixed and the full runtime
  suite passed. No unresolved runtime failure remains.
- Independent bounded static review found no core-composition blocker.
- `source-manifest.json` records the final working-tree source hashes.

The fresh temporary candidate is
`/var/tmp/noe-process-policy-6fHylF/noe`. It is not installed. Do not use
`./noe` or an installed executable as evidence for these unreleased APIs
without rebuilding. The official MCP SDK spike was not rerun; its transport
change is an import replacement. Noebot was not investigated or validated.

Reuse completed results for unchanged code. Do not rerun all unit/E2E or
long-running checks merely for a local commit, version bump, or release
instruction.

## Completed filesystem slice

See [implementation and verification](stdlib-noe-fs.md) and the
[embedded reference](../../internal/apidocs/content/noe-fs.md).
Only `noe:fs` is registered, with direct async operations, explicit Sync
helpers, concise FileHandle `read`/`readAt`/`write`/`writeAt`, options-based
`open`, and iterator-only watching. All four old FS imports are removed.
Native ownership, positional/append behavior, Root/Cwd/ReadOnly, shutdown,
partial-I/O errors, and borrowed Go filesystem views remain as documented.
The complete FS evidence remains at `/var/tmp/noe-fs-policy-aj2_zwmi`;
process naming changes do not invalidate unchanged native filesystem tests.

## Next continuation

The filesystem/process/HTTP entrance migrations, Fetch response-overflow and
Blob-send corrections, Serve limits/lifecycle, WebSocket opening
cancellation/close validation, and connected closing/blocked-send cleanup
are included since v2.16.0. HTTPS/WSS listeners are included since v2.17.0;
raw TLS and UDP are published in v2.18.0, with assets and public modules
verified. Both local executable paths now contain v2.21.0, including Storage.
No required runtime blocker remains in these approved slices. Future releases
include local installation without
a separate approval prompt; running-service restarts remain separate.

The user asked to keep continuation focused on standard-library improvements.
Release-output metadata cleanup is housekeeping, not a new stdlib milestone.
Its one-line `/dist/` ignore fix is committed at `acb1ee2`; evidence is at
`/var/tmp/noe-ci-provenance-28dxjsmx/verification.json`. It applies to future
builds and does not change the published v2.17.0 artifacts. v2.18.0 uses that
correction and all six artifacts have clean VCS metadata. The user then
approved raw TLS connections/listeners and then UDP in roadmap phase 11. Both
first shipped in v2.18.0 and remain in installed v2.21.0. This completes
the roadmap's core networking additions; multicast/connected UDP are separate
possible extensions. Keep next-step work on stdlib rather than automatically
starting release preparation.

Remaining Node utilities, Buffer, and process metadata methods are
use-case-driven work. Avoid wholesale rename churn merely to eliminate Node
names. Useful existing contracts can remain until a concrete migration is
justified. The latest permission allows local breaking changes without
another compatibility prompt, while preserving noebot/publication/install
boundaries. Prefer concrete caller evidence for the next implementation.
The requested v2.19.0 publication and installation are complete. Keep
continuation focused on concrete standard-library needs. A version or release
instruction alone is not a reason to repeat successful implementation suites.
The existing Web Crypto correction and SDK validation above are complete
locally. Additional algorithms/formats and WebSocketStream remain use-case driven.

Reuse the completed results for unchanged source/dependencies. A version,
commit, or release instruction alone is not a reason to repeat all unit,
E2E, race, or consumer cross-builds. Use the latest fresh temporary candidate
for source-only APIs; installed executables still describe their own release.

## Other already completed or deferred work

- EventSource is a standard global with reconnection/cancellation and shared
  Fetch ownership; see [implementation](stdlib-eventsource.md).
- SQLite uses the approved asynchronous `noe:sqlite` API; see
  [implementation and limitations](stdlib-sqlite.md).
- Web Crypto's existing contracts are corrected locally as above. Further
  expansion and WebSocketStream remain use-case driven. The
  broader [roadmap](stdlib-roadmap.md) applies under the newer policy.
- The former Fetch response-prefix improvement candidate is now fixed and
  verified; see the correction above. The old exploratory probe at
  `/var/tmp/noe-api-direction-7odu19wj/probe.go` is historical evidence, not
  a current unresolved failure.
