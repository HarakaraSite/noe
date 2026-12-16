# NOE release checkpoints

[README](../../README.md) · [Development guide](../development/README.md) · [Release notes](README.md) · [Release profile](../../.forgejo/release-profile.yml) · [Release workflow](../../.forgejo/workflows/release.yml)

The release contract is stored in `.forgejo/release-profile.yml`. Its `version: 2` is a schema version; the first application release is `v1.0.0`.

The `v1.0.0` evidence below refers to the listed release commits. It predates the [stdlib migration](../archive/increment-12.md) and does not validate or distribute the stdlib migration. Release-specific checks are recorded separately. See the migration record for local checks and the [API reference](../api.md) for current behavior.

## Distribution gate

Release work follows **local changes → tests → release verification → light CI**.
Necessary heavy source tests finish before release preparation. Reuse valid
implementation evidence for unchanged source and dependencies. Release
verification is normally light and expands only for actual affected behavior.
The commands below are a reference toolbox, not a mandatory repeated full suite.

CI checks out the selected tag, builds the six distribution binaries with CGO
disabled, creates SHA256SUMS and uploads them. It does not repeat local source
tests, E2E, race or vet. Manual dispatch can publish an existing selected tag;
the uploader uses the checked-out source commit rather than the workflow's
branch commit.

Since the user's standing instruction on 2026-11-07, a release also includes
local installation after publication verification. Install the verified native
asset at `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`, retaining
the previous copies and replacing each path atomically. Check installed hashes,
versions, and PATH resolution, and record the installation evidence. Reuse the
runtime checks already passed by the identical asset. No separate installation
approval is needed. Running-service restarts and noebot changes are separate.

The uploader creates a non-draft Release within the existing repository visibility; it does not make a private repository public. Failed gates or builds must leave their output in native Actions logs and must not publish Release assets.

The `v1.0.0`, `v1.1.0`, `v1.2.0`, `v1.3.0`, `v1.3.1`, `v1.3.2`, `v1.3.3`, `v1.4.0`, and `v1.5.0` Releases have been published through this workflow; see their validation records below. A successful cross-build verifies compilation; runtime and terminal behavior on macOS, Windows, and arm64 have not been tested here.

## Reference checks before tagging

Use existing implementation results first. Select additional commands below only when actual changes require them; record the checked source and reason. The reference host is VM201 (Linux amd64, Go 1.27.2, C toolchain):

```sh
CGO_ENABLED=1 go test -race ./internal/... ./stdlib/... ./agent/... -count=1
go test -tags=e2e ./... -count=1
go test -tags=slow_integration ./agent -run '^TestGoClientLongModelAndToolWait$' -count=1
go vet -tags=e2e ./...
(
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0 go list -export ./... >/dev/null || exit
done
)
```

These are reference-environment checks, not generated workflow steps. E2E includes the actual CLI, local HTTP and file operations, agents, and cancellation/cleanup. REPL and its PTY checks were removed after v1.8.0; the historical evidence below retains the checks performed for those releases. Race requires a C toolchain. No system-package installation is added to the release workflow to run these checks.

The six-target check uses `go list -export ./...` to compile every package, including main packages, and their dependencies into Go's build cache without linking or producing distribution binaries. Unlike this check, `go build ./...` still links main packages in temporary storage even when it does not save the results. The loop stops on the first failure and returns its nonzero status; the subshell prevents a pasted command from exiting an interactive shell. This is compilation evidence only, intended to catch platform-specific compile errors before tagging. Linking and distribution binary generation happen in the tag-triggered workflow (see Distribution gate). Do not build the six distribution artifacts in the reference environment.

If the reference environment's temporary directory is small or nearly full, create a directory on a filesystem with space (`mkdir -p /var/tmp/noe-gotmp`) before setting `go env -w GOTMPDIR=/var/tmp/noe-gotmp`. The compile-only check still uses temporary compilation space and the build cache. Linking during normal builds or tests needs more temporary space than the final binary size, and an ENOSPC during linking otherwise looks like a source failure.

Before the first authorized v2 publication, also run the external consumer checks
in the [Go embedding guide](../go-embedding.md). After the actual v2 tag and
module are published, create a clean module outside the checkout, run
`go get forge.harakara.site/littleisland/noe/v2/stdlib@<published-v2-tag>`, and
build and run the example without a local replacement or synthetic proxy. Record
the selected module and engine versions. Local artifact checks do not establish
that the published module can be downloaded.

## v1.0.0 preparation — 2026-10-12

Code revision checked: `cba739ef9f6de6dee4c0b866bf95aefa93a7f634`, before adding the release profile and this document. Local environment: VM201, Linux amd64, Go 1.27.2.

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./...` | Passed |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| `go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `go vet -tags=e2e ./...` | Passed |
| All six target builds with `CGO_ENABLED=0`, `-trimpath`, and `-s -w -X noe/internal/cli.Version=v1.0.0` | Passed |
| Built Linux amd64 binary: `--version` | `noe v1.0.0` |

Forgejo environment checks:

- The instance at `https://forge.harakara.site` reports `16.0.3+gitea-1.22.0`.
- `littleisland/noe` has Actions enabled. Its visible runner is `shirushi-runner`, with the `ubuntu-latest` label.
- The same instance's successful [hayami release run](https://forge.harakara.site/littleisland/hayami/actions/runs/44) and its workflow confirm the checkout/setup-go/release action references and Release context expressions used in the profile.
- Native log retrieval returned HTTP 200 for `/api/v1/repos/littleisland/hayami/actions/runs/133/logs` (ZIP) and `/api/v1/repos/littleisland/hayami/actions/jobs/153/logs` (text).
- Go's [download metadata](https://go.dev/dl/?mode=json&include=all) includes the Go 1.27.2 Linux amd64 archive required by setup-go.

At profile preparation, NOE had no Actions runs, so Go 1.27.2 setup and Release upload in NOE's own workflow were still unverified. No secret value is stored in the profile, and no additional PAT secret is configured.

The static profile defines gates and commands; it does not assert that later revisions have passed. Add a new evidence entry for subsequent releases or changes to the checked code or build configuration.

## Workflow generation — 2026-10-12

`.forgejo/workflows/release.yml` was rendered from the confirmed profile using the `apply-forgejo-go-release-profile` skill template. All placeholders were replaced. Reference checks remain outside the workflow, and the Release upload runs only after successful gates and builds.

| Local workflow validation | Result |
| --- | --- |
| YAML structure and correspondence with the profile | Passed |
| `actionlint` | Passed with only the unsupported `forgejo` context diagnostic excluded |
| Temporary copy with `forgejo.*` replaced by equivalent `github.*` for expression linting | Passed; the actual workflow retains `forgejo.*` |
| `bash -n` for every `run` step | Passed |
| All `run` steps executed in a temporary source copy, with the tag expression resolved to `v1.0.0` | Passed: unit tests, vet, and all six builds |
| Exact artifact list, `SHA256SUMS` verification, and Linux amd64 `--version` | Passed; version is `noe v1.0.0` |

Checkout, setup-go, and Release upload require the actual Forgejo run and were not executed by this local validation. Shellcheck is not installed in the reference environment; shell validation used Bash syntax checks and execution of the generated commands.

## v1.0.0 Release validation — 2026-10-12

- Annotated tag: `v1.0.0`, pointing to `e3f59cb219aca2880ea5db052a6188048282e4a9`.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/1): succeeded (API run ID 179, job ID 200).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.0.0): published, neither draft nor prerelease.

The actual runner set up Go 1.27.2, passed the CGO-free unit tests and vet gate, built all six targets, and uploaded the binaries and `SHA256SUMS` with the automatic workflow token. No additional Release secret was needed.

After publication, all seven assets were downloaded from the Release. The six binary hashes matched the published `SHA256SUMS`. The downloaded Linux amd64 binary returned `noe v1.0.0` for `--version` and `2` for `eval 'console.log(1 + 1)'`, both with exit code 0 and empty stderr. This verifies the distributed Linux amd64 binary in addition to the earlier local and CI builds.

The remote tag was checked against the workflow's commit SHA. This validation record is committed after publication; it does not move or replace the release tag.

## v1.1.0 preparation — 2026-10-16

Checked source revision: `3195e83ae525ace96f6204c0495d74e5c8a2411f`. The checks ran against the same source immediately before that commit. This preparation entry is a documentation-only follow-up; the release tag includes it without changing the checked application code. Environment: Linux amd64, Go 1.27.2, with a C toolchain for race and Linux PTY support.

This release enables the full pinned go-quickjs stdlib and removes the `noe` JavaScript global. Existing scripts require migration; see the [v1.1.0 release notes](v1.1.0.md) and [API migration table](../api.md#旧apiからの移行).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| `go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `go vet -tags=e2e ./...` | Passed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.1.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Linux amd64 binary `--version` | `noe v1.1.0` |
| Linux amd64 binary: stdlib timer, Fetch/serve presence, removed `noe` global | Passed; `undefined function function` |

The existing tag-triggered Forgejo workflow remains the distribution gate. Its result and the downloaded Release assets are verified separately after publication. Cross-builds verify compilation; runtime and terminal behavior on macOS, Windows, and arm64 were not tested locally.

## v1.1.0 Release validation — 2026-10-16

- Annotated tag: `v1.1.0`, pointing to `a06fe533365cf261b4775292b2f2198c023a460f`. This contains the checked source revision and the preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/2): succeeded (API run ID 180, job ID 201).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.1.0): published, neither draft nor prerelease. Its description matches the committed [release notes](v1.1.0.md), including the removed `noe.*` APIs and migration guidance.

The actual workflow passed the CGO-free test and vet gates, built all six profile targets, and uploaded the six binaries plus `SHA256SUMS`. All seven assets were then downloaded from the Release. Every binary hash matched the published checksum file.

The downloaded Linux amd64 binary returned `noe v1.1.0` for `--version`. An evaluation importing `timers/promises` and waiting on its timer confirmed the removed `noe` global and the available Fetch/server APIs, printing `undefined function function` with exit code 0. The peeled remote tag was checked against the workflow commit SHA.

This verification record is committed after publication. It does not move or replace the `v1.1.0` tag. The local repository-root `./noe` was also rebuilt with version `v1.1.0`.

## v1.2.0 preparation — 2026-10-16

Checked source revision: `55bbbe4f94e1510c47375c21ee0c99e2db140280`. The checks ran against this source immediately before the commit. This preparation entry is documentation-only; the tag includes it without changing the checked application code. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support.

This release adds the OpenRouter-backed `noe:agent` module, generated JavaScript execution, autonomous repair, parallel child agents, file-based credentials, and opt-in execution tracing. README versions, the default CLI version, and version expectations in unit/E2E tests are updated to `v1.2.0`. See the [release notes](v1.2.0.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| `go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `go vet -tags=e2e ./...` | Passed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.2.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Built Linux amd64 binary `--version` | `noe v1.2.0` |
| Built Linux amd64: lazy agent import/create plus Fetch/server presence and removed `noe` global | Passed; `function function function undefined`, no model request |
| README/example/release-note relative links and `git diff --check` | Passed |

Full local command/output records and build artifacts are under `/tmp/noe-v1.2.0-release-rasoucsy/`. The repository-root `./noe` was updated from the checked Linux amd64 binary.

The [increment 13 implementation record](../archive/increment-13-implementation.md) documents per-slice and whole-feature reviews and real OpenRouter aggregate/repair/parallel acceptance. A further live run of `try-agent.js` edited README.md and reread the result without human intervention: 28.294 seconds, exit 0, seven model calls and seven successful JS executions. Its task, trace, output, before/after README, diff, and verification are under `/tmp/noe-readme-agent-spse4kwn/`. These observations used the explicitly authorized OpenRouter key and `deepseek/deepseek-v4.1-flash`; no further live API call was needed for this version/documentation-only release preparation.

The existing tag-triggered Forgejo workflow remains the distribution gate. Its result and the published assets are checked separately after publication. macOS/Windows/arm64 native execution remains unverified; successful cross-builds are compilation evidence.

## v1.2.0 Release validation — 2026-10-16

- Annotated tag: `v1.2.0`, pointing to `32e031102506b10c40b55f204b49974412fbbaa5`. This contains the checked source revision and the preparation record above. The peeled remote tag matches this workflow commit.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/3): succeeded (API run ID 181, job ID 202).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.2.0): published, neither draft nor prerelease (Release ID 117). Its description matches the committed [release notes](v1.2.0.md).

The actual workflow set up Go 1.27.2, passed the CGO-free unit-test and vet gates, built all six profile targets, and uploaded the binaries plus `SHA256SUMS`. All seven assets were downloaded after publication, and all six binary hashes matched the published checksum file.

The downloaded Linux amd64 binary returned `noe v1.2.0` for `--version`, `2` for an arithmetic evaluation, and `function function function undefined` for lazy `noe:agent` import/create plus Fetch/server and removed-global checks. All three exited with 0 and empty stderr; the agent check did not make a model request. Downloaded artifacts and verification records are under `/tmp/noe-v1.2.0-published-izk96800/`.

This verification entry is committed after publication and does not move or replace the `v1.2.0` tag. The repository-root `./noe` was updated to the verified published Linux amd64 binary. macOS/Windows/arm64 native execution is still unverified.

## v1.3.0 preparation — 2026-10-17

Checked source revision: `0c87d0fbb20fd06b69771ef0509da0058bedfde5`. The checks ran against this application source immediately before the commit; the final source-tree adjustment was removal of a trailing blank line in a validation document. This preparation entry is documentation-only. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support.

This release includes managed agent lifecycle/control and qjs REPL integration since v1.2.0, plus structured decisions, OpenCode Go, OpenAI SDK/ChatGPT credentials, configurable providers and a model catalog, and richer execution diagnostics. Both READMEs now explain credential registration, root startup, results and failures, child inheritance, concurrency, keepAlive, control commands, and observation. The public agent API breaks compatibility with v1.2.0; see the [release notes](v1.3.0.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| `go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `go vet -tags=e2e ./...` | Passed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.3.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Built Linux amd64 `--version` and arithmetic evaluation | `noe v1.3.0` and `2`, exit 0 |
| Lazy agent/decision/auth imports, Fetch/serve, removed global, and OpenAI catalog | Passed without provider requests |
| External ChatGPT helper `help` under the built binary | Passed, exit 0, empty stderr |
| Changed Markdown relative links, JSON files, gofmt, and staged diff whitespace | Passed |

Local command/output records, checksums, and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.0-release-n3m2z62v/`. The Linux amd64 binary is 47,739,040 bytes with the release flags. Native runtime behavior on other targets remains unverified.

Existing live acceptance evidence is recorded in [agent controls](../development/agent-control-openrouter-validation.md), [decisions](../development/decision-openrouter-validation.md), [OpenCode Go/provider configuration](../development/provider-config-validation.md), and [OpenAI](../development/openai-implementation.md). The live ChatGPT tests used refreshed existing credentials; fresh browser registration and the OpenAI API-key route were fixture-tested. No further external model request was made during this release preparation.

The tag-triggered Forgejo workflow remains the distribution gate. Publication and downloaded assets are verified separately after tagging.

## v1.3.0 Release validation — 2026-10-17

- Annotated tag: `v1.3.0`, pointing to `68f1f298b6b5ba95659429b3f613fa665baa37db`. The peeled remote tag matches the successful workflow commit; this includes the checked source and preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/4): succeeded (API run ID 185, job ID 206).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.3.0): published, neither draft nor prerelease (Release ID 119). Its description matches the committed [release notes](v1.3.0.md).

The actual workflow passed its CGO-free test/vet gates, built all six profile targets, and uploaded the binaries plus `SHA256SUMS`. All seven assets were downloaded after publication; every binary hash matched the published checksum file.

The downloaded Linux amd64 binary passed four smoke checks with exit 0 and empty stderr: `--version` returned `noe v1.3.0`; arithmetic evaluation returned `2`; lazy agent/decision/auth imports, Fetch/serve, removed-global, and OpenAI catalog checks passed; the external ChatGPT helper displayed its help. No model provider request was needed. The helper's versioned download URL was also checked against the committed JavaScript. Downloaded artifacts and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.0-published-82a__6s7/`.

The repository-root `./noe` is now the verified published Linux amd64 binary. This documentation-only verification commit follows publication without moving the tag. Native runtime behavior on macOS, Windows, and arm64 remains unverified.

## v1.3.1 preparation — 2026-10-17

Checked source revision: `1451a6272a9175f90ee3c7b0d9a3608f8a182ea2`. Checks ran against the same application and test source immediately before this commit. The cross-builds preceded a test-only cancellation-fixture adjustment; application code remained identical. This preparation entry is documentation-only. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support.

This release updates go-quickjs from v0.25.3 to v0.27.0. Compatibility was checked through v0.26.0 first, with full unit/CLI/REPL E2E success for both versions using separate modfiles. The qjs-derived five input files and MIT license are byte-for-byte identical upstream across all three versions; NOE keeps the existing source snapshot and provenance. `Workers.Max: -1` preserves the existing unlimited Worker count. See the [release notes](v1.3.1.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed after the test adjustment below |
| `go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `go vet -tags=e2e ./...` | Passed |
| 65 concurrent JavaScript Workers, followed by termination | Passed in unit/E2E and race runs |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.3.1` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Built Linux amd64 `--version` and arithmetic evaluation | `noe v1.3.1` and `2`, exit 0 |
| Lazy agent/decision/auth imports, Fetch/serve, removed global, OpenAI catalog, and auth helper help | Passed without provider requests |
| Built binary dependency information | Contains go-quickjs v0.27.0 |
| Changed Markdown relative links, gofmt, and staged diff whitespace | Passed |

The initial concurrent checks had one race-run test failure: `TestObserveAgentWaitYieldsToJSAndIsCancelledWithEvaluation` reached its 150 ms deadline before its timer fired; no data race was reported. The test passed in isolation. Its deadline included host initialization, although its purpose is to prove observer waiting yields to JavaScript and respects evaluation cancellation. It now cancels from the timer callback once that behavior is observed, with a five-second timeout guarding a blocked loop. After this test-only change, all five checks were rerun and passed. Initial failure logs are retained under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.1-release-bdp3e1ix/first-attempt/`.

Final command/output records and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.1-release-bdp3e1ix/`. The Linux amd64 binary is 47,960,224 bytes with the release flags. No external model API was called. Publication and downloaded assets are verified separately after tagging; native runtime behavior on other platforms remains unverified.

## v1.3.1 Release validation — 2026-10-17

- Annotated tag: `v1.3.1`, pointing to `b94b275ed6e382d80c20ec6c6a74646ca81ea5f3`. The peeled remote tag matches the successful workflow commit and includes the checked source and preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/5): succeeded (API run ID 186, job ID 207).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.3.1): published, neither draft nor prerelease (Release ID 120). Its description matches the committed [release notes](v1.3.1.md).

The workflow passed its CGO-free test/vet gates, built all six profile targets, and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded; all six binary checksums matched the published file.

The published Linux amd64 binary passed four smoke checks with exit 0 and empty stderr: version (`noe v1.3.1`), arithmetic (`2`), lazy agent/decision/auth imports with Fetch/serve and the OpenAI catalog, and the external ChatGPT helper's help command. Its embedded Go build information confirms `github.com/go-quickjs/go-quickjs v0.27.0`. The helper's versioned download URL also matches the committed script. No model request was made. Artifacts and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.1-published-kp5497v6/`.

The repository-root `./noe` is the verified published Linux amd64 binary. This documentation-only verification commit follows publication without moving the tag. macOS, Windows, and arm64 native runtime behavior remains unverified.

## v1.3.2 preparation — 2026-10-17

Checked source revision: `d8a58e857292340088fb9f5e2b07512e9bfe3ea1`. The same application, test source, and dependencies were checked immediately before/after this commit; no code change intervened. This preparation entry is documentation-only. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support.

This release updates go-intl, OpenRouter SDK, gjson, pretty, match, ajson, x/sys, and x/term after individual and combined compatibility checking. NOE's runtime implementation and JavaScript API remain unchanged. README links, CLI version, and version assertions are updated to v1.3.2. See the [release notes](v1.3.2.md) and [dependency validation record](../development/dependency-updates.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.3.2` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Built Linux amd64 `--version` | `noe v1.3.2`, exit 0 |
| Arithmetic, lazy agent/decision/auth imports, Intl normalization/collation, external auth helper help | All passed, empty stderr |
| Embedded dependency information | All eight updated module versions confirmed |
| Changed Markdown relative links, Go formatting, and staged diff whitespace | Passed |

The five checks were run sequentially, followed by the six builds. All passed on this release run, including the startup-dependent timeout test discussed in the dependency compatibility record. The Linux amd64 binary is 47,976,608 bytes with the release flags. No real model request was made. Logs and artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.2-release-pqtmecgr/`.

The tag-triggered Forgejo workflow remains the distribution gate; publication and downloaded assets are verified separately. Native runtime execution on macOS, Windows, and arm64 remains unverified.

## v1.3.2 Release validation — 2026-10-17

- Annotated tag: `v1.3.2`, pointing to `3f82e10becdfbad3b2ea48136d44349ba59ba220`. The peeled remote tag matches the successful workflow commit and includes the checked source and preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/6): succeeded (API run ID 187, job ID 208).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.3.2): published, neither draft nor prerelease (Release ID 121). Its description matches the committed [release notes](v1.3.2.md).

The workflow passed its CGO-free test/vet gates, built all six profile targets, and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded; all six binary checksums matched the published file.

The published Linux amd64 binary passed five smoke checks with exit 0 and empty stderr: version (`noe v1.3.2`), arithmetic (`2`), lazy agent/decision/auth imports, Intl normalization/collation, and the external ChatGPT helper's help command. Its embedded Go build information confirms all eight updated dependency versions and go-quickjs v0.27.0. The helper's versioned download URL also matches the committed script. No model request was made. Artifacts and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.2-published-k371cnhz/`.

The repository-root `./noe` is the verified published Linux amd64 binary. This documentation-only verification commit follows publication without moving the tag. macOS, Windows, and arm64 native runtime behavior remains unverified.

## v1.3.3 preparation — 2026-10-17

Checked source revision: `0387e10d8b22cc52beb8385ec182332d76fd5fc8`. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support. Subsequent preparation changes only update this record and the observation guides' commands for the relocated example.

This release reorganizes the agent broker, SSE handling, recorded-run observation, and E2E tests. All 107 original implementation declarations were compared before and after splitting, including their bodies and attached comments, and are byte-for-byte unchanged. Existing E2E test names and build tags are retained; live acceptance reports now obtain the SDK version from the tested CLI. Dependency versions remain those of v1.3.2. The example is now `examples/try-agent.js`. See the [release notes](v1.3.3.md) and [E2E test guide](../../tests/README.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY checks |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed |
| Live-test build with `e2e agent_live decision_live`, `-run '^$'` | Passed; no live cases executed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.3.3` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Built Linux amd64 version, arithmetic, lazy agent/decision/auth imports, Intl normalization/collation, external auth helper help | All five checks passed, exit 0 and empty stderr |
| Embedded dependency information | Confirms the v1.3.2 module versions and go-quickjs v0.27.0 |
| Changed Markdown relative links, Go formatting, and diff whitespace | Passed |

The five main checks ran sequentially, followed by the six builds. The Linux amd64 binary is 47,976,608 bytes with the release flags. No real model request was made. Logs and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.3-release-1xqnnkw7/`. The declaration comparison and initial refactoring checks are under `/home/agent/.cache/noe-qjs-repl/noe-source-tidy-ti37tizi/`.

The tag-triggered Forgejo workflow remains the distribution gate; publication and downloaded assets are verified separately. Native runtime execution on macOS, Windows, and arm64 remains unverified.

## v1.3.3 Release validation — 2026-10-17

- Annotated tag: `v1.3.3`, pointing to `4612c8b13cdaf41ac27dd79e8f0a2bd7bf09a104`. The peeled remote tag matches the successful workflow commit and includes the checked source and preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/7): succeeded (API run ID 188, job ID 209).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.3.3): published, neither draft nor prerelease (Release ID 122). Its description matches the committed [release notes](v1.3.3.md).

The workflow passed its CGO-free test/vet gates, built all six profile targets, and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded; all six binary checksums matched the published file.

The published Linux amd64 binary passed five smoke checks with exit 0 and empty stderr: version (`noe v1.3.3`), arithmetic (`2`), lazy agent/decision/auth imports, Intl normalization/collation, and the external ChatGPT helper's help command. Its embedded Go build information confirms the dependency versions retained from v1.3.2 and go-quickjs v0.27.0. The helper's versioned download URL also matches the committed script. No model request was made. Artifacts and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.3.3-published-u1f9ufrd/`.

The repository-root `./noe` is the verified published Linux amd64 binary. This documentation-only verification commit follows publication without moving the tag. macOS, Windows, and arm64 native runtime behavior remains unverified.

## v1.4.0 preparation — 2026-10-18

Checked source revision: `9f9e57e906a5981719be5395363b44b33cd70790`. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support. Subsequent preparation changes only add this release record.

This release includes the managed-process and standard-I/O extensions committed after v1.3.3, local ESM path resolution and exact-name import maps, and the reusable JavaScript MCP SDK example. Source, CLI version, version assertions, both READMEs, and helper download links are updated for v1.4.0. Dependency versions remain unchanged from v1.3.3. See the [release notes](v1.4.0.md), [process/I/O implementation record](../development/process-io-implementation.md), and [import map implementation record](../development/local-import-map-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and the opt-in MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed; `GORACE=atexit_sleep_ms=0` removes instrumented child-process exit delays while keeping race detection |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.4.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Linux amd64 version, arithmetic, lazy agent/decision/auth imports, Intl, external auth helper help, import-map run/eval, host byte-stream output, owned child process | All nine smoke checks passed, exit 0 and empty stderr |
| Embedded dependency information | Confirms the retained module versions and go-quickjs v0.27.0 |
| Changed Markdown relative links, Go formatting, and diff whitespace | Passed |

The five main checks ran sequentially, followed by the six release builds. The E2E run explicitly supplied `NOE_MCP_SDK_BUNDLE=/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`, prepared with SDK 1.32.1 and esbuild 0.25.12; it does not call real model providers or run Node. The Linux amd64 binary is 48,222,368 bytes with the release flags. Logs, checksums, and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.4.0-release-en13jon_/`.

The tag-triggered Forgejo workflow remains the distribution gate. Publication and downloaded assets are verified separately after tagging. Native runtime execution on macOS, Windows, and arm64 remains unverified.

## v1.4.0 Release validation — 2026-10-18

- Annotated tag: `v1.4.0`, pointing to `ed48c04f5c4a77de3f0d6fd9b11b3242ea9961d0`. The peeled remote tag matches the successful workflow commit and includes the checked source and preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/8): succeeded (API run ID 189, job ID 210).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.4.0): published, neither draft nor prerelease (Release ID 123). Its description matches the committed [release notes](v1.4.0.md).

The workflow passed its CGO-free test/vet gates, built all six profile targets, and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded; all six binary checksums matched the published file.

The published Linux amd64 binary passed all nine preparation smoke checks: version (`noe v1.4.0`), arithmetic, lazy agent/decision/auth imports, Intl, the external auth helper help command, import-map run/eval, host byte-stream output, and owned child-process execution. Every check returned exit 0 and empty stderr. Its embedded Go build information confirms go-quickjs v0.27.0, the retained dependencies, the release-tag commit, and an unmodified source tree. The helper's versioned download URL also returns the committed script byte-for-byte. No model request was made.

Artifacts and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.4.0-published-a9qi92a7/`; preparation and orchestration records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.4.0-release-en13jon_/`. The repository-root `./noe` is the verified published Linux amd64 binary. This documentation-only verification commit also places the v1.4.0 preparation record after the earlier releases without moving the tag. macOS, Windows, and arm64 native runtime behavior remains unverified.

## v1.5.0 preparation — 2026-10-18

Checked source revision: `fad40a7ffd4f20bbca3b69919e28a816670500e9`. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support. The preparation follow-up adds only this record; application and test source remain the checked revision.

This release adds invocation-scoped agent hooks, execution groups and optional shared admission limits, context budget/usage observation and model notifications, default shared/workspace instruction loading, and the reusable Exa library example. CLI version, version assertions, both READMEs, and helper download links are updated for v1.5.0. Dependencies and the release workflow/profile are unchanged from v1.4.0. See the [release notes](v1.5.0.md), [hooks implementation record](../development/execution-hooks-implementation.md), and [instruction validation record](../development/instructions-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and the opt-in local MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed with `GORACE=atexit_sleep_ms=0` |
| `e2e agent_live decision_live hooks_live`, `-run '^$'` | Compiled; no real-provider cases executed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.5.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Linux amd64 version, arithmetic, lazy agent/decision/auth imports, Intl, auth helper help, import-map run/eval, host byte-stream output, owned child process, and Exa library import | All ten smoke checks passed, exit 0 and empty stderr |
| Linux amd64 feature smoke with local HTTP fixture | Passed: shared/workspace/system order, two model requests with one context notice each, four hook phases, effective tool arguments/result, group counters and active counts zero |
| Embedded dependency information | Confirms retained module versions and go-quickjs v0.27.0 |
| Staged diff whitespace and release documentation/version review | Passed; no required review finding |

The five main checks ran sequentially, followed by six builds. E2E explicitly used `NOE_MCP_SDK_BUNDLE=/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`, prepared with SDK 1.32.1 and esbuild 0.25.12. The Linux amd64 binary is 48,488,608 bytes with release flags. Logs, checksums, smoke scripts, and artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.5.0-release-1ve_i8ix/`.

Earlier authorized [OpenCode Go live acceptance](../development/execution-hooks-opencode-validation.md) verified six hook/context/control scenarios on the pre-release implementation; failed authentication and stream attempts are retained separately from successful cases. The Exa library passed local mock tests and one authorized real search. This release preparation did not make additional paid requests or read real model credentials. Native macOS, Windows, and arm64 execution remains unverified.

The tag-triggered Forgejo workflow remains the distribution gate. Publication, downloaded assets, and the native installed binary are verified after tagging.

## v1.5.0 Release validation — 2026-10-18

- Annotated tag: `v1.5.0`, pointing to `653e64fe2d99eaac5d6700e7343434038dd87f7c`. The peeled remote tag matches the successful workflow commit and includes the checked source plus preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/9): succeeded (API run ID 190, job ID 211).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.5.0): published, neither draft nor prerelease (Release ID 124). Its description matches the committed [release notes](v1.5.0.md).

The workflow passed the CGO-free test/vet gates, built all six profile targets, and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded, and every binary checksum matched the published file.

The downloaded Linux amd64 binary passed all ten preparation smoke checks with exit 0 and empty stderr. A separate local-fixture feature smoke verified automatic common/workspace/system instruction composition, two model/tool turns, context notifications and hook runtime information, all four hook phases with transformed tool arguments/results, and final group counters/active work. The published binary's embedded build information confirms the tag commit, an unmodified source tree, and the retained dependency versions. The versioned ChatGPT helper download is byte-for-byte identical to the committed script. No real-provider request was made during these publication checks.

Downloaded binaries and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.5.0-published-vftdg42f/`; release orchestration, local checks, and both feature-smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.5.0-release-1ve_i8ix/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.5.0`.

This documentation-only verification commit follows publication without moving the release tag. Native macOS, Windows, and arm64 execution remains unverified.


## v1.6.0 preparation — 2026-10-18

Checked source revision: `77259bd31384faf9ae73b63a17a190448e4e11b1`. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support. The preparation follow-up adds this record and clarifies two release-note sentences; application and test source remain the checked revision.

This release adds automatic agent context trimming, execution-history budget estimates and notifications, trim observation/cause tracking, inherited context policies, and a confirmed OpenRouter model-window entry. CLI version, assertions, README release/helper links and release notes use v1.6.0. Dependencies and release workflow/profile remain unchanged from v1.5.0. See the [release notes](v1.6.0.md), [implementation record](../development/context-trimming-implementation.md), and [live behavior results](../development/context-trimming-live-results.json).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and opt-in local MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` | Passed |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed with `GORACE=atexit_sleep_ms=0` |
| `e2e agent_live decision_live hooks_live context_live`, `-run '^$'` | Compiled; no real-provider cases executed |
| All six profile targets, CGO disabled, `-trimpath`, `-s -w -X noe/internal/cli.Version=v1.6.0` | Built successfully |
| Local `SHA256SUMS` covering all six binaries | All hashes verified |
| Linux amd64 version, arithmetic, lazy agent/decision/auth imports, Intl, helper help, import-map run/eval, host streams, owned process and Exa import | All ten smoke checks passed, exit 0 and empty stderr |
| Local-fixture feature smoke | Passed: shared/workspace/system order, two requests, one notice per request, all four hook phases, transformed tool payloads, counters/active work |
| Local-fixture context smoke | Passed: four model requests, two actual trims, protected task and latest complete tool block, stable session, one post-trim notice, live/saved count agreement and causal IDs |
| Embedded dependency information | Confirms retained module versions and go-quickjs v0.27.0 |
| Changed Markdown relative links and diff whitespace | Passed: 171 relative references checked |
| Release version/documentation/workflow review | Passed; no required finding; optional wording clarifications applied |

Checks ran sequentially before the six release builds. E2E reused `NOE_MCP_SDK_BUNDLE=/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`, prepared with SDK 1.32.1 and esbuild 0.25.12. The local Linux amd64 binary is 48,545,952 bytes with release flags. Logs, checksums, smoke scripts, and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.0-release-aeeac09q/`.

Earlier authorized OpenCode Go / DeepSeek V4.1 Flash behavior trials and implementation-slice reviews are recorded separately, including the initial failed numeric-ID assertion and clarified successful retry. This release preparation made no additional real-provider calls. Native macOS, Windows, and arm64 execution remains unverified.

The tag-triggered Forgejo workflow remains the distribution gate. Published assets and the installed native binary are checked after tagging.


## v1.6.0 Release validation — 2026-10-18

- Annotated tag: `v1.6.0`, pointing to `883045a2ccfff3c754ad6498440b5e589c16347b`. The peeled remote tag matches the successful workflow commit and includes the checked application source plus preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/10): succeeded (API run ID 191, job ID 212).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.6.0): published, neither draft nor prerelease (Release ID 125). Its description matches the committed [release notes](v1.6.0.md).

The workflow passed CGO-free test/vet gates, built all six profile targets and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded, and every binary checksum matched the published file.

The downloaded Linux amd64 binary passed all ten preparation smoke checks with exit 0 and empty stderr. Local-fixture feature and context smokes also passed on the downloaded binary: automatic instruction ordering, all four hook phases, transformed tool arguments/results, group counters and active work, then four model requests across two actual trims with the original task and newest whole tool block preserved, live/saved trim-count agreement, stable session and trim causal IDs.

The published binary's embedded build information confirms the tag revision, unmodified source tree, go-quickjs v0.27.0 and retained dependencies. The versioned ChatGPT helper download matches the committed script byte-for-byte. No real-provider request was made during release preparation or publication checks.

Downloaded assets and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.0-published-99b2aw6d/`; release orchestration, local gates and smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.0-release-aeeac09q/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.6.0` (48,545,952 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native macOS, Windows, and arm64 execution remains unverified.


## v1.6.1 preparation — 2026-10-18

Checked source revision: `c4f7b25f42a302c23745982698bbd25b5ad1cd0b`. Environment: Linux amd64, Go 1.27.2, a C toolchain for race, and Linux PTY support. The preparation follow-up adds only this record.

This release fixes same-instance queue continuation: retained conversation and final answers survive task boundaries, started queued instructions are protected, system instructions stay frozen, and trim state continues without resurrecting removed blocks. Run IDs, maxSteps, cancellation scopes, hook-module state, and cache/session behavior keep their existing task boundaries. Both READMEs, default CLI version, and version assertions use v1.6.1. Dependencies and release workflow/profile are unchanged. See the [release notes](v1.6.1.md) and [implementation record](../development/queue-continuation-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and opt-in local MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` and `go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` with `GORACE=atexit_sleep_ms=0` | Passed |
| All six CGO-free profile builds with v1.6.1 release flags | Passed; all local SHA256SUMS entries verified |
| Native binary smoke checks | All ten passed, exit 0 and empty stderr |
| Local-fixture hooks/instruction smoke | Passed: two requests, all four hook phases, transformed tool arguments/results and group counters |
| Local-fixture trimming smoke | Passed: four requests, two trims, whole tool blocks, live/saved counts and causal IDs |
| Local-fixture queue smoke | Passed: three requests over two runs, prior tool exchange/final answer/reasoning preserved, pending queue excluded, system frozen despite file change, per-run cache/session boundary unchanged |
| Markdown relative links | All 305 changed-document references resolve |
| Code review and post-review delta | No required finding; bootstrap cancellation regression fixed and verified |

The five main checks ran sequentially, followed by the six builds. E2E reused `NOE_MCP_SDK_BUNDLE=/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`, prepared with SDK 1.32.1 and esbuild 0.25.12. The local Linux amd64 binary is 48,586,912 bytes with release flags. Embedded build information confirms the checked revision, an unmodified source tree, go-quickjs v0.27.0 and retained dependencies.

Logs, checksums, smoke scripts and build artifacts are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.1-release-lx0i3r48/`. No real-provider request was made. Native execution on other platforms remains unverified. Tag-triggered publication and downloaded assets are verified separately after tagging.


## v1.6.1 Release validation — 2026-10-18

- Annotated tag: `v1.6.1`, pointing to `d1b93ca4b620ec688cb29175df567d979b51a4c4`. The peeled remote tag matches the successful workflow commit and includes the checked source plus preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/11): succeeded (API run ID 192, job ID 213).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.6.1): published, neither draft nor prerelease (Release ID 126). Its description matches the committed [release notes](v1.6.1.md).

The workflow passed CGO-free unit test/vet gates, built all six profile targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; every binary checksum matched the published manifest.

The downloaded Linux amd64 binary passed all ten native smoke checks with exit 0 and empty stderr. Fixture-backed hooks/instruction, trimming, and queue-continuation smokes also passed: two model/tool requests with all four hook phases; four requests across two trims with live/saved counts and causal IDs; and three requests over two queue runs with a complete tool exchange, previous final answer and reasoning retained. The queue smoke also verified pending-task exclusion, frozen system instructions after a file change, distinct run IDs, and unchanged cache/session boundaries.

Embedded build information confirms the release-tag revision, an unmodified source tree, go-quickjs v0.27.0, and the retained dependencies. The versioned ChatGPT helper download matches the committed script byte-for-byte. No real-provider request was made during release preparation or publication checks.

Downloaded assets and checksum records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.1-published-p2dzbaaf/`; orchestration, gate output and feature-smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.6.1-release-lx0i3r48/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.6.1` (48,586,912 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native macOS, Windows and arm64 execution remains unverified.


## v1.7.0 preparation — 2026-10-18

Checked source revision: `d09a365d1416c9a8e9ee1f10046e75f167722aca` (image implementation `9e472e2`, followed by a test-fixture timing correction). The preparation commit adds this record and completes the image entries in both READMEs; application and test source remain the checked revision. Checks and builds used a clean detached checkout, preserving the user's unrelated `agent-server-build.jsonl` outside the release.

This release adds agent image input and independent image generation, including owned snapshots, complete-block conversation/queue/trim integration, hook selection, context estimates, provider configuration/catalog, structured errors and observation. It also includes the model-window/budget clarifications, HTTP agent-server example and example reorganization committed since v1.6.1. See the [release notes](v1.7.0.md), [implementation record](../development/agent-images-implementation.md), and [live checks](../development/agent-images-integration.md). CLI version, version assertions, both README release/helper links, and notes use v1.7.0.

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed on the final checked revision |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and opt-in local MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` and `go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 go test -race ./internal/... -count=1` | Passed after the timing-fixture correction, with `GORACE=atexit_sleep_ms=0` |
| Focused CLI timeout race check, repeated three times | Passed |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.7.0` | Passed; all local SHA256SUMS entries verified |
| Native binary checks | Eleven passed: version, arithmetic, lazy modules, Intl, helper help, import maps, streams, owned process, Exa import, image exports/catalog |
| Hooks/instruction, context and queue fixture smokes | Passed: hook transforms/counters, four requests across two trims, and prior tool/final/reasoning continuation over two queue runs |
| New image fixture smoke | Passed: parent chat→independent OpenAI image endpoint→atomic save→read_image→next chat; original PNG bytes preserved, null result replacement retains the image, correct counters and metadata-only events |
| Embedded dependencies and VCS information | go-quickjs v0.27.0, added x/image v0.47.0, checked source revision and `vcs.modified=false` |
| Markdown references and whitespace | All 394 changed-document local references resolve; `git diff --check` passed |

The initial race run hit the existing CLI timeout fixture before its managed process reached HTTP: the CLI correctly returned 124, but the test assumed startup within 300ms. The fixture now allows 2 seconds before testing cancellation of the deliberately blocked request. No application behavior changed; the focused test, CLI suite, full race suite, full unit suite and E2E suite passed afterward.

Environment: Linux amd64, Go 1.27.2, C toolchain for race, Linux PTY. E2E reused the prepared MCP SDK bundle at `/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`. The release profile/workflow is unchanged. The local Linux amd64 binary is 49,164,448 bytes with release flags. Records, checksums, logs, fixture servers and builds are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.0-release-gf9uhahi/`.

The earlier authorized real-provider checks are recorded separately, including Sol's four-quadrant recognition and generation/readback. Release preparation and publication verification use local fixtures, without further provider calls. Native macOS, Windows and arm64 execution remains unverified. Tag-triggered workflow publication and downloaded assets are verified after tagging.


## v1.7.0 Release validation — 2026-10-18

- Annotated tag: `v1.7.0`, pointing to `09f21a8790488a234bb6092b120e2914305e7aba`. The peeled remote tag matches the successful workflow commit.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/13): succeeded (API run ID 194).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.7.0): published, neither draft nor prerelease (Release ID 127). Its description matches the committed [release notes](v1.7.0.md).

The first tag-triggered workflow (run 12, API ID 193) failed the existing process-cleanup fixture: it checked for immediate PID disappearance after agent-group completion. Source inspection and independent review confirmed that the separately supervised process is reaped asynchronously after its owner closes; agent completion does not wait for that final reap. The failed run did not capture the process state, so its exact state is unknown. A 200-run diagnostic did not reproduce a persistent process. The follow-up test commit `0531679` allows two seconds for disappearance, still requiring ENOENT and rejecting a remaining process or zombie; it passed 100 normal and 30 race repetitions. This test-only correction follows the release tag on main and is not included in the tagged source.

The tag was left unchanged. Manually dispatching the release workflow through the Forgejo API against the same `v1.7.0` ref passed all publication gates. The workflow built all six profile targets and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded; every binary checksum matched the published manifest.

The downloaded Linux amd64 binary passed all eleven native checks. Four local-fixture smokes also passed: hooks/instruction ordering and transformed tool results; four requests across two context trims; conversation continuation over two queue runs; and parent chat → independent image generation → atomic file save → read_image → next model request. The image check verified the original PNG bytes, metadata-only events, retained image after a null result replacement, and three provider calls split into two chat calls and one image call.

Embedded build information confirms the tag revision, an unmodified source tree, go-quickjs v0.27.0 and x/image v0.47.0. The versioned ChatGPT helper download matches the committed script byte-for-byte. No additional real-provider request was made during release preparation or publication verification.

Downloaded assets and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.0-published-d_73t7c5/`; orchestration, gate output, CI diagnostics and fixture-smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.0-release-gf9uhahi/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.7.0` (49,164,448 bytes).

The test and documentation follow-ups are pushed to main without moving the release tag. Native macOS, Windows and arm64 execution remains unverified.


## v1.7.1 preparation — 2026-10-18

Checked source revision: `cb0bd185210ccd541dde1de160e81f89c7aa0bce`. The preparation follow-up adds this record only. Checks and builds used a clean detached worktree, excluding the user's unrelated `agent-server-build.jsonl`.

This maintenance release bounds captured agent stdout/stderr to 64 KiB per stream, retains the beginning and end with omission metadata, and reorganizes agent responsibilities without changing public APIs or shared locking. It also includes the asynchronous process-cleanup test correction committed after the v1.7.0 tag. CLI defaults, version assertions, README release/helper links and [release notes](v1.7.1.md) use v1.7.1. Dependencies and the release profile/workflow are unchanged. Slice and overall reviews are recorded in the [implementation checks](../development/agent-refactor-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY and prepared local MCP SDK checks |
| `CGO_ENABLED=0 go vet ./...` and `go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1` | Passed |
| Six CGO-free profile builds with `-trimpath -s -w -X noe/internal/cli.Version=v1.7.1` | Passed; local SHA256SUMS verified |
| Native CLI checks | Eleven passed, including version, lazy modules, import maps, streams, owned process, Exa import and image exports/catalog |
| Hooks/instruction, context, queue and image fixture smokes | Passed: hook transforms/counters, two trims, conversation continuation and independent generation/readback |
| Bounded-output fixture smoke | Passed: about 2 MiB each on stdout/stderr, first/last sections retained within each 64 KiB data budget, exact omitted-byte counts through afterTool, model result and JSONL, successful completion preserved |
| Embedded dependencies and source information | Retained versions, go-quickjs v0.27.0, checked revision and `vcs.modified=false` |
| Changed-document relative links and whitespace | All 235 references resolve; `git diff --check` passed |

All five gates ran sequentially before the six release builds. Environment: Linux amd64, Go 1.27.2, C toolchain for race and Linux PTY. E2E reused `NOE_MCP_SDK_BUNDLE=/tmp/noe-process-mcp.wzVT64/mcp-client.bundle.mjs`. Local Linux amd64 size: 49,180,832 bytes. Logs, fixture scripts, builds and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.1-release-mtd4niey/`.

No real-provider request was made. Other platforms have cross-build evidence only. The tag-triggered workflow and downloaded release assets are verified after publication.


## v1.7.1 Release validation — 2026-10-18

- Annotated tag: `v1.7.1`, pointing to `1fe99ed6e15de4b7be999004fb0119b4ecafabc5`. The peeled remote tag matches the successful workflow commit.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/14): succeeded (API run ID 195, job ID 216).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.7.1): published, neither draft nor prerelease (Release ID 128). Its description matches the committed [release notes](v1.7.1.md).

The tag-triggered workflow passed its unit/vet gates, built all six targets and uploaded six binaries plus `SHA256SUMS`. All seven assets were downloaded, and every binary checksum matched the published manifest.

The downloaded Linux amd64 binary passed all eleven native CLI checks and five local-fixture smokes: instruction/hook ordering and transformed tool results; four requests across two context trims; queue conversation continuation; independent image generation and readback; and large-output capture. The output fixture emitted 2,097,170 bytes on each stream, retained the first/last 32 KiB and reported exactly 2,031,634 omitted bytes per stream through the hook, model result, stream events and completion event. Execution still completed successfully.

Embedded build information confirms the release-tag revision, `vcs.modified=false`, go-quickjs v0.27.0 and the retained dependencies. The versioned ChatGPT helper matches the committed script byte-for-byte. No real-provider request was made during release checks.

Downloaded assets and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.1-published-o58ng4ux/`; orchestration, gate logs and fixture records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.7.1-release-mtd4niey/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.7.1` (49,180,832 bytes).

This documentation-only follow-up records publication without moving the tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.8.0 preparation — 2026-10-19

Checked source revision: `ca34c5b89f4666a87d28a2d7baab68567a1326cc`. The preparation follow-up adds this record only. Gates and builds used a clean detached worktree, excluding the unrelated `agent-server-build.jsonl`.

This release adds `noe:fs-handle`, `noe:sockets`, `noe:signals`, and bundled English API docs through the CLI and JavaScript, including main/Worker/run_js integration and agent discovery instructions. The catalog has 40 topics and 98 detailed sections. CLI defaults, version assertions, README release links and [release notes](v1.8.0.md) use v1.8.0. Dependencies and the release profile/workflow are unchanged. Feature checks and independent reviews are recorded in the [low-level I/O record](../development/low-level-group2-implementation.md) and [docs record](../development/builtin-docs-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, including Linux PTY, low-level I/O, docs and local provider fixtures |
| `CGO_ENABLED=0 go vet ./...` and `go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1` | Passed |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.8.0` | Passed; all local SHA256SUMS entries verified |
| Existing native CLI smoke checks | Eleven passed: version, arithmetic, lazy modules, Intl, helper help, import maps, streams, owned process, Exa import, image exports/catalog |
| New API smoke checks | Nine passed: configuration-independent docs, aliases, private-topic rejection, CLI/JS/Worker content, positional I/O over TCP/Unix roundtrips, SIGTERM delivery and cleanup |
| Embedded dependencies and VCS information | Retained versions, go-quickjs v0.27.0, checked revision and `vcs.modified=false` |
| Changed-document local links and whitespace | All references resolve; staged diff whitespace checks passed |

All five gates ran sequentially before the six builds. Environment: Linux amd64, Go 1.27.2, C toolchain for race and Linux PTY. The optional external MCP SDK bundle was not present and its opt-in check was not enabled. Its prior implementation evidence remains in the feature record. Local Linux amd64 size: 49,483,936 bytes. Gate logs, checksums, builds, smoke scripts and records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.8.0-release-xf677opo/`.

The already-authorized real-provider docs checks used OpenCode Go / deepseek-v4.1-flash: both natural tasks consulted docs without task-level prompting and completed successfully in nine provider requests total. Those observations are recorded separately; no additional real-provider request was made during release preparation. Other platforms have cross-build evidence only. The tag-triggered workflow and downloaded assets are verified after publication.


## v1.8.0 Release validation — 2026-10-19

- Annotated tag: `v1.8.0`, pointing to `5f09c6efac616fdf5a064f9217ce3d7fb4c654de`. The peeled remote tag matches the successful workflow commit and includes the checked application source plus the preparation record above.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/15): succeeded (API run ID 196, job ID 217).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.8.0): published, neither draft nor prerelease (Release ID 129). Its description matches the committed [release notes](v1.8.0.md).

The tag-triggered workflow passed the CGO-free unit/vet gates, built all six profile targets, and uploaded the six binaries plus `SHA256SUMS`. All seven assets were downloaded; every binary checksum matched the published manifest.

The downloaded Linux amd64 binary passed all eleven existing native CLI smokes and nine new API checks, including the expected private-topic error. The new checks exercised offline docs despite invalid agent configuration, stdlib aliases, matching CLI/JS/Worker reference content, positional file updates through TCP and Unix roundtrips, and actual SIGTERM delivery with subscription cleanup. These publication checks used local fixtures and loopback networking; no further real-provider request was made.

Embedded build information confirms the release-tag revision, `vcs.modified=false`, go-quickjs v0.27.0 and all retained dependency versions. The versioned ChatGPT helper matches the tagged source byte-for-byte. The current agent setup guide links that v1.8.0 helper.

Downloaded assets and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.8.0-published-v2oof0uy/`; gate logs, local builds and new-API smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.8.0-release-xf677opo/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.8.0` (49,483,936 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.9.0 preparation — 2026-10-19

Checked source revision: `8a5394ec7cb5ad72f0c22bb7208ae034598f2d65`. This preparation follow-up adds only this record. Gates and builds used a clean detached worktree, excluding the unrelated `agent-server-build.jsonl`.

This release removes the REPL CLI, line editor, history/completion, Session, and recovery/tracking helpers used only by REPL. `run`, `eval`, Workers, agents, `run_js`, docs, cancellation and owned-resource cleanup retain their contracts. Saved REPL JSONL events remain readable. CLI defaults, version assertions, README release/helper links and [release notes](v1.9.0.md) use v1.9.0. Dependencies and distribution targets are unchanged; the reference profile no longer lists the removed REPL's PTY requirement. Independent review and the narrowly scoped process-test helper correction are recorded in the [implementation checks](../development/repl-removal-implementation.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1` | Passed, 43.338 seconds |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1` | Passed, 39.840 seconds, including the prepared MCP SDK 1.32.1 bundle and local provider fixtures |
| `CGO_ENABLED=0 go vet ./...` and `go vet -tags=e2e ./...` | Passed |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1` | Passed, 64.403 seconds |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.9.0` | Passed; local checksum manifest generated |
| Native CLI smoke checks | All 29 passed: eleven base checks, nine docs/owned I/O checks, nine REPL removal/cancellation/history/legacy-log checks |
| Local provider fixture | Passed: agent→run_js, instruction ordering, context status, hook transformations and counters; two local model requests, six hook invocations |
| Embedded dependency and source information | Retained versions including go-quickjs v0.27.0, checked revision, `vcs.modified=false` |
| Local document references and whitespace | No new broken links; existing temporary image and archival sibling-repository references recorded separately; `git diff --check` passed |

All five gates ran sequentially before the builds. Environment: Linux amd64, Go 1.27.2 and C toolchain for race. The MCP bundle was prepared from the existing npm cache at `/tmp/noe-repl-removal-20261019-yzglhqqf/mcp-client.bundle.mjs`; its consumers run on NOE. Local Linux amd64 size: 49,303,712 bytes. Gate logs, clean source, builds, checksums and smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.9.0-release-_84uvtgf/`.

No real-provider request was made. Other platforms have cross-build evidence only. The tag-triggered workflow and downloaded release assets are verified after publication.


## v1.9.0 Release validation — 2026-10-19

- Annotated tag: `v1.9.0`, pointing to `5658f9f2384e89cbd9453aff5c452fd0614f71aa`. The peeled remote tag matches the successful workflow commit and includes the checked source plus its preparation record.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/16): succeeded (API run ID 197, job ID 218).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.9.0): published, neither draft nor prerelease (Release ID 130). Its description matches the committed [release notes](v1.9.0.md).

The tag-triggered workflow passed the CGO-free unit/vet gates, built all six profile targets, and uploaded the six binaries plus `SHA256SUMS`. All seven assets were downloaded, and all six binary hashes matched the published manifest.

The downloaded Linux amd64 binary passed all 29 native CLI checks: eleven base checks, nine docs/owned I/O checks, and nine removal/cancellation/history/legacy-log checks. In particular, help omits REPL, `noe repl` exits with code 2 without executing stdin, run/eval keep their stdin and top-level await behavior, timeout returns 124, SIGINT cancels with code 1, and saved REPL events remain readable. TCP/Unix positional I/O, Worker docs, and SIGTERM subscription cleanup also passed. The local provider fixture passed with two requests and six hook invocations, verifying agent→run_js, instruction ordering, context status, result transformation, and final execution counters.

Embedded build information confirms the release-tag revision, `vcs.modified=false`, go-quickjs v0.27.0 and all retained dependency versions. The versioned ChatGPT helper matches the tagged source byte-for-byte. No real-provider request was made during release preparation or publication verification.

Downloaded assets and verification records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.9.0-published-856ro7oq/`; gate logs, clean source, local builds and publication smoke records are under `/home/agent/.cache/noe-qjs-repl/noe-v1.9.0-release-_84uvtgf/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.9.0` (49,303,712 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.10.0 preparation — 2026-10-19

Checked source revision: `e1eac6c6a6bd54d5ff553e0b4d451e3e94f9c0be`. This preparation follow-up adds only this record. Gates and builds used a clean detached worktree, excluding the unrelated `agent-server-build.jsonl`.

This release imports and adopts NOE's maintained stdlib snapshot, based on go-quickjs v0.27.0, across main, Workers, agent tasks and `run_js`. The engine dependency and JavaScript API contracts remain unchanged. Bundled English docs distinguish the maintained implementation from its origin. The release also includes replacement of the `x/term` terminal-width dependency. CLI defaults, version assertions, README release/helper links and [release notes](v1.10.0.md) use v1.10.0. The distribution profile and workflow are unchanged.

The first preparation attempt at `659af38` passed unit/E2E/vet but failed `TestNetConnectTCPAndUnixHalfClose/unix` during race testing with `busy=true`; no data-race warning was emitted. Source inspection found that AsyncWork.Complete posts its result before marking the producer done, permitting an immediate idle assertion to run too early. The test now joins the native producers before retaining the same `rt.Busy()` assertion. Production code, close behavior, expected values and skips are unchanged. The exact first failure's interleaving is not established by the log alone. The narrow follow-up review found no P0/P1/P2/P3 issues; targeted race execution passed 100 repetitions. The final gates below were rerun after this test-only correction. See the [review record](../development/stdlib-step2-runtime-review.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1 -timeout=180s` | Passed, 39.849 seconds |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1 -timeout=180s` | Passed, 40.027 seconds |
| `CGO_ENABLED=0 go vet ./...` | Passed, 0.17 seconds |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed, 0.19 seconds |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1 -timeout=300s` | Passed, 56.89 seconds |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.10.0` | Passed; all local SHA256SUMS entries verified |
| Native CLI checks | All 29 passed: eleven base checks, nine docs/owned I/O checks, nine REPL-removal/cancellation/legacy-log checks |
| Fixture-agent smoke | Passed: agent→run_js, instruction/context/hooks/counters; two local requests and six hook invocations |
| Four-mode API inventory | Main, Node-style Worker, nested Worker and Web Worker exactly match the feature-validation inventory |
| Embedded dependencies and source information | Retained dependency versions, go-quickjs v0.27.0, no embedded x/term, checked revision and `vcs.modified=false` |
| Changed-document local links and whitespace | All checked local references resolve; staged whitespace checks passed |

All five final gates ran sequentially before the six builds. Environment: Linux amd64, Go 1.27.2 and C toolchain for race. E2E reused the prepared MCP SDK 1.32.1 bundle at `/tmp/noe-repl-removal-20261019-yzglhqqf/mcp-client.bundle.mjs`. Local Linux amd64 size: 49,291,424 bytes. Initial failure logs are under `/tmp/noe-v1.10.0-release-npfmrpt0/attempt1/`; targeted before/after runs, final gate logs, clean source, builds, hashes and smoke records are under `/tmp/noe-v1.10.0-release-npfmrpt0/`.

Before the version update, the maintained-stdlib source also passed independent code review, per-mode API comparison, unit/race/E2E/vet and six-target compilation. An authorized real OpenCode Go / `deepseek-v4.1-flash` agent completed the basic file-read/aggregate/write/verify/final-answer flow in 10.368 seconds, with three provider requests and two successful `run_js` calls. That separate observation is retained in the [implementation record](../development/stdlib-step2-runtime-implementation.md). Release preparation did not repeat real-provider calls.

Native execution was performed on Linux amd64; other targets have cross-build evidence. The tag-triggered workflow and downloaded release assets are checked separately after publication.


## v1.10.0 Release validation — 2026-10-19

- Annotated tag: `v1.10.0`, pointing to `a28b0537a9024cc0fb5da7f16753fa7e21ea0a1b`. The peeled remote tag matches the successful workflow commit and includes the checked source plus its preparation record.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/17): succeeded (API run ID 198, job ID 219).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.10.0): published, neither draft nor prerelease (Release ID 131). Its description matches the committed [release notes](v1.10.0.md).

The tag-triggered workflow passed the CGO-free unit/vet gates, built all six profile targets and uploaded the binaries plus `SHA256SUMS`. All seven assets were downloaded, and all six binary hashes matched the published manifest.

The downloaded Linux amd64 binary passed all 29 native CLI checks and the fixture-agent smoke (two local model requests, six hook invocations). Its main, Node-style Worker, nested Worker and Web Worker inventories exactly match the maintained-stdlib feature baseline. Checks cover version, arithmetic, imports, Intl, streams and process ownership, offline docs and aliases, positional I/O over TCP/Unix, signal delivery, timeout/cancellation, removed REPL behavior and legacy log rendering. No further real-provider calls were made during publication checks.

Embedded build information confirms the release-tag revision, `vcs.modified=false`, go-quickjs v0.27.0, all expected dependency versions and the absence of an embedded x/term dependency. The versioned ChatGPT helper matches the tagged source byte-for-byte.

Downloaded assets and verification records are under `/tmp/noe-v1.10.0-published-kdm90dws/`; gate logs, clean source, local builds, initial failure evidence and smoke records are under `/tmp/noe-v1.10.0-release-npfmrpt0/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.10.0` (49,291,424 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.11.0 preparation — 2026-10-19

Checked source revision: `378ed576d5c6d9f4801b345f3a728bc6aecd5e13`. Gates and profile builds used a clean detached worktree, excluding the unrelated `agent-server-build.jsonl`. This preparation follow-up adds only this record; the release tag includes it without changing the checked application or test source.

This release adds the `noe:http` entry point and incremental request uploads through the shared fetch implementation. It includes one-shot Request ownership, backpressure, abort/timeout and runtime cleanup, early-response preservation, English bundled docs, and a finite upload example. Existing entry points, finite-body replay, response streaming and read caps remain available. Incoming serve bodies still buffer up to the existing read cap; general full-duplex HTTP is not promised. See the [release notes](v1.11.0.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1 -timeout=180s` | Passed, 44.833 seconds |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1 -timeout=180s` | Passed, 41.48 seconds, including the prepared MCP SDK bundle |
| `CGO_ENABLED=0 go vet ./...` | Passed, 0.686 seconds |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed, 0.719 seconds |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1 -timeout=300s` | Passed, 67.228 seconds |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.11.0` | Passed; all local SHA256SUMS entries verified |
| Existing native CLI checks | All 29 passed: base APIs, docs/owned IO, REPL removal, cancellation and legacy-log rendering |
| Fixture-agent smoke | Passed: agent→run_js, instruction/context/hooks/counters; two local requests, six hook invocations |
| Four-mode API inventory | Main, Node-style Worker, nested Worker and Web Worker match the feature baseline; 41 topics, 100 details, 26 Node-style modules |
| HTTP upload and docs | Prefix→ACK→remainder/EOF through a transferred Request; wire length unknown and chunked, response bytes correct, CLI/JS docs identical; finite upload example passed |
| Embedded dependencies and source information | Retained versions including go-quickjs v0.27.0, no x/term, checked revision and `vcs.modified=false` |

All five gates ran before the builds. Environment: Linux amd64, Go 1.27.2 and C toolchain for race. E2E reused the prepared MCP SDK 1.32.1 bundle at `/tmp/noe-repl-removal-20261019-yzglhqqf/mcp-client.bundle.mjs`. Local Linux amd64 size: 49,332,384 bytes. Logs, clean source, builds, checksums, scripts and smoke records are under `/tmp/noe-v1.11.0-release-2_dsnb0k/`.

Before the version update, the [HTTP entry-point](../development/stdlib-step3-http-implementation.md) and [upload-streaming](../development/stdlib-step4-upload-implementation.md) changes passed independent code review, API comparisons, unit/race/E2E/vet and six-target compilation. The authorized real-provider upload task completed on retry after concurrent POST/ACK instructions were clarified; its initial failure and harness correction are retained in the implementation record. No additional real-provider request was made for release preparation.

Native execution was performed on Linux amd64; other targets have compilation evidence. The tag-triggered workflow and downloaded release assets are verified separately after publication.


## v1.11.0 Release validation — 2026-10-19

- Annotated tag: `v1.11.0`, pointing to `689dd1b36b749be692568b266c2dd7209793cab9`. The peeled remote tag matches the successful workflow commit and includes the checked source plus its preparation record.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/18): succeeded (API run ID 199, job ID 220).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.11.0): published, neither draft nor prerelease (Release ID 132). Its description matches the committed [release notes](v1.11.0.md).

The tag-triggered workflow passed the CGO-free unit/vet gates, built all six profile targets and uploaded the binaries plus `SHA256SUMS`. All seven assets were downloaded, and all six binary hashes matched the published manifest.

The downloaded Linux amd64 binary passed all 29 native CLI checks and the fixture-agent smoke (two local model requests, six hook invocations). Its HTTP upload smoke also passed: a fresh Go receiver acknowledged the prefix before producer EOF, the transferred Request sent all seven bytes, CLI and JavaScript docs matched, and the finite upload example completed. Its main, Node-style Worker, nested Worker and Web Worker inventories exactly match the maintained-stdlib feature baseline. Checks cover version, arithmetic, imports, Intl, streams and process ownership, offline docs and aliases, positional I/O over TCP/Unix, signal delivery, timeout/cancellation, removed REPL behavior and legacy log rendering. No further real-provider calls were made during publication checks.

Embedded build information confirms the release-tag revision, `vcs.modified=false`, go-quickjs v0.27.0, all expected dependency versions and the absence of an embedded x/term dependency. The versioned ChatGPT helper matches the tagged source byte-for-byte.

Downloaded assets and verification records are under `/tmp/noe-v1.11.0-published-0yndwi_x/`; gate logs, clean source, local builds and smoke records are under `/tmp/noe-v1.11.0-release-2_dsnb0k/`. The repository-root `./noe` is the verified published Linux amd64 binary and reports `noe v1.11.0` (49,332,384 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.12.0 preparation — 2026-10-19

Checked source revision: `65319265f65a4397771c37391204be829b5c606d`. The five gates and profile builds used a clean detached worktree; the unrelated `agent-server-build.jsonl` was excluded. This preparation entry is a documentation-only follow-up and changes no checked application or test source.

This release streams incoming HTTP bodies through the shared serve implementation, dispatching after headers and reading on demand. It includes bounded reads, input/response lifetime separation, early responses, Expect ordering, graceful/forced shutdown, English docs and a finite receive example. Existing entry points, read-cap behavior, outgoing streaming and WebSocket integration remain. General full-duplex HTTP is not guaranteed. See the [release notes](v1.12.0.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1 -timeout=180s` | Passed, 45.621 seconds |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1 -timeout=180s` | Passed, 41.499 seconds |
| `CGO_ENABLED=0 go vet ./...` | Passed, 0.755 seconds |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed, 0.724 seconds |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1 -timeout=300s` | Passed, 61.002 seconds (second attempt; see below) |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.12.0` | Passed; all SHA256SUMS entries verified |
| Existing native CLI checks | All 29 passed: base APIs, docs/owned IO, REPL removal, cancellation and legacy logs |
| Fixture-agent smoke | Passed: agent/run_js, instructions, context, hooks and counters; two local model requests and six hook invocations |
| Four-mode inventory | Main, Node-style Worker, nested Worker and Web Worker match the feature baseline; 26 Node modules, 41 topics and 100 details |
| HTTP upload smoke | Transferred Request and prefix→ACK→remainder/EOF, binary bytes, matching CLI/JS docs and finite upload example passed |
| HTTP receive smoke | Independent client withholds remainder/EOF until handler ACK; seven bytes/sum689/HTTP200, matching CLI/JS docs, finite receive example and listener rebind passed |
| Build/source/dependencies | Checked revision, vcs.modified=false, pinned go-quickjs v0.27.0 and unchanged dependencies; no x/term |

The first full race attempt failed an unchanged nativeio test's immediate `runtime.Busy()` assertion (`TestNetListenTCPAddressAcceptAndIndependentClose`); it did not report a data race. The nativeio code and its tested initialization path have no changes in this release. Twenty focused race repetitions passed, then the same full race command passed on the unchanged checked commit. The failed log and first-attempt checks are retained as race-attempt1.log and checks-attempt1.json alongside race-retry.json. No test was skipped or relaxed and no product source changed to obtain the pass.

Environment: Linux amd64, Go 1.27.2, C toolchain for race. The short disk-backed Go temporary directory `/var/tmp/n12-xn9k3118` avoids the feature run's tmpfs capacity and Unix-socket path-length issues. E2E reused the prepared MCP SDK 1.32.1 bundle. Logs, clean source, local binaries, checksums and scripts are under `/home/agent/.cache/noe-v1.12.0-release-kgnfqe53`. Native execution on other targets was not performed.

Before the version update, the [feature record](../development/stdlib-step5-receive-implementation.md) passed independent code review with no remaining P0–P3, full unit/race/E2E/vet and six-target compilation. Its real OpenCode Go / deepseek-v4.1-flash receive task succeeded in one basic task, spontaneously consulting docs, receiving before EOF, saving the result, closing the listener and answering. The feature's reviewed 14-file manifest is unchanged. No additional real-provider request was made for this release preparation.

The tag-triggered workflow and downloaded release assets are verified separately after publication.


## v1.12.0 Release validation — 2026-10-19

- Annotated tag: `v1.12.0`, pointing to `61a3be28e2c250a4c88b5eef7960f73b0adf697d`. The peeled remote tag matches the successful workflow commit and includes the checked source plus the preparation record.
- [Forgejo release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/19): succeeded (API run ID 200, job ID 221).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.12.0): published, neither draft nor prerelease (Release ID 133). Its description matches the committed [release notes](v1.12.0.md).

The workflow passed its CGO-free unit/vet gates, built all six targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; all six binary hashes matched the manifest.

The downloaded Linux amd64 binary passed all 29 retained native CLI checks and the fixture-agent smoke (two local model requests, six hook invocations). Both HTTP smokes passed: outgoing transferred-Request streaming and incoming demand-driven receiving, with independent prefix acknowledgements before producer EOF, correct binary results, matching CLI/JavaScript docs, and finite upload/receive examples. The receive listener was released and rebound. Main, Node-style Worker, nested Worker, and Web Worker inventories exactly match the maintained feature baseline. No additional real-provider request was made during publication.

Embedded build information confirms the tagged revision, vcs.modified=false, pinned go-quickjs v0.27.0, unchanged dependency versions, and no x/term. The versioned ChatGPT helper matches the tagged source byte-for-byte. Downloaded assets and verification records are under `/home/agent/.cache/noe-v1.12.0-published-7txm_pzw`; gates, clean source, local builds and publication scripts are under `/home/agent/.cache/noe-v1.12.0-release-kgnfqe53`. The repository-root `./noe` was updated to the verified published Linux amd64 binary and reports `noe v1.12.0` (49361056 bytes).

This documentation-only verification commit follows publication without moving the release tag. Native execution on macOS, Windows and arm64 remains unverified.


## v1.13.0 preparation — 2026-10-19

Checked source revision: `def64e1f165a82858dfb03c634d3d35a92393bf0`. All five gates and profile builds used a clean detached worktree. The user's unrelated `agent-server-build.jsonl` was not copied, read, or staged. This preparation record is a documentation-only follow-up; the release tag includes it without changing checked application or test source.

This release contains Step6's internal standard-library composition, shared output ownership, per-Worker DNS loop binding, installation-error cleanup, and an English internal Go embedding example. Step7 is planned and independently reviewed, but remains unimplemented. The module remains `noe`, the library packages remain internal, and public `/v2` imports are not provided. The user's policy is to use v1.13.0 daily, fix small bugs, and decide on v2.0.0 after confidence from use. See the [release notes](v1.13.0.md).

| Check | Result |
| --- | --- |
| `CGO_ENABLED=0 go test ./... -count=1 -timeout=180s` | Passed, 41.642 seconds |
| `CGO_ENABLED=0 go test -tags=e2e ./... -count=1 -timeout=180s` | Passed, 41.449 seconds |
| `CGO_ENABLED=0 go vet ./...` | Passed, 0.182 seconds |
| `CGO_ENABLED=0 go vet -tags=e2e ./...` | Passed, 0.202 seconds |
| `CGO_ENABLED=1 GORACE=atexit_sleep_ms=0 go test -race ./internal/... -count=1 -timeout=300s` | Passed, 61.247 seconds |
| Six CGO-free profile builds, `-trimpath -s -w -X noe/internal/cli.Version=v1.13.0` | Passed; SHA256SUMS entries verified |
| Native CLI checks | All 29 passed: base APIs, docs/owned IO, REPL removal, cancellation and legacy logs |
| Fixture agent | Passed: instructions, context, hooks, run_js and counters; two local model responses and six hook invocations |
| Four-mode inventory | Main, Node Worker, nested Worker and Web Worker match the Step6 baseline; 119/119/119/129 globals, 26 Node modules, 41 topics and 100 details |
| HTTP upload/receive | Independent prefix/ACK barriers, binary bytes, source ownership, CLI/JS docs, finite examples and listener rebind passed |
| Internal Go host example | Passed: docs lookup and borrowed IO pipe without CLI/agent imports |
| Build/source/dependencies | Checked revision, vcs.modified=false, pinned go-quickjs v0.27.0, unchanged dependencies and no x/term |

The initial gate run on `7497144de7659c76126cb8dcba73bd1a2a872cac` passed unit/E2E/vet but failed TestNetListenUnixPrePublishReplacementSurvives/file at its immediate Busy assertion, without a data-race report. The engine posts its Promise callback before ending the corresponding AsyncWork, so Promise completion alone did not join the native producer. A test-only correction adds a bounded Host.wg barrier before the unchanged Busy assertion in that test and the previously affected TCP close test. Independent limited review reported no P0–P3; twenty focused race repetitions passed. The final five gates use the corrected checked commit. Initial logs and checks-attempt1.json are retained; no production behavior or engine code was changed or test skipped.

Environment: Linux amd64, Go 1.27.2, C toolchain for race. Short disk-backed temporary path: `/var/tmp/n13-xtnwdxg2`. E2E reused the prepared MCP SDK bundle. Native execution on other targets was not performed. Logs, clean source, six local binaries, checksums and scripts are under `/home/agent/.cache/noe-v1.13.0-release-5gy52pum`.

The [Step6 verification record](../development/stdlib-step6-composition-implementation.md) already passed independent code review and limited re-review with no remaining P0/P1/P2, full unit/race/E2E/vet, six-target builds and test compilation. Its real OpenCode Go / deepseek-v4.1-flash basic task used ten model requests across an initial incomplete attempt and a successful retry that explicitly named noe:http. Both attempts are recorded; the successful retry spontaneously used docs, verified a loopback response, saved the result, closed its listener and answered. No additional real-provider request was made during release preparation.

The socket-test correction was independently reviewed by `/root/stdlib_step6_code_review` with P0/P1/P2/P3 all zero; its bounded completion wait leaves Busy, replacement identity and communication assertions in place. The review and focused-repeat evidence are saved as socket-review.json and socket-completion-race.log.

The tag-triggered workflow and downloaded release assets are verified separately after publication. This release does not claim that daily-use stabilization or Step7 implementation has finished.


## v1.13.0 Release validation — 2026-10-19

- Annotated tag: `v1.13.0`, pointing to `667b586b22b8dc5e42aa74f494e49625bf1bad5a`. The peeled remote tag matches the successful workflow commit and contains the checked source plus the preparation record.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/20): succeeded (API run ID 201).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.13.0): published, neither draft nor prerelease (Release ID 134). Its body matches the committed [English notes](v1.13.0.md).

The actual runner passed unit tests and vet, built all six targets and uploaded the six binaries plus SHA256SUMS. All seven assets were downloaded and every binary hash matched the published checksums. The downloaded Linux amd64 binary passed the native CLI checks, fixture agent/run_js/hooks, four-mode API inventory, independent HTTP upload and receive barriers, docs equality, finite examples and listener cleanup. No model-provider request was made for publication verification.

Build information confirms the tagged revision with vcs.modified=false, go-quickjs v0.27.0, unchanged dependency versions and no x/term. The versioned ChatGPT helper matches the tagged source. Published downloads and verification records are under `/home/agent/.cache/noe-v1.13.0-published-c5qpqpe8`; source, gates, local builds and publication scripts are under `/home/agent/.cache/noe-v1.13.0-release-5gy52pum`.

The repository-root `./noe` was updated from the verified published Linux amd64 binary and reports `noe v1.13.0` (49373344 bytes). Native execution on other targets remains unverified. This documentation-only follow-up does not move or replace the release tag. Daily-use stabilization before v2.0.0 remains future work, and Step7 remains planned and unimplemented.


## v1.14.0 preparation — 2026-10-19

Checked source revision: `932b474ba883a7e2947afc2a72a7df6f168b7329`. Gates and six profile builds used a clean detached worktree; unrelated `.gitignore`, `.zed/`, `agent-server-build.jsonl`, `_refs/`, and the repository-root distribution binary were excluded. This preparation entry is documentation-only and changes no checked application or test source.

This release includes Steps 7.1 and 7.2: canonical `/v2` source module, public `stdlib` and `agent` Go packages, shared internal agent bridge, explicit separate NOE execution and context-bound lifetimes, external consumer tests and English guides/examples. The executable remains on the v1 line. A v1.14.0 tag is not a valid v2 Go module version; development embedding uses the documented source checkout/local replacement until an authorized v2 publication. Daily-use stabilization and the v2 release remain future work. See the [English release notes](v1.14.0.md).

| Check | Result |
| --- | --- |
| `go test ./... -count=1 -timeout=300s` | Passed, 46.09 seconds |
| `go test -tags=e2e ./... -count=1 -timeout=300s` | Passed, 42.664 seconds |
| `go vet ./...` | Passed, 0.913 seconds |
| `go vet -tags=e2e ./...` | Passed, 0.949 seconds |
| `go test -race ./internal/... ./stdlib/... ./agent/... -count=1 -timeout=300s` | Passed, 70.249 seconds |
| Six CGO-free profile builds | Passed, `-trimpath -s -w -X forge.harakara.site/littleisland/noe/v2/internal/cli.Version=v1.14.0`; SHA256SUMS verified |
| Native Linux CLI checks | All 29 passed; fixture agent ran two local requests and six hooks |
| Four-mode inventory | Identical baseline: globals 119/119/119/129, 26 Node modules, 41 topics and 100 details |
| HTTP upload/receive | Prefix/ACK before EOF, binary bytes, CLI/JS docs equality, finite examples and listener rebind passed |
| Go embedding and external agent | Generic example, agent example and outside consumer reference passed with the v1.14.0 executable |
| Build/source/dependencies | Checked revision, vcs.modified=false, go-quickjs v0.27.0, unchanged dependency versions and no x/term |

The first E2E attempt failed only because `TestEvalAndCLICommands/version` still expected `noe v1.13.0`. That expectation was corrected to v1.14.0 in a test-only commit, and the full E2E gate passed. The failed log/checks and exact one-line diff are retained as e2e-attempt1.log, checks-attempt1.json and version-test-correction.diff. The initial unit result and native/embedding smokes were retained from `ceab45505bf6977144199c3f16eea3a65573e199` because the sole subsequent change was that E2E expectation; application and default-unit source are identical. Builds were regenerated at the corrected checked revision and their clean build information and checksums reverified. No test was weakened or skipped.

Before release preparation, [Step7.1](../development/stdlib-step7-library-implementation.md) and [Step7.2](../development/stdlib-step72-agent-implementation.md) passed independent review (final P0–P3 all zero), full unit/race/E2E/vet, outside local-replace and synthetic no-replace artifact consumers, and six-target compilation. The generic stdlib closure remains 257 packages with no agent/provider SDK dependency. Step7.2's actual external Go consumer used OpenCode Go / deepseek-v4.1-flash / effort auto, three model requests and two run_js calls to save and reread count3/total31, then verify task completion and a final answer. No additional real-provider requests were made for this release.

Environment: Linux amd64, Go 1.27.2 and C toolchain for race. Go temporary directory: `/var/tmp/n14`. E2E reused the prepared MCP SDK bundle. Raw logs, clean source, six binaries, checksums and scripts: `/home/agent/.cache/noe-v1.14.0-release-bcw68s4d`. Native execution on other targets is unverified. The tag-triggered workflow and downloaded assets are verified separately after publication.


## v1.14.0 Release validation — 2026-10-19

- Annotated tag: `v1.14.0`, pointing to `d086281c691b541daf929f507bfca0e4ef81eeca`. The peeled remote tag matches the successful workflow commit and includes the checked code plus its preparation record.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/21): succeeded (API run ID 202).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.14.0): published, neither draft nor prerelease (Release ID 135). Its body matches the committed [English notes](v1.14.0.md).

The actual runner passed its CGO-free unit/vet gates and built all six profile targets. All seven published assets were downloaded; all six binary hashes matched SHA256SUMS. The downloaded Linux amd64 binary reports `noe v1.14.0` and passed all 29 native CLI checks, fixture agent/run_js/hooks, the unchanged four-mode API inventory, HTTP upload/receive prefix-before-EOF barriers, docs equality, finite examples and listener rebind. The external Go consumer reference also passed against this downloaded binary, including real child NOE execution, provider/decision/image injection, queue/observe/interrupt, active-request Close cleanup and Auth fixtures. No additional model-provider request was made during publication.

Build information confirms the tagged revision with vcs.modified=false, go-quickjs v0.27.0, unchanged dependency versions and no x/term. The versioned ChatGPT helper matches the tagged source. Published downloads are under `/home/agent/.cache/noe-v1.14.0-published-6oyku759`; raw checks, local builds and publication records are under `/home/agent/.cache/noe-v1.14.0-release-bcw68s4d`. The existing repository-root binary was preserved. Runtime behavior on non-Linux targets remains unverified.

This documentation-only follow-up does not move the release tag. The CLI release stays on v1; there is no v2 tag or claim of a downloadable v2 Go module. Daily use and small bug fixes precede the decision to publish v2.0.0.


## v1.14.1 preparation — 2026-10-20

Checked source revision: `1a137150b2f298c415afa2ae3cb03bf5cede4ab6`. Gates and all six profile builds used a clean detached worktree. The unrelated `agent-server-build.jsonl` and ignored local files were excluded. This preparation entry and the release-note validation paragraph are documentation-only follow-ups and change no checked application or test source.

This patch adds fixed built-in agent-provider retries (three attempts, 2-second and 4-second waits), preserves cancellation and committed history, avoids replaying hooks/tools, and keeps retry-specific events disabled. It also includes the typed two-line observer labels, consistent short control IDs with `agents --full`, concise context percentages, and one terminal context update per model request. Complete but invalid model responses are distinguished from stream transport failures so output-limit/refusal responses are not treated as retryable disconnections. See the [release notes](v1.14.1.md).

| Check | Result |
| --- | --- |
| `go test ./... -count=1 -timeout=300s` | Passed, 46.228 seconds |
| `go test -tags=e2e ./... -count=1 -timeout=300s` | Passed, 50.505 seconds |
| `go vet ./...` | Passed, 0.93 seconds |
| `go vet -tags=e2e ./...` | Passed, 0.928 seconds |
| `go test -race ./internal/... ./stdlib/... ./agent/... -count=1 -timeout=300s` | Passed, 69.954 seconds |
| Six CGO-free profile builds with `-trimpath`, stripped symbols and version `v1.14.1` | Passed; all local SHA256SUMS entries verified |
| Linux amd64 binary | Reports `noe v1.14.1`; build info matches the checked revision with `vcs.modified=false` |
| Built binary with local HTTP fixtures | Passed: one completed tool, HTTP 503 then truncated SSE then recovery, identical retry inputs, two logical requests/four HTTP attempts, six hook calls, no extra model/context/retry events |
| Shared retry and adapter fixtures | Passed: attempts at 0/2/6 seconds, exhaustion, permanent errors, cancellation/deadline during wait, isolated response state across both SDKs and Chat/Responses APIs |

The first E2E gate used `/var/tmp/n141-vkkqk2vc` as its temporary directory and failed only the Unix-socket observation case because its generated socket pathname exceeded the OS limit of 107 bytes. The same source and assertions passed with the shorter temporary directory `/tmp/n141`. The initial log and checks-attempt1.json are preserved; no application or test source was changed to bypass the failure.

Environment: Linux amd64, Go 1.27.2 and a C toolchain. E2E used the prepared MCP SDK bundle. Logs, clean checkout, local binaries, checksums and verification scripts are under `/home/agent/.cache/noe-v1.14.1-release-uegu4t7l`. No real model-provider request was made. Cross-builds establish compilation only; runtime behavior on macOS, Windows and arm64 remains unverified. The tag-triggered workflow and downloaded Release assets are verified separately after publication.


## v1.14.1 Release validation — 2026-10-20

- Annotated tag: `v1.14.1`, pointing to `877cea99604dc8dae2e8a87cd444c6538f9a320e`. The peeled remote tag matches the successful workflow commit and includes the checked code plus its documentation-only preparation record.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/22): succeeded (API run ID 203).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.14.1): published, neither draft nor prerelease (Release ID 136). Its body matches the committed [English notes](v1.14.1.md).

The workflow passed the CGO-free unit-test and vet gates, built all six targets and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded, and all six binary hashes matched the published checksums. The downloaded Linux amd64 binary reports `noe v1.14.1`, passed arithmetic, `agents --full` help and two-line context percentage checks, and recovered from a fixture HTTP 503 followed by a truncated SSE stream. Its retry input stayed identical, one completed tool ran once, six hook invocations were retained, two logical requests produced four HTTP attempts, and no intermediate model/context/retry events were added. Previously emitted partial thinking remained in JSONL. No real model-provider request was made.

Build information matches the tagged revision with `vcs.modified=false` and go-quickjs v0.27.0. The verified published Linux amd64 binary was installed to both the repository-root `./noe` and `~/.local/bin/noe`; their bytes match the downloaded asset. Downloads and verification are under `/home/agent/.cache/noe-v1.14.1-published-9881qqfr`, with pre-release evidence and publication scripts under `/home/agent/.cache/noe-v1.14.1-release-uegu4t7l`. Other targets have compilation evidence, not native execution validation.

This documentation-only follow-up does not move or replace the release tag. The release remains on the v1 executable line and does not publish a v2 Go module.

## v1.15.0 preparation — 2026-10-20

Application revision checked: `5680bd689aa0ed252b7234fe3fb563a3200007ac`. The corrected test-only revision is `e413cb67aff00111f9c39dfcdcb44d18c3635aac`; its sole source difference is the native socket-abort test synchronization described below. The release tag includes these changes plus this documentation-only preparation record.

This release adds `wait_task({agentId, commandId})`, retained task outcomes, initial-task command IDs in spawn receipts, the `.noe/events/` automatic log directory, and the Jev task-loop example. Queue acceptance/FIFO, human control commands, and observation output are preserved. The executable remains on the v1 line; no v2 Go module is published. See the [release notes](v1.15.0.md).

| Check | Result |
| --- | --- |
| `go test -p 2 -tags=e2e ./... -count=1` | Passed, 101.80 seconds; includes all default packages and the prepared local MCP SDK bundle |
| `CGO_ENABLED=1 go test -race -p 2 ./internal/... ./stdlib/... -count=1` | All packages except nativeio passed on the initial run; the corrected nativeio package passed its full race rerun below |
| `CGO_ENABLED=1 go test -race ./internal/nativeio -count=1` | Passed, 6.31 seconds, at the corrected test revision |
| Corrected `TestNetConnectValidationAndAbort` with race, `-count=20` | Passed |
| `go vet -tags=e2e ./...` | Passed |
| Six targets with `CGO_ENABLED=0 go list -export ./...` | Passed; compile-only, no local distribution artifacts |
| Native CGO-free binary | Reports `noe v1.15.0`; clean build information matches the application revision |
| Native binary with a local HTTP fixture | Passed: initial and queued task waits, concurrent waits, repeated retained result, exactly two model requests, no wait-specific events, bundled API docs, arithmetic, and bare `--events` saving under `.noe/events/` |

The initial race run caught an existing test synchronization error in `TestNetConnectValidationAndAbort`: Promise settlement can precede the producer returning from AsyncWork.Complete. The test checked Runtime.Busy before joining that producer. It now waits for the native host's producer wait group, following the existing adjacent test's pattern, before keeping the same retained-work assertion. Production code is unchanged. The initial failed log and all unaffected package passes are retained as `race-attempt1.log/json`; the corrected nativeio package and the targeted repeated race check passed. No assertion was removed or weakened.

The earlier real-provider workflow experiments completed before this release preparation. No new model-provider requests were made for the release checks. The Jev example's initial failing implementation is intentional and documented; copied corrected output passed its five acceptance tests.

Environment: Linux amd64, Go 1.27.2 and C toolchain. Clean checkout, checks, native binary, and publication scripts are under `/var/tmp/noe-v1.15.0-release-erkqfcd9`. Other targets have compilation evidence, not native runtime validation. The tag-triggered workflow and downloaded Release assets are verified separately after publication.

## v1.15.0 Release validation — 2026-10-20

- Annotated tag: `v1.15.0`, pointing to `f381b42299b7772597070f7067b54dd9f6eb7fe5`. The peeled remote tag matches the successful workflow commit.
- [Release workflow run](https://forge.harakara.site/littleisland/noe/actions/runs/23): succeeded (API run ID 204, job ID 225).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.15.0): published, neither draft nor prerelease (Release ID 137). Its body matches the committed [English notes](v1.15.0.md).

The workflow passed its CGO-free unit-test and vet gates, built all six profile targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; all six binary hashes matched the published checksums.

The downloaded Linux amd64 binary reports `noe v1.15.0` and passed arithmetic, bundled `wait_task` docs, and the local provider fixture covering initial/queued task IDs, concurrent task waits, repeated retained outcomes, exactly two model requests, no wait-specific events, and automatic event saving under `.noe/events/`. No external model-provider request was made.

Build information matches the tagged revision with `vcs.modified=false` and go-quickjs v0.27.0. The verified published Linux amd64 binary was installed to both repository-root `./noe` and `~/.local/bin/noe`; their bytes match the downloaded asset. Downloads, checksums, build information, fixture output, and publication records are under `/var/tmp/noe-v1.15.0-release-erkqfcd9`. Other targets have compilation evidence, not native execution validation. This record does not move or replace the release tag.


## v1.15.1 preparation — 2026-10-20

Checked source revision: `b997b082452b085013fdd649f1d670eae0fb0af8`, in a clean detached worktree. The release tag includes this source plus a documentation-only preparation record. The unrelated untracked `.noe/` and `agent-server-build.jsonl` were excluded.

This patch retains synchronous command failure details, isolates test agents from inherited connections, and expands run_js instructions and bundled recipes. See the [release notes](v1.15.1.md). Dependencies are unchanged and the executable remains on the v1 release line.

| Check | Result |
| --- | --- |
| CGO-free full unit suite | Passed, 70.4 seconds |
| Race: internal, stdlib and public agent packages | Passed, 178.15 seconds |
| E2E package with the prepared MCP SDK bundle; other packages passed in the preceding full-suite attempts | Passed, 48.31 seconds |
| Vet with E2E build tags | Passed, 7.32 seconds |
| CGO-free vet | Passed, 7.08 seconds |
| All six profile targets, CGO-free link-free compilation | Passed, 17.74 seconds |
| Native CGO-free binary | Reports `noe v1.15.1`; clean build information matches the checked revision |
| Native fixture checks | Passed: execFileSync/execSync failure code, stdout and stderr; unchanged success return; all six run_js recipes; initial/queued task waits and retained results; exactly two fixture model requests; no wait events; automatic event path; arithmetic |

The initial E2E attempt passed all packages except the Unix/observe socket case, whose generated pathname exceeded the OS limit of 107 bytes under `/var/tmp/n151-udm7sc87`. A second attempt changing only TMPDIR still used the original long pathname. The unchanged E2E package passed with both TMPDIR and GOTMPDIR set to `/var/tmp/n151`; all other packages passed in both full-suite attempts. Both failed logs and results are retained as `e2e-attempt1.log/json` and `e2e-attempt2.log/json`; no source or assertion was changed to bypass the failure. All test gates inherited an intentionally invalid `NOE_AGENT_CONNECTION`, verifying test-suite isolation while managed fixture children still worked.

Environment: Linux amd64, Go 1.27.2 and C toolchain for race. Evidence, clean checkout, native binary and publication scripts: `/var/tmp/noe-v1.15.1-release-xrvhlgw6`. No external model-provider request was made. Other targets have compilation evidence only. Workflow publication and downloaded assets are verified separately after tagging.


## v1.15.1 Release validation — 2026-10-20

- Annotated tag: `v1.15.1`, pointing to `1341d0820bfe0c8ddd36b5f8041240b3a74113ed`. The peeled remote tag matches the successful workflow commit.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/24): succeeded (API run ID 205).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.15.1): published, neither draft nor prerelease (Release ID 138). Its body matches the committed [English notes](v1.15.1.md).

The workflow passed its CGO-free unit and vet gates, built all six profile targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; all six binary hashes matched the published checksums.

The downloaded Linux amd64 binary reports `noe v1.15.1`. Both execFileSync and execSync retained exit code 7, stdout and stderr on failure, and successful execution still returned a string. All six run_js recipe lookups, initial and queued task waits, repeated retained outcomes, exactly two local fixture model requests, automatic event saving, arithmetic and the absence of wait-specific events passed. No external model-provider request was made.

Build information matches the tagged revision with vcs.modified=false and go-quickjs v0.27.0. The verified published binary was installed to repository-root `./noe` and `~/.local/bin/noe`; both match the downloaded bytes. Evidence and backups: `/var/tmp/noe-v1.15.1-release-xrvhlgw6`. Other targets have compilation evidence only. This documentation-only follow-up does not move the release tag.


## v1.15.2 preparation — 2026-10-21

Application revision checked: `3d17b3b3aa59d36be22313fdc5dc5713b6cd8ab2`, in a clean detached worktree. The test-only follow-up `f7dec0078139faab8fc935b856779d240a9b4ab0` updates the E2E version expectation from v1.15.1 to v1.15.2. The release tag includes both revisions and this documentation-only preparation record. Unrelated untracked `.noe/` files and `agent-server-build.jsonl` are excluded.

This patch fixes saved tool-output reuse, provider HTTP header merging, stream signal cleanup, and rooted-filesystem symbolic-link entry selection. It also clarifies agent guidance and current Go embedding documentation. See the [release notes](v1.15.2.md). Dependencies are unchanged; the executable remains on the v1 release line and does not publish a v2 Go module.

| Check | Result |
| --- | --- |
| CGO-free full unit suite | Passed, 64.52 seconds |
| Race: internal, stdlib and public agent packages | Passed, 188.96 seconds |
| Corrected E2E package, including MCP integration; other packages passed in the full-suite attempt | Passed, 51.79 seconds |
| Vet with E2E build tags | Passed, 2.69 seconds |
| CGO-free vet | Passed, 0.93 seconds |
| All six profile targets, CGO-free link-free compilation | Passed, 11.32 seconds |
| Native CGO-free binary | Reports `noe v1.15.2`; build information matches the checked application revision with `vcs.modified=false` |
| Native fixture checks | Passed: synchronous command errors and unchanged success return, all six run_js recipes, initial/queued task waits, retained outcomes, exactly two fixture model requests, automatic event saving, no wait-specific events, bundled docs and arithmetic |
| Changed Go formatting, streams.js Biome lint and committed diff check | Passed |

The first full E2E suite failed only because its version-display expectation still said v1.15.1 while the binary correctly reported v1.15.2. All other packages passed. The single expectation was corrected without changing application source or weakening the assertion; the full E2E package then passed from a separate clean worktree. The initial failed result and log are retained as `e2e.json` and `e2e.log`, with the corrected result in `e2e-corrected.json/log`. No full-suite rerun was needed for this test-only correction.

The earlier small-improvement validation had intermittent native network-test Busy assertions, as recorded in the [implementation record](../development/small-improvements-20261020.md). This release race run passed once without changing those tests or networking code. It does not establish that the previously observed intermittency is fixed.

The host shutdown interrupted preparation after the application commit and validation worktree creation, before push or tagging. The persistent worktree and scripts were recovered. The MCP SDK bundle formerly under /tmp was rebuilt offline from the local npm cache using the same pinned SDK 1.32.1 and esbuild 0.25.12; it is preserved under this release evidence directory. Test gates use an intentionally invalid inherited NOE_AGENT_CONNECTION, and short TMPDIR/GOTMPDIR paths avoid the known Unix-socket pathname limit.

Environment: Linux amd64, Go 1.27.2 and C toolchain for race. Evidence, clean worktrees, native binary, MCP bundle and publication scripts: `/var/tmp/noe-v1.15.2-release-8j6osrl8`. No external model-provider request was made. Other targets have compilation evidence only. Workflow publication and downloaded assets are verified separately after tagging.


## v1.15.2 Release validation — 2026-10-21

- Annotated tag: `v1.15.2`, pointing to `f66a751ef3938a302d1bed28fcf5826d907b5518`. The peeled remote tag matches the successful workflow commit.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/25): succeeded (API run ID 206).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.15.2): published, neither draft nor prerelease (Release ID 139). Its body matches the committed [English notes](v1.15.2.md).

The workflow passed its CGO-free unit and vet gates, built all six profile targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; all six binary hashes matched the published checksums.

The downloaded Linux amd64 binary reports `noe v1.15.2`. Both execFileSync and execSync retained exit code 7, stdout and stderr on failure, and successful execution still returned a string. All six run_js recipe lookups, initial and queued task waits, repeated retained outcomes, exactly two local fixture model requests, automatic event saving, arithmetic and the absence of wait-specific events passed. No external model-provider request was made.

Build information matches the tagged revision with vcs.modified=false and go-quickjs v0.27.0. The verified published binary was installed to repository-root `./noe` and `~/.local/bin/noe`; both match the downloaded bytes. Evidence and backup: `/var/tmp/noe-v1.15.2-release-8j6osrl8`. Other targets have compilation evidence only. This documentation-only follow-up does not move or replace the release tag.


## v1.16.0 preparation — 2026-10-21

Checked source revision: `5b820bbca869fb40663329789f1e9f06c3f3cd65`, in a clean detached worktree. The release tag includes this source plus this documentation-only preparation record. Unrelated untracked `.noe/` files and `agent-server-build.jsonl` are excluded.

This release combines stable per-instance sessions, explicit redelegation admission, retained context-status history, ranged task results and ChatGPT cache affinity with repository-wide test cleanup. See the [release notes](v1.16.0.md). Provider dependencies and agent lifetimes are unchanged; delegation workflow guidance remains external and no v2 Go module is published.

| Check | Result |
| --- | --- |
| CGO-free full unit suite | Passed, 33.62 seconds |
| Race: internal, stdlib and public agent packages | Passed, 142.06 seconds |
| Full E2E suite, including prepared MCP SDK bundle | Passed, 80.32 seconds |
| Long RPC slow integration gate | Passed, 35.05 seconds |
| Vet with E2E tags | Passed, 0.90 seconds |
| CGO-free vet | Passed, 0.86 seconds |
| All six profile targets, CGO-free link-free compilation | Passed, 21.78 seconds |
| Opt-in live probe compilation, no provider requests | Passed, 0.31 seconds |
| Provider-cache SDK probe build | Passed, 4.02 seconds |
| Native CGO-free binary | Reports `noe v1.16.0`; build info matches the checked source with `vcs.modified=false` and go-quickjs v0.27.0 |
| Native local HTTP fixture | Passed: two queued tasks keep one session ID and distinct run IDs, metadata-only waits, retained full and ranged results, exactly two model requests, automatic event saving, synchronous command errors, six run_js recipes and arithmetic |
| Independent cleanup review and bounded re-review | Passed after restoring the second final assistant → third queued instruction assertion; targeted queue test also passed |

The review covered all 43 changed files against the preceding cache-fix revision. It found one test-coverage regression in the ordered queue-history assertion; commit `5b820bb` restores that check, and the complete final suite above includes the correction. Earlier successful unit/vet/probe checks are retained separately as before-review evidence. No product behavior was changed to accommodate a failing test. Stale test fixtures now match retained status history, stable sessions and explicit delegation permission; the context-policy fixture still distinguishes inherited 0.2 from default 0.1 trimming.

Retired low-level and OpenCode investigation implementations are removed from the active suite, with historical findings and source revision preserved. Repeated CLI builds are shared, single-attempt classification avoids duplicated backoff waits, startup/RSS measurements are benchmarks, and the long RPC test remains an explicit pre-release gate. Test/probe cleanup removes a net 1,919 lines.

Environment: Linux amd64, Go 1.27.2 and C toolchain for race. Checks inherited an intentionally invalid `NOE_AGENT_CONNECTION`; both TMPDIR and GOTMPDIR use a short path to avoid the known Unix-socket pathname limit. MCP uses the same offline-prepared SDK 1.32.1 bundle from v1.15.2. Evidence, clean checkout, native binary and publication scripts: `/var/tmp/noe-v1.16.0-release-20261021`. No external model-provider request was made for these release gates. Other targets have compilation evidence only. Workflow publication and downloaded assets are verified separately after tagging.


## v1.16.0 Release validation — 2026-10-21

- Annotated tag: `v1.16.0`, pointing to `55e16eb73eafd227cdca9ffbe878e85bc97b7dab`. The peeled remote tag matches the successful workflow commit; its only change from the checked source is the documentation-only preparation record.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/26): succeeded (API run ID 207, job ID 228).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v1.16.0): published, neither draft nor prerelease (Release ID 140). Its body matches the committed [English notes](v1.16.0.md).

The workflow passed its CGO-free unit and vet gates, built all six profile targets, and uploaded six binaries plus SHA256SUMS. All seven assets were downloaded; all six binary hashes matched the published checksums.

The downloaded Linux amd64 binary reports `noe v1.16.0`. The local HTTP fixture confirmed that two queued tasks keep the same session ID and separate run IDs, metadata-only waits omit answers, retained answers can be fetched whole or in byte ranges, repeated waits preserve the initial result, and exactly two model requests occur. Automatic event saving, the absence of wait-specific events, synchronous command failure details, all six run_js recipes, bundled docs and arithmetic also passed. No external model-provider request was made.

Build information matches the tagged revision with `vcs.modified=false` and go-quickjs v0.27.0. The verified published Linux amd64 binary was installed to repository-root `./noe` and `~/.local/bin/noe`; both match the downloaded bytes. Evidence and backup: `/var/tmp/noe-v1.16.0-release-20261021`. Other targets have compilation evidence only. This documentation-only follow-up does not move or replace the release tag.


## v2.0.0 preparation — 2026-10-21

At completion of local preparation, publication was pending. No v2.0.0 tag,
push, Release upload, or installed-binary replacement was performed in that stage. The release target is the
CLI and the first stable `forge.harakara.site/littleisland/noe/v2` module tag.
See the [release notes](v2.0.0.md) and [migration guide](../v2-migration.md).

Checked base revision: `fa43be492122e930e9299089f69f7513c3908031`, plus the
local v2.0.0 version/test updates, release definitions and documentation, and
the test-only native producer join described below. The default CLI version,
unit and E2E expectations are v2.0.0. Engine and provider dependencies are unchanged.
`/var/tmp/noe-v2-release-prep-w7neo8yb/inputs.json` records the exact tested code/profile hashes; the final
changed-file manifest and patch are kept in the same evidence directory.

The release profile and active reference commands now include public
`stdlib/...` and `agent/...` in race checking and replace the removed long-RPC
test with `TestGoClientLongModelAndToolWait` in `./agent`. Before correction,
the stale command returned success with `[no tests to run]`; the corrected
verbose gate actually executed all four model/tool wait and cancellation cases.
The tag-triggered workflow's unit/vet/build/upload behavior remains unchanged,
including all six targets and the v2 ldflags path.

| Preparation check | Result |
| --- | --- |
| CGO-free full unit suite | PASS, 17.504s |
| Race: internal, stdlib and public agent packages | PASS, 82.917s after the test-only correction below |
| Full E2E with prepared MCP SDK bundle | PASS, 49.901s |
| Sustained Go Client waits and cancellation | PASS, 30.669s; model/tool normal cases each waited 30s, both cancellation cases passed |
| CGO-free vet with E2E tags | PASS, 0.366s |
| Six profile targets, CGO-free link-free compilation | All PASS, 7.030s total |
| External stdlib consumer | local replace and isolated module artifact build/run PASS; six consumer cross-builds PASS |
| External model/auth/log/Go Host consumer | both portable and Go Host modes PASS with local replace and isolated module artifact |
| Native release-flags build | Reports `noe v2.0.0`; arithmetic and lazy agent/model/log bindings PASS without provider calls |
| Profile/workflow/docs | YAML parsed, current check names/paths and shell syntax verified; actionlint PASS excluding its unsupported Forgejo context; equivalent temporary GitHub-context copy also PASS; local links and diff checks PASS |

The first full race attempt failed `TestNetStartSignalStopsOnlyPendingDial`
with `closed connection retained active work: true`, without a DATA RACE warning.
The test awaited Promise settlement and then immediately checked Runtime.Busy.
As in previously corrected adjacent socket tests, AsyncWork.Complete can post
its Promise callback before the producer's final Done. The test now uses the
existing bounded `waitNetOperations` barrier before the same Busy assertion.
Communication, late-abort, and retained-work assertions remain intact; no
production networking code, skips, or expected values changed. The exact
first-attempt scheduling cannot be established from its log alone. Thirty
focused race repetitions passed, followed by the complete final gates above.
`attempt1-race.log`, `attempt1-results.json` and `nativeio-focused-race.log`
retain the failure and follow-up. This does not claim to eliminate every
previously recorded intermittent socket assertion.

Earlier live validation on the checked base, whose functional implementation
is unchanged by this preparation:

- All 41 JS/MJS example files were exercised through 40 execution checks,
  9 HTTP server fixture tests and one real Firefox check. OpenRouter,
  OpenCode Go, ChatGPT, image generation/reading, Exa and task-loop reviews
  used actual services. Full file mapping and results:
  `/var/tmp/noe-examples-v2-glpym7ir/REPORT.md` and `results.json`.
- A single NOE builder agent created a separate-module Go HTTP daemon using
  stdlib, model.Service and Host/Client directly, without a NOE executable
  dependency. Build, three Go tests, repeated real-agent calculations,
  health under load, deadlines/disconnect recovery and live-tool shutdown
  passed. SIGINT joined agent/tool plus eval in 0.032s; the observer's
  SIGTERM check exited normally in 0.153s. Evidence:
  `/var/tmp/noe-resident-otwho36_/MONITOR_REPORT.md` and app logs.
- The supplemental daemon test initially assumed live stdout notification.
  Its failed evidence was retained and its marker-based retry passed.
  A separate local-provider comparison of old 1.16.0 and v2 showed both
  deliver captured stdout after the tool ends; this was not a v2 regression.
- A 64x64 quadrant image was once described incorrectly by the model; a
  generated sailboat image was described correctly on follow-up. The small
  image misrecognition cause is unconfirmed and no image transport regression
  was established. Long-term continuous operation was not tested.

Environment: Linux amd64, Go 1.27.2; C toolchain for race. Other platforms have
compilation evidence only. New preparation gates use fixtures and make no real
provider calls. The MCP bundle is the existing offline SDK 1.32.1/esbuild 0.25.12
artifact. A short TMPDIR/GOTMPDIR avoids Unix pathname limits. Detailed logs,
commands, results, native binary and independent consumer artifacts:
`/var/tmp/noe-v2-release-prep-w7neo8yb`. The consumer's v2.0.0-dev.0 is a local artifact-test version;
it is not a downloaded published release.

Before tagging, commit the prepared changes and identify that commit in the
publication record. At authorized publication, update the preparation labels
in the READMEs/release index/notes, create and push the v2.0.0 tag, then verify
the workflow, Release body and all downloaded assets/checksums. Also create a
clean module outside this checkout and fetch/build/run the published
`forge.harakara.site/littleisland/noe/v2/stdlib@v2.0.0` and agent example without
local replace or the synthetic proxy. Record selected module/engine versions;
only that post-publication check establishes real module availability.


## v2.0.0 publication authorization and focused test review — 2026-10-21

The user explicitly authorized release of v2.0.0 after reviewing preparation
and requesting an independent critical examination of test integrity. The
review found no mandatory finding or release blocker in its focused scope.
It confirmed that the native producer wait does not close/cancel resources,
that real OS process cleanup tests remain despite removal of obsolete
per-VM PID checks, and that cancellation/queue/result/control assertions have
replacement coverage through public Go or actual CLI execution.

Two temporary overlays deliberately broke socket keepalive release and
changed task cancellation into instance-wide cancellation. Existing tests
failed on Busy=true and the incorrectly cancelled remaining queue,
respectively. An independent focused race run passed 30 repetitions. This
was a focused review of changed/deleted tests and major replacements, not an
exhaustive one-to-one audit of every test. No source changed during review;
524 source hashes were preserved. Report and copied negative-control logs:
`/var/tmp/noe-v2-release-prep-w7neo8yb/test-integrity-review/`.

The tag includes the already tested preparation and documentation finalization.
Publication, workflow execution, actual module download and downloaded-binary
verification are recorded separately below after they complete.


## v2.0.0 Release validation — 2026-10-21

- Annotated tag: `v2.0.0`, pointing to `0dc3cbf7a57062d07439536cc70b83640e82c2a1`. The peeled remote tag matches the successful workflow commit.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/27): succeeded (API run ID 208, job ID 229).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.0.0): published, neither draft nor prerelease (Release ID 141). Its body matches the committed [English notes](v2.0.0.md).

The actual workflow passed the CGO-free unit and vet gates, built Linux/macOS/
Windows binaries for amd64 and arm64 with the v2 ldflags path, and uploaded all
six binaries plus SHA256SUMS. All seven assets were downloaded, and all six
binary hashes matched the published checksum file.

The downloaded Linux amd64 binary reports `noe v2.0.0`. Build information
matches the tagged commit with `vcs.modified=false`, `CGO_ENABLED=0` and
`go-quickjs v0.27.0`. Native local-fixture smoke checks passed: two queue tasks
keep one session ID and separate run IDs, metadata-only waits omit answers,
retained full/ranged reads and repeated waits preserve both task outcomes,
exactly two local model requests occur, automatic events contain no wait-only
events, synchronous command failures retain stdout/stderr and exit 7,
all six run_js recipe lookups and arithmetic succeed. The instance is stopped
using the v2 `stop_agent` API. These publication checks made no real model calls.

The first stable Go module was also verified from two clean modules outside
the checkout. The actual commands fetched:

```sh
go get forge.harakara.site/littleisland/noe/v2/stdlib@v2.0.0
go get forge.harakara.site/littleisland/noe/v2/agent@v2.0.0
```

Neither module uses local replace or the synthetic artifact proxy. Both
examples built and ran, `go mod verify` passed, and selected versions are
`forge.harakara.site/littleisland/noe/v2 v2.0.0` and
`github.com/go-quickjs/go-quickjs v0.27.0`. The agent example returned
`The total is 31.` using its deterministic provider. Downloaded module files
`go.mod`, `agent/host.go`, `stdlib/profile.go` and `internal/cli/cli.go` match
the tagged source bytes. This establishes published-module retrieval in
addition to the earlier local/artifact consumer tests.

The verified published Linux amd64 binary was atomically installed to
repository-root `./noe` and `~/.local/bin/noe`; both match the downloaded bytes
and report v2.0.0. Previous binaries were backed up before replacement.
Evidence, downloaded assets, source/version checks, smoke logs and backups:
`/var/tmp/noe-v2.0.0-release-jmsxcwez`. Other targets have build/checksum evidence only;
native macOS/Windows/arm64 execution and long-term continuous operation were
not tested. This documentation-only follow-up does not move or replace the
v2.0.0 release tag.


## v2.0.1 preparation — 2026-10-21

Checked source revision: `37b55fd38ce2d89ab20116a4751c72db7c4d6510` in a clean detached
worktree. The release tag adds this documentation-only evidence record without
changing the tested application or test source. The unrelated active agent
JSONL under `.noe/events/` is excluded.

This patch displays human CLI queue/steer instructions in observation output
and adds the resident Go stdlib HTTP host example. CLI/JS/Go call signatures
and return values, the Go toolchain requirement, engine and provider dependencies
are unchanged. Accepted command events now include instruction text; subsequent
states omit it. See the [release notes](v2.0.1.md).

| Pre-tag check | Result |
| --- | --- |
| Full race: internal, stdlib and public agent packages | PASS, 89.389s |
| CGO-free full unit/E2E suite (`go test -tags=e2e ./... -count=1`) | PASS, 49.882s |
| Sustained Go Client model/tool waits and cancellation | PASS, 30.758s; all four cases actually executed |
| CGO-free vet including E2E tags | PASS, 1.090s |
| All six profile targets, CGO-free link-free compilation | PASS, 13.864s; no local distribution builds |
| Native release-flags binary | Reports `noe v2.0.1`; arithmetic succeeds, clean build metadata matches the checked commit |
| Focused implementation checks | CLI queue/steer text appears while the provider is blocked; plain multiline text, ID-only later states, hidden initial queue and live/saved equivalence PASS |
| Resident Go host | Request/VM isolation, deadlines, cancellation and shutdown cleanup tests PASS; built-binary HTTP/SIGTERM smoke, copy-out module build and systemd unit syntax checks PASS |
| Independent implementation review | No concrete findings in the observe change; the embedding example's null-element input issue was corrected and re-reviewed before its commit |

The full release gates above passed on their first attempt. Focused change
checks also passed before release preparation, including targeted race and vet.
The systemd example was syntax-checked, not installed as a user service.
Long-term continuous operation and native execution on non-Linux-amd64 targets
were not tested. No external model-provider calls were made for this patch's
implementation or release checks.

Environment: Linux amd64, Go 1.27.2, C toolchain for race. Short TMPDIR/GOTMPDIR
paths avoid Unix-socket pathname limits. Commands, per-gate logs, timings,
clean source worktree and the native binary are retained at
`/var/tmp/noe-v2.0.1-release-0lJV8Q`. Publication, published-module retrieval and downloaded
asset verification are recorded separately after tagging.


## v2.0.1 Release validation — 2026-10-21

- Annotated tag: `v2.0.1`, pointing to `e18524cb10582191b19e410b3aea2fbfbc2a001e`. The peeled remote tag matches the successful workflow commit; its only change from the checked source is the preparation evidence record.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/28): succeeded (API run ID 209, job ID 230).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.0.1): published, neither draft nor prerelease (Release ID 142). Its body matches the committed [English notes](v2.0.1.md).

The workflow passed its CGO-free unit-test and vet gates, built all six profile
targets, and uploaded the binaries plus SHA256SUMS. All seven assets were
downloaded; every binary hash matched the published checksum file.

The downloaded Linux amd64 binary reports `noe v2.0.1`. Build information
matches the tagged revision with `vcs.modified=false`, `CGO_ENABLED=0` and
go-quickjs v0.27.0. The actual human-control CLI E2E test also passed against
the downloaded binary: a TestMain-only temporary overlay selected that binary
instead of rebuilding the CLI, while preserving the tagged test's assertions.
It verified live queue/steer instruction visibility while the provider was
blocked, literal multiline text, ID-only later states, hidden initial queue,
live/saved-log equivalence, conversation continuity, interruption and cleanup.

The native fixture smoke also passed stable queue sessions, separate run IDs,
metadata-only waits, retained/ranged results, synchronous command failure
details, bundled docs, six run_js recipes and arithmetic. No real model-provider
requests were made.

Two clean modules outside the checkout fetched the actual published
`stdlib@v2.0.1` and `agent@v2.0.1`, without local replacement or a synthetic
proxy. Both examples built and ran, and `go mod verify` passed. Selected versions
are `forge.harakara.site/littleisland/noe/v2 v2.0.1` and
`github.com/go-quickjs/go-quickjs v0.27.0`. The deterministic agent returned
`The total is 31.`.

The verified downloaded Linux amd64 binary was atomically installed to
repository-root `./noe` and `~/.local/bin/noe` after backing up both previous
executables. Both installations match the asset bytes and report v2.0.1.
Evidence, all downloaded assets, build information, smoke/overlay logs,
published-module consumers and backups: `/var/tmp/noe-v2.0.1-release-0lJV8Q`.
Native execution on macOS, Windows and arm64, actual systemd user-service
installation, and long-term continuous operation remain unverified. This
documentation-only follow-up does not move or replace the release tag.

## v2.1.0 preparation — 2026-10-22

The release adopts go-quickjs v0.28.0 from `fdfadb39dc0f0afa293701e97de6b44931b7ccc3`.
Normal and critical plan/code reviews, including re-review of the existing
Linux procfs test correction, have no unresolved P2-or-higher findings. The
[adoption record](../development/go-quickjs-v0.28.0-plan.md) preserves the first
race failure, its reproduction with the previous engine and the corrected
test's positive/negative controls.

The full profile checks completed for the adoption source are reused:

| Reference-host gate | Result |
| --- | --- |
| Full CGO-free unit/E2E suite | PASS, 46.437s |
| Full internal/stdlib/agent race | PASS, 82.874s |
| Sustained Go Client model/tool waits and cancellation | PASS, 30.766s; all four cases ran |
| Vet including E2E tags | PASS, 1.369s |
| All six distribution targets, CGO-free compilation | PASS, 26.985s; compile only |
| External stdlib/agent consumers, local and synthetic artifact | PASS; both select engine v0.28.0 |

Adoption evidence is retained at `/var/tmp/noe-q280-XrXP1S`. Release source
`c74d7e31d200176b6e3ad91c6add5fbd7ee89628` changes only the CLI version constant
and its two expected strings among runtime/test/dependency files. A byte-level
comparison confirms all other runtime code and dependencies match the adoption
source. Later tag-preparation changes are documentation only. The existing
stdlib source origin stays v0.27.0, JIT stays disabled, and other dependencies
and Go 1.27.2 are unchanged.

The release source was checked again in a clean detached worktree:

| Release-specific check | Result |
| --- | --- |
| CLI package unit tests | PASS, 6.615s |
| Real CLI version/control/managed run_js E2E cases | PASS, 2.427s |
| Vet including E2E tags | PASS, 1.423s |
| CGO-free release-flags native build | PASS, 0.770s; v2.1.0, engine v0.28.0, checked commit, clean build metadata |
| BigInt/object/Worker/primitive-delete CLI smoke | PASS, 0.065s |
| Local agent fixture, stable queue session, ranged results, command diagnostics and docs | PASS, 0.667s |

Commands, logs, source comparison, clean worktree and build information are in
`/var/tmp/noe-v2.1.0-release-WnXLpO`. The current embedding guides and example
instructions select the v2.1.0 published module; their local placeholder remains
unchanged. Publication and downloaded-asset checks are recorded after tagging.
Native execution is Linux amd64 only; other targets have compilation evidence.
No real provider calls or JIT execution/performance tests were performed.

## v2.1.0 Release validation — 2026-10-22

- Annotated tag: `v2.1.0`, pointing to `d5fc7ee54b06090b7803f1dbb504482b4365d0b6`. Its runtime/test/dependency source matches the checked release source; the additional preparation commit changes only documentation.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/29): succeeded (API run ID 210, job ID 231).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.1.0): published, neither draft nor prerelease (Release ID 143). Its body matches the tagged [English notes](v2.1.0.md).

The workflow passed the CGO-free unit-test and vet gates, linked all six
distribution binaries and uploaded them with SHA256SUMS. All seven assets were
downloaded, and all six binary hashes matched the published checksum file.

The downloaded Linux amd64 binary reports `noe v2.1.0`; build information
contains the tag commit, `vcs.modified=false`, `CGO_ENABLED=0` and go-quickjs
v0.28.0 with the expected checksum. It has no JIT build tag. The downloaded
binary passed the BigInt/object/Worker/primitive-delete smoke.

A temporary TestMain-only overlay selected the downloaded binary for the
tagged CLI E2E assertions instead of rebuilding the CLI. Version/CLI commands,
live human queue/steer observation and saved replay, low-level managed run_js,
and agent file-reading/tool-history cases all passed. Native local-fixture
smoke also passed stable queue sessions, separate run IDs, metadata-only waits,
retained/ranged results, synchronous command failure details, bundled docs and
the six run_js recipes. No paid model-provider requests were made.

Two clean external modules fetched the actual published stdlib and agent
packages at v2.1.0 without local replacement or a synthetic proxy. Both built,
ran and passed `go mod verify`; MVS selected go-quickjs v0.28.0. The deterministic
agent returned `The total is 31.`. These are publication checks, separate from
the adoption's local/synthetic-artifact consumer validation.

The verified downloaded Linux amd64 asset was atomically installed to
repository-root `./noe` and `~/.local/bin/noe`, after backing up both previous
executables. Both installed files match the asset bytes and report v2.1.0.
Linux asset/installation SHA256:
`f82f68c787da88e7a4689cf3cd075971a764d4be2f3f2c045a973a8187f72817`.

Evidence, all downloaded assets, workflow logs, module consumers, native and
artifact-E2E logs, build information and backups are retained at
`/var/tmp/noe-v2.1.0-release-WnXLpO`. Other five targets have build/hash
verification but no native execution on this host. JIT behavior and workload
performance were not tested. This documentation-only follow-up does not move
or replace the release tag; the unrelated active JSONL logs remain excluded.

## v2.1.1 preparation — 2026-10-23

Implementation commit: `aa108dd` (agent processing simplification and Worker
cleanup joining). Checked release source: `20273af`, including the v2.1.1 CLI
version and release notes. All checks below ran in its clean detached worktree.
The tag-preparation evidence commit changes documentation only.

| Reference-host gate | Result |
| --- | --- |
| Full CGO-free unit/E2E suite | PASS, 68.367s |
| Full internal/stdlib/agent race | PASS, 101.285s |
| Sustained Go Client model/tool waits and cancellation | PASS, 40.416s |
| Vet including E2E tags | PASS, 1.934s |
| Six distribution targets, CGO-free compilation | PASS; compile only |
| External stdlib consumer, local replace and module artifact | PASS, 21.234s |
| External agent consumer, local replace and module artifact | PASS, 29.618s; portable and gohost modes |
| Native release-flags build | PASS, 2.142s; v2.1.1, clean checked revision, CGO disabled |
| Engine/Worker CLI smoke | PASS, 0.064s |
| Local agent fixture, queue continuity, retained/ranged answers, command diagnostics and docs | PASS, 0.667s |
| Go module verification | PASS |

The processing and Worker changes passed independent code review. The Worker
regression tests failed with the previous Worker implementation restored by
overlay and passed after the fix. The formerly failing external stdlib artifact
also passed 100 runs with eight concurrent processes; see the
[implementation record](../development/processing-simplification.md).

Go 1.27.2 and go-quickjs v0.28.0 are unchanged. JIT remains disabled. The
maintained stdlib source origin is still v0.27.0. No paid provider calls were
made. Native execution is Linux amd64 only; the other targets have compilation
evidence before tagging and will be linked by the release workflow.

Reference logs, clean source, build information and consumer artifacts:
`/var/tmp/noe-v2.1.1-release-4Q1KN0`. The tag-triggered workflow remains the
distribution gate. Published binaries, checksums and the actual public Go
module are verified separately after publication.

## v2.1.1 Release validation — 2026-10-23

- Annotated tag: `v2.1.1`, pointing to `9349720947186865c7c77dd7d0ca4c1186b7e615`. The peeled remote tag matches the workflow revision; its only difference from the checked source is the preparation evidence document.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/30): succeeded (API run ID 211, job ID 232).
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.1.1): published, neither draft nor prerelease (Release ID 144). Its body matches the tagged [English release notes](v2.1.1.md).

The workflow passed the CGO-free unit-test and vet gates, built all six
distribution binaries and uploaded them with SHA256SUMS. All seven assets were
downloaded, and all six binary hashes matched the published checksum file.

The downloaded Linux amd64 binary reports `noe v2.1.1`, the tagged revision,
`vcs.modified=false`, `CGO_ENABLED=0` and go-quickjs v0.28.0 without JIT. Its
SHA256 is `80d3a80034696d4c8ae588b706232aaf6ebcbc5bb01b921e7b1e81407026adde`.
The engine/Worker smoke and native fixture passed against this downloaded
binary. A TestMain-only overlay also ran the checked CLI E2E assertions against
the downloaded binary: version/commands, live queue/steer and saved playback,
managed run_js, file reading and tool history all passed.

Clean modules outside the checkout fetched `stdlib@v2.1.1` and `agent@v2.1.1`
from the actual published module, with no local replacement or synthetic proxy.
Both examples built, ran and passed `go mod verify`; MVS selected go-quickjs
v0.28.0. The deterministic agent returned `The total is 31.`.

The full stdlib Worker consumer also built and ran against the actual published
module. Its initializer-cleanup, Worker and borrowed-I/O assertions passed in
all 100 repeated runs with eight concurrent processes. No assertion was relaxed
to accommodate the formerly failing case.

All assets, workflow log, build information, native/CLI logs, published-module
consumers and repeated Worker results are retained at
`/var/tmp/noe-v2.1.1-release-4Q1KN0`. No paid provider calls were made. Other five
targets have build/hash verification but no native execution on this host.
This documentation-only publication record does not move the release tag.

## Rollback to v2.1.1 — 2026-10-23

The user requested rollback to the last stable 2.1.x release and explicitly
approved deletion of the unauthorized v2.2.0 and managed-engine public tags.

- Application, dependency, test and example source is restored to v2.1.1.
  577 product files were compared byte-for-byte with the v2.1.1 tag; no
  mismatches remain. The source snapshot uses the post-publication v2.1.1
  documentation commit `1c78569`, whose application source matches the tag.
- go.mod again requires upstream `github.com/go-quickjs/go-quickjs v0.28.0`.
  The managed fork source, new execution contract and new module dependency
  are removed from the active main tree.
- Both repository-root noe and ~/.local/bin/noe already contain the published
  v2.1.1 binary. Each reports v2.1.1 and matches published SHA256
  `80d3a80034696d4c8ae588b706232aaf6ebcbc5bb01b921e7b1e81407026adde`.
- The v2.2.0 Release was changed to draft, withdrawing it from public Releases.
  The user approved deleting tags `v2.2.0` and
  `third_party/go-quickjs/v0.28.1-noe.1`; the rollback push removes those refs.
  Already downloaded Go proxy content cannot be recalled by deleting Git tags.
- AGENTS.md and the corrected light-CI policy are retained. User event logs
  were hashed before restoration and preserved unchanged. No heavy suite or
  CI test rerun is needed for restoration of the exact previously validated
  stable source and binaries. No new release version is published.

Rollback evidence: `/var/tmp/noe-rollback-v211-20261023-175657`.
The rollback is a new commit; prior Git history is preserved.

## v2.3.0 preparation — 2026-10-24

The user authorized v2.3.0 publication after agreeing to skip the withdrawn
v2.2.0 number. Reusing that number could confuse downloaded artifacts and
Go proxy caches. Implementation and integrated validation are complete at
`1d6ab38`; see the [implementation record](../development/ai-execution-contract-implementation.md).
The checked release source is `2834fba`, which adds the version, release notes
and current-version migration links. The tag-preparation commit changes this
evidence document only.

Existing S2/S3/S4/T results are reused for unchanged product logic and
dependencies: affected unit/race tests, remaining unit tests, ordinary CLI E2E,
declaration fixtures, external stdlib/agent consumers through local and module
artifact paths, and the deterministic docs/static-check/run_js/repair flow.
The agent-server explicit-import correction and its three cleanup tests are
included. Optional MCP SDK bundle, real-provider and long-wait suites were not
newly run; no paid provider requests were made.

| Release verification | Result |
| --- | --- |
| Updated CLI version subtest | PASS, `CGO_ENABLED=0 go test ./internal/cli -run '^TestCLI/version$' -count=1`, 2.292s |
| Clean native release-flags build | PASS, `2834fba`, `vcs.modified=false`, CGO disabled |
| Version, arithmetic, embedded result contract and agent declaration path | PASS against the native build |
| Go module verification | PASS; dependencies unchanged from v2.1.1 |
| Relative release/guide links | PASS, 120 links |
| Source whitespace/diff | PASS |

The first docs smoke assertion used lowercase `diagnostics` where the selected
member starts with `Diagnostics`. Its successful saved output was checked
against the actual text; no product fix or build repeat was needed.

Go 1.27.2 and official upstream go-quickjs v0.28.0 remain unchanged; no engine
fork, dependency update or JIT is introduced. No full unit/E2E/race/vet or
six-target local build is repeated for the version change. The unchanged light
CI builds all six distribution binaries, creates SHA256SUMS and uploads them.
Native build execution is Linux amd64 only. Actual public artifacts and module
retrieval are checked after publication.

Evidence and detached checked source:
`/var/tmp/noe-v2.3.0-release-u241ahed`. User event logs remain untouched.

## v2.3.0 Release validation — 2026-10-24

- Annotated tag `v2.3.0` points to `8e7c82ad980d2bf51a11b1615a28e01cc625ca4f`.
  The peeled remote tag matches the workflow revision. Its only difference
  from checked source `2834fba` is the preparation evidence above.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/34)
  succeeded (API run ID 215, job ID 236). It built the six binaries, generated
  checksums and uploaded them; the saved log contains no repeated source-test
  or vet command.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.3.0)
  is published, neither draft nor prerelease (Release ID 147). Its body matches
  the tagged [English release notes](v2.3.0.md). v2.2.0 is not reused.

All seven assets were downloaded and all six binary hashes matched SHA256SUMS.
The Linux amd64 binary reports `noe v2.3.0`, the tagged revision,
`vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs v0.28.0, without
JIT. Its SHA256 is
`50de71b27353db9b2d721c7a41a9d4eb558eb2c906d08d932ac185d0af502f00`.

Against the downloaded binary, a local fixture verified embedded docs,
explicit imports, an execution failure with diagnostics separated from empty
stderr, a corrected async default result, actual stdout, next-model-request
delivery and JSONL retention. Static-tool/declaration source tests were not
repeated for this artifact check.

Clean external modules fetched `stdlib@v2.3.0` and `agent@v2.3.0` through the
actual published module without local replacement or a synthetic proxy. Both
examples built and ran, and both passed `go mod verify`; the deterministic
agent returned `The total is 31.`. MVS selected official go-quickjs v0.28.0.
Both declaration files in the fetched module match the tagged source.
An external stdlib probe also confirmed absent/null/Promise data, detached
structured diagnostics, native Go causes and serialization failure without
replaying side effects.

Evidence is retained at `/var/tmp/noe-v2.3.0-release-u241ahed`, including
`published-verification.json`, `public-module-verification.json`, the workflow
log, downloaded assets, module consumers and result/diagnostic fixture output.
No paid provider calls were made. Other five platforms have CI build and hash
evidence, without native execution here.

This publication record does not move the release tag. Repository-root `noe`
and `/home/agent/.local/bin/noe` are not replaced; the installed version remains
v2.1.1. User event logs remain unchanged. Publication is complete; deployment
is a separate next action if requested.

## v2.3.0 local installation — 2026-10-24

After publication, the user explicitly requested installation. The verified
published Linux amd64 asset replaced repository-root `./noe` and
`/home/agent/.local/bin/noe` using temporary files and atomic renames. Both
report `noe v2.3.0`, match published SHA256
`50de71b27353db9b2d721c7a41a9d4eb558eb2c906d08d932ac185d0af502f00`, and the
PATH command resolves to the updated user binary. Previous binaries are saved
at `/var/tmp/noe-v2.3.0-release-u241ahed/installation-dip_3ak0`; the installation
record is `/var/tmp/noe-v2.3.0-release-u241ahed/installation.json`.
No source test suite was repeated for installing the verified artifact.

## v2.4.0 preparation — 2026-10-24

The user authorized committing and publishing the completed token-efficiency
changes. Implementation commit `0f0f519` contains the compact API member docs,
3 KiB model-facing text budget, per-call output pragma, and openai-chatgpt raw
JavaScript transport. The release also includes the previously committed
standalone observe cancellation fix and MCP/daemon examples since v2.3.0.
See the [implementation and review record](../development/token-efficiency-implementation.md)
and [English release notes](v2.4.0.md).

Checked release source: `f1b99211afa4071cde8655d94ace38c1fb5b55c6`.
The tag-preparation follow-up changes this evidence document only.
Implementation full unit, affected runtime/provider/E2E, vet and real
openai-chatgpt results are reused. Normal and critical plan/implementation
reviews have no unresolved Blocker/P1/P2. Dependencies, public Go execution
contracts, release profile and workflow are unchanged.

| Release verification | Result |
| --- | --- |
| CLI version subtest | PASS, `CGO_ENABLED=0 go test ./internal/cli -run '^TestCLI/version$' -count=1` |
| Clean native release-flags build | PASS, checked source above, `vcs.modified=false`, CGO disabled |
| Native version/arithmetic/embedded budget and pragma docs | PASS, `noe v2.4.0` |
| Native local diagnostic-to-repair fixture | PASS, original diagnostics, structured data and next-request delivery |
| Current release/guide relative links and source diff | PASS |
| Dependencies and existing event logs | Unchanged |

Evidence is retained at `/var/tmp/noe-v2.4.0-release-x4rfnar6`, including a
clean detached source checkout and `preparation-verification.json`.
No full unit/E2E/race/vet or six-target local distribution build is repeated
for the version update. The existing light CI builds six binaries, creates
SHA256SUMS and publishes the immutable tag. Native execution here is Linux
amd64; other platforms receive CI build and checksum verification.
Published artifacts and actual public-module retrieval are checked separately
after publication. Installation of the new binary is a separate action.

## v2.4.0 Release validation — 2026-10-24

- Annotated tag `v2.4.0` points to
  `a067a22164440d2e6f30cbc7c150bf042f0c21b3`. The peeled remote tag matches
  the workflow revision. Its difference from checked source `f1b9921` is the
  preparation evidence above only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/35)
  succeeded (API run ID 216, job ID 237). The saved log contains no repeated
  source-test or vet command.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.4.0)
  is published, neither draft nor prerelease (Release ID 148). Its description
  matches the tagged English release notes.

All seven assets were downloaded; all six binary hashes matched SHA256SUMS.
The downloaded Linux amd64 binary reports `noe v2.4.0`, the tagged revision,
`vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs v0.28.0 without
JIT. Its SHA256 is
`6515de3dd63334c908107a6b890c981676dd0df16a7aed405f04b949666c7997`.

Local fixtures against that binary verified embedded docs, separated failure
diagnostics, corrected structured results, next-request delivery and JSONL
retention. An oversized successful result reached the next model request as
an explicit 3 KiB preview, while a subsequent call with a 12 KiB pragma
returned its complete 9,000-character data. Original captured stdout/data
remained in `tool.finished.rawResult`.

The initial artifact-only assertion looked for stdout in `run_js.finished`,
which records completion/data/diagnostics rather than the stdout text. The
fixture was corrected to inspect `tool.finished.rawResult`; both artifact
cases then passed. No application change, tag movement or workflow rebuild
was required. Initial and corrected evidence are retained.

Clean external modules fetched `stdlib@v2.4.0` and `agent@v2.4.0` from the
actual published module, with no local replacement or synthetic proxy.
Both examples built, ran and passed `go mod verify`; the deterministic agent
returned `The total is 31.`. MVS selected go-quickjs v0.28.0, and both
declaration files match the tagged source.

Evidence is retained at `/var/tmp/noe-v2.4.0-release-x4rfnar6`, including
published assets, workflow log, artifact fixtures, module consumers,
`published-verification.json` and `public-module-verification.json`.
No external model calls were needed for release/artifact verification.
Other five platforms have CI build/hash evidence without native execution
here. Existing event logs are unchanged.

This documentation-only publication record does not move the release tag.
Repository-root `./noe` and `/home/agent/.local/bin/noe` remain the previously
installed v2.3.0 binaries; this request publishes v2.4.0 without installing it.

## v2.5.0 preparation — 2026-10-24

The user authorized committing and publishing the completed output-budget and
workspace file-helper changes. The latest remote release was v2.4.0; v2.5.0 is
the next feature release. Implementation commit `d451052` contains the unified
stream/final JSON budget (64 KiB default, 256 KiB maximum), full-envelope byte
accounting, and external `ls`, `read_file`, `write_file`, `edit_file` helpers.
It also includes the already committed search/map libraries, agent-server and
JSONL analysis examples since v2.4.0. See [release notes](v2.5.0.md).

Checked release source: `0d9c13576d333b3044c838a8dfb1af3741b24f9f`.
The tag-preparation follow-up changes this evidence document only. Dependencies,
release profile and workflow are unchanged.

Implementation evidence is reused for unchanged source: affected Go tests in
`internal/agent`, `internal/agentexec`, `internal/apidocs`, `internal/runtime`;
CLI output/hook/event and docs E2E; 34 file-helper filesystem checks; and Biome
lint of the changed JavaScript. These passed before release preparation.
The checks cover expanded console capture, encoded JSON including metadata and
escaping at the 1/64/128/256 KiB budgets, invalid-budget rejection before
execution, Unicode, exact replacements and failed edits leaving files unchanged.

| Release verification | Result |
| --- | --- |
| CLI version subtest | PASS, `go test ./internal/cli -run '^TestCLI/version$' -count=1` |
| Clean native release-flags build | PASS, checked source above, CGO disabled, `vcs.modified=false` |
| Native version/arithmetic/embedded budget docs | PASS, `noe v2.5.0`; `noe:run_js results` has the current contract |
| Current release/README/helper guide relative links | PASS |
| Dependencies and existing event logs | Unchanged |

Evidence is retained at `/var/tmp/noe-v2.5.0-release-j4edg63t`, including the
clean detached source, native build information and preparation verification.
The initial smoke assertion read the topic overview; it was corrected to read
the `results` detail, where the output contract is documented. No source change
was needed. No full source suite, race, six-target local distribution build or
paid model call was repeated for release preparation. The existing light CI
builds six binaries, creates SHA256SUMS and publishes the immutable tag.
Published artifacts and module availability are checked after publication.
Installation is separate from this publication request.

## v2.5.0 Release validation — 2026-10-24

- Annotated tag `v2.5.0` points to
  `1ba92915c21b9b5efc3d1804edd9b1fb617af83f`. The remote peeled tag matches
  the workflow revision; its difference from checked source `0d9c135` is
  preparation evidence only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/36)
  succeeded (API run ID 217, job ID 238). The saved native log has no repeated
  source test or vet command.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.5.0)
  is published, neither draft nor prerelease (Release ID 149). Its description
  matches the tagged English release notes.

All seven assets were downloaded, and all six binary hashes matched SHA256SUMS.
The Linux amd64 binary reports `noe v2.5.0`, the tagged source revision,
`vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs v0.28.0. Its SHA256
is `316b0ec2fb7195face6ee1d2b2b4bcb1816aafbedbe28d227564ca008b108979`.

Deterministic local-provider fixtures against the downloaded binary verified
failure diagnostics, repaired structured results, next-request delivery and
JSONL retention. Default-budget overflow reached the model within 65,536 bytes.
A 131,072-byte pragma captured and delivered 90,001 stdout bytes completely,
demonstrating that capture grows past the previous fixed 64 KiB ceiling.
Heavily escaped oversized data stayed within the maximum 262,144-byte result
budget. A 262,145-byte setting produced a setup failure without writing its
marker file. All 34 external file-helper checks also passed with that binary.

Clean external modules fetched `stdlib@v2.5.0` and `agent@v2.5.0` from the actual
published module without local replacement or a synthetic proxy. Both examples
built, ran and passed `go mod verify`. The agent returned `The total is 31.`;
MVS selected official go-quickjs v0.28.0, and both declaration files match the
tagged source. No paid provider calls were made.

Evidence is retained at `/var/tmp/noe-v2.5.0-release-j4edg63t`, including the
workflow log, published assets, contract-flow requests/events, helper output,
consumer builds, `published-verification.json` and
`public-module-verification.json`. Other five platforms have CI build/hash
evidence without native execution here.

This publication record does not move the release tag. Repository-root `./noe`,
the PATH binary and running NOE processes are unchanged; installation remains
a separate action. Existing event logs remain untouched.

## v2.5.1 preparation — 2026-10-25

The user authorized committing and releasing the completed responsibility-boundary
refactoring and release-independent version tests. The latest remote release was
v2.5.0; this is a maintenance patch with no public API or dependency change.
The pending upstream-issue reports and parent-wait proposal were committed as
documentation only in `519f1a7`; no proposed interruptible-wait behavior is included.
See the [release notes](v2.5.1.md).

Checked clean source: `e4b4c2332acc47e6e9322865e135aa72e600337d`.
Its only production-source difference from the tested implementation/test head
`66343d1` is the default CLI Version changing from v2.5.0 to v2.5.1.
The tag-preparation follow-up changes this evidence document only.

Implementation evidence is reused rather than repeating source suites:
the five slices passed related tests and independent reviews; normal and critical
plan reviews and every code review had no unresolved P2-or-higher finding.
Full local unit/E2E execution reported only the pre-existing fixed-version test
failure. Commit `66343d1` removes that release-number dependency, after which
the affected CLI package and entire E2E package passed. The production source
and dependencies did not change with the test correction. Full race, vet,
changed-JS lint, formatting and six-target compilation had already passed.
Evidence: [implementation record](../development/responsibility-boundaries-refactor-implementation.md),
`/var/tmp/noe-boundaries-KVDans/final/` and
`/var/tmp/noe-version-tests-uI2vzf/`.

| Release verification | Result |
| --- | --- |
| Clean native release-flags build | PASS, CGO disabled, checked source above, vcs.modified=false |
| Native version and arithmetic | PASS, noe v2.5.1 and 2, exact stdout and empty stderr |
| Repository Exa stub fixture against the candidate | PASS, 43 checks, no real API request |
| Updated release/README relative links | PASS, 11 references resolve |
| Production delta since implementation verification | Version string only; go.mod/go.sum and public facades unchanged |

Evidence is retained at `/var/tmp/noe-v2.5.1-release-8ZOiqB`, including the
clean detached worktree, native binary/build metadata and preparation verification.
No full source suite, race, long wait or local six-binary distribution build was
repeated for release preparation. Existing lightweight CI builds the six profile
targets, creates SHA256SUMS and publishes the immutable tag. Artifact download,
checksums, release body and actual published module retrieval are checked after
publication. No paid model call or installed-binary replacement is part of this
release request. Existing event logs and caches are excluded.

## v2.5.1 Release validation — 2026-10-25

- Annotated tag `v2.5.1` points to
  `8bf7ea4640993f49a9eacb151b4588bfc106fd4d`. The remote peeled tag matches
  the successful workflow revision. Its difference from checked clean source
  `e4b4c23` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/37)
  succeeded (API run ID 218, job ID 239), using the unchanged lightweight
  build/checksum/upload workflow.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.5.1)
  is published, neither draft nor prerelease (Release ID 150). Its description
  matches the tagged English release notes.

All seven assets were downloaded; all six binary hashes match SHA256SUMS.
The Linux amd64 binary reports `noe v2.5.1`, the tagged source revision,
`vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs v0.28.0.
Its SHA256 is `85389792da12c11678b1d834c8a5933a4e81553801b91cb3743c518d126a2fb6`.

The downloaded-binary local-provider contract fixture passed result/diagnostic
delivery, next-request history and JSONL retention, including the private task
and tool modules affected by the refactoring. Budget fixtures also passed.
These checks make no paid model-provider calls.

Clean modules outside the checkout fetched
`forge.harakara.site/littleisland/noe/v2/stdlib@v2.5.1` and
`forge.harakara.site/littleisland/noe/v2/agent@v2.5.1` from the actual public
module, without local replace or a synthetic proxy. Both examples built,
ran and passed `go mod verify`. The agent returned `The total is 31.`;
MVS selected official go-quickjs v0.28.0. Both public type-declaration files
match the tagged source.

Evidence is retained at `/var/tmp/noe-v2.5.1-release-8ZOiqB`, including the
workflow metadata, seven downloaded assets, contract-flow requests/events,
consumer builds, `published-verification.json` and
`public-module-verification.json`. Other five platforms have CI build/hash
evidence without native execution here.

This documentation-only follow-up does not move or replace the release tag.
Repository-root `./noe`, the PATH binary and running processes are unchanged;
installation remains separate. Existing event logs and caches are untouched.

## v2.6.0 preparation — 2026-10-25

The user authorized commit, push, release and replacement of the locally used
binaries after the steer-aware wait implementation was complete. The latest
remote tag was v2.5.1; this additive public API is a minor feature release.
Implementation commit `f01351ee544f9822ab5230f0b298f243fa463da0` contains
grouped waiting, its Go/JS/typed/hook connections, declarations, docs and tests.
See the [implementation record](../development/steer-aware-wait-implementation.md)
and [English release notes](v2.6.0.md).

Checked clean source: `c2d6121ecdec5e0a6f5dd1a9bd6c1289f958d017`.
Its only production-source difference from the verified implementation is the
default CLI Version changing from v2.5.1 to v2.6.0. The tag-preparation follow-up
changes this evidence document only.

Implementation evidence is reused: full unit/E2E, related-package race tests,
changed JavaScript lint, public declaration checking, formatting and diff checks
passed. Independent code review has no unresolved P2-or-higher finding.
A real executor with controlled model fixtures held two children unfinished and
verified trusted-host and script-origin steer, wait/tool completion, delivery to
the next parent model request and subsequent explicit child cancel/steer/result
retrieval. No child was cancelled merely to return from the wait.
Logs: `/var/tmp/noe-steer-aware-wait-Ekbh7s`.

| Release verification | Result |
| --- | --- |
| Clean native release-flags build | PASS, CGO disabled, checked source above, vcs.modified=false |
| Candidate version and arithmetic | PASS, noe v2.6.0 and 2, exact stdout and empty stderr |
| Bundled new/legacy wait exports and grouped-wait docs/model recipe | PASS, no model request |
| Current README/release relative links | PASS, 106 references resolve |
| Production delta since implementation validation | Version string only; dependencies and release workflow unchanged |

Evidence is retained at `/var/tmp/noe-v2.6.0-release-T7lygk`, including the
clean detached source, native build metadata and preparation-verification.json.
No full source suite, race, long wait or local six-binary distribution build is
repeated for release preparation. The unchanged lightweight CI builds six
binaries, creates SHA256SUMS and publishes the immutable tag. Published artifacts
and actual module retrieval will be checked before installing the verified Linux
amd64 asset with backups and atomic replacement. Other targets have CI build/hash
verification, not native execution on this host. No paid model-provider request
is required. Unrelated model-catalog edits, active events and caches are excluded.

## v2.6.0 Release validation and local installation — 2026-10-25

- Annotated tag `v2.6.0` points to
  `9ae801f145b232e718b1fff74e3bcff9bfb1dfd2`. Its peeled remote tag matches
  the successful workflow revision; its difference from checked source
  `c2d6121` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/38)
  succeeded (API run ID 219, job ID 240), using the unchanged lightweight
  build/checksum/upload workflow.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.6.0)
  is published, neither draft nor prerelease (Release ID 151). Its description
  matches the tagged [English release notes](v2.6.0.md).

All seven assets were downloaded; all six binary hashes match SHA256SUMS.
The Linux amd64 binary reports `noe v2.6.0`, the tagged source revision,
`vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs v0.28.0 without
JIT. Its SHA256 is
`c6f171ca9d7c4476f3699d58c5a4aafa9735ea9f790db93895727c0cfb193c85`.

Against the downloaded binary, arithmetic and bundled new/legacy wait exports,
grouped-wait member docs and the parent-wait model recipe passed. A deterministic
local-provider fixture also passed failure diagnostics, repaired structured
results, next-request delivery and JSONL retention. The unrelated budget fixture
was not repeated. No paid model-provider request was made.

Clean external modules fetched `stdlib@v2.6.0` and `agent@v2.6.0` from the
actual published module, without local replacement or a synthetic proxy.
Both built, ran and passed `go mod verify`; MVS selected official go-quickjs
v0.28.0. Both public declaration files match the tagged source. The agent
consumer additionally exercised the new public `Client.WaitTasks` on a completed
task with includeAnswer=false, checked the ordered metadata-only result, and
confirmed the legacy WaitTask could still retrieve its retained answer.

The user explicitly authorized local installation in the same request.
The verified published Linux asset atomically replaced both repository-root
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both match the published SHA256 and report `noe v2.6.0`; PATH resolves to the
updated user binary. The previous v2.5.1 executables are backed up at
`/var/tmp/noe-v2.6.0-release-T7lygk/installation-tvx98f1a`.
Existing running processes are not restarted or interrupted.

Evidence is retained at `/var/tmp/noe-v2.6.0-release-T7lygk`, including workflow
metadata, seven published assets, native build metadata, artifact fixture logs,
module consumers, published-verification.json, public-module-verification.json
and installation.json. Other five platforms have CI build/hash verification
without native execution here. Successful implementation source tests were not
repeated for publication or installation.

This documentation-only follow-up does not move or replace the release tag.
The unrelated existing model-catalog edit, events and caches remain excluded
from these commits and preserved in the working tree.

## v2.7.0 preparation — 2026-10-26

The user authorized release of the completed hook-failure isolation changes.
The latest remote release and tag were v2.6.0. Implementation commit
`ab5c0a1dbcf8c3dddc9087d67304155fa87b371e` contains the complete feature,
public Go/JS contracts, docs and tests. See the
[implementation record](../development/hook-failure-isolation-implementation-20261025.md)
and [English release notes](v2.7.0.md). Both READMEs and the release notes
explicitly warn that handler throw no longer stops a task and beforeTool
failure does not skip the tool.

Checked clean release source: `5fac70acbf4303e3514589363880f0a71ab3daca`.
Its only production-source difference from the validated implementation is the
default CLI Version changing from v2.6.0 to v2.7.0; the remaining changes are
release notes and links. This preparation follow-up changes this evidence
document only. Dependencies, feature source/tests, release profile and workflow
are unchanged.

Existing implementation results are reused: full unit and local E2E suites,
race checks for internal/agent, internal/agentbridge, internal/runtime and agent,
vet, changed-JavaScript lint, declaration/fixture types, Go formatting and diff
checks all passed. Normal and critical reviews have no unresolved P2-or-higher
finding. The original machine-readable report remains at
`/var/tmp/noe-hook-isolation-final-1792941850015/report.json`.

| Release verification | Result |
| --- | --- |
| Clean native release-flags build | PASS, CGO disabled, checked source above, vcs.modified=false |
| Candidate version and arithmetic | PASS, noe v2.7.0 and 2, exact stdout and empty stderr |
| Candidate hook recovery through actual CLI | PASS, one local provider request, completed outcome, one delivered before-model failure and one retained final-response failure |
| Metadata-only and original-answer retrieval without event file | PASS, both hook records preserved, answer unchanged, no additional model request |
| Current README/release relative links | PASS, 115 references resolve |
| Production delta and whitespace | Version string only; unchanged dependencies/feature/workflow; diff check passed |

Evidence is retained at `/var/tmp/noe-v2.7.0-release-eXLsEk`, including clean
detached source, native build metadata, candidate-hook requests/results and
preparation-verification.json. No paid model call, full source-suite rerun,
race rerun, long wait or local six-binary distribution build was needed.
The unchanged lightweight CI builds all six profile targets, creates
SHA256SUMS and publishes the immutable tag. Actual artifacts and published Go
module retrieval are checked after publication. Native execution here is
Linux amd64 only.

This request is publication, not local installation. Repository-root noe,
the PATH binary, running processes, user event logs and caches remain
unchanged and excluded from release commits.

## v2.7.0 Release validation — 2026-10-26

- Annotated tag `v2.7.0` points to
  `c9d70b1753235960d4ae8e2dbee12d2dd409fa21`. The peeled remote tag matches
  the successful workflow revision; its difference from checked source
  `5fac70a` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/39)
  succeeded (API run ID 220), using the unchanged lightweight
  build/checksum/upload workflow.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.7.0)
  is published, neither draft nor prerelease (Release ID 152).
  Its description matches the tagged [English release notes](v2.7.0.md).

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
The downloaded Linux amd64 binary reports `noe v2.7.0`, the tagged source
revision, `vcs.modified=false`, `CGO_ENABLED=0` and official go-quickjs
v0.28.0. Its SHA256 is
`8c3762993afc7c7858a0d98f3a7e41a434568d09275351b4336a780b2ce25858`.

Against that actual distributed binary, arithmetic and the deterministic
hook CLI fixture passed. One ordinary model request carried the before-model
hook failure, the task completed, and the final-response hook failure remained
in the retained outcome without an extra request. Metadata-only retrieval
preserved both failures, original-answer retrieval was unchanged and no event
file was created. No paid model-provider call was made.

Clean external modules fetched `stdlib@v2.7.0` and `agent@v2.7.0` from the
actual published module, without a local replacement or synthetic proxy.
Both examples built, ran and passed `go mod verify`; MVS selected official
go-quickjs v0.28.0. Both public declaration files match the tagged source.
The agent consumer additionally compiled and round-tripped the new public
`HookFailure`/`TaskOutcome.HookFailures` wire fields and retrieved a normal
retained result without its answer. It returned `The total is 31.` and
`PUBLISHED_HOOK_API_PASS`.

Evidence is retained at `/var/tmp/noe-v2.7.0-release-eXLsEk`, including workflow
metadata/log archive, seven downloaded assets, build information, published
hook requests/results, public-module consumers, published-verification.json and
public-module-verification.json. Other five targets have CI build/hash
verification without native execution on this host. Successful source test
suites were not repeated for publication.

This documentation-only follow-up does not move or replace the release tag.
Repository-root noe, the PATH binary and running processes are unchanged;
installation remains separate. Existing event logs and caches are preserved
and excluded from these commits.

## v2.7.1 preparation — 2026-10-26

The user authorized commit and release of the completed go-quickjs v0.29.0
upgrade and direct named re-export restoration. Latest remote release: v2.7.0.
Implementation commit `591b7621c6e6495be6286a2148b58bc3a575ed08` contains
the dependency update, regression test, direct re-export and current docs.
See the [impact and implementation record](../development/go-quickjs-v0.29.0-impact.md)
and [English release notes](v2.7.1.md).

Checked clean release source: `a7b3dfddfba157374b21ad4523f24e4e839ac720`.
Its only production-source difference from the verified implementation is
the CLI Version changing from v2.7.0 to v2.7.1. Other changes are release
notes/current-version links and the follow-up record. This preparation
commit changes this evidence document only.

Successful implementation results are reused: dependency-candidate full unit
and local E2E, public Go consumer fixtures and six-target compilation; after
the direct re-export change, affected executor/runtime unit tests, actual CLI
hook run/eval routes, four-package runtime/Worker race checks, related vet,
lint, formatting and diff checks. The applied module graph exactly matches
the dependency candidate. Independent review accepted implementation and test
changes; its documentation finding was corrected. Evidence:
`/var/tmp/noe-q290-impact-PqTX81`.

| Release verification | Result |
| --- | --- |
| Clean native release-flags build | PASS, CGO disabled, checked revision above, vcs.modified=false |
| Native version/arithmetic | PASS, noe v2.7.1 and 2 |
| NOE module regressions | PASS, block declarations/shadowing yield 7/7; node:path named re-export resolves |
| Intl/date changes | PASS, corrected Telugu year, historical Abidjan seconds and Korean locale fallback |
| Normal task/direct re-export path | PASS, real local-provider CLI completes; hook notification/retention and original answer remain valid |
| Embedded dependencies | go-quickjs v0.29.0 and go-intl v0.8.0 confirmed; go mod verify passes |
| Current release/README/Go-guide links | PASS, 125 relative references resolve |

Release evidence and clean detached source:
`/var/tmp/noe-v2.7.1-release-EI1leu`. All other selected dependencies, Go 1.27.2,
NOE-managed stdlib origin v0.27.0, no-JIT configuration and lightweight release
workflow are unchanged. The latter builds six binaries, creates SHA256SUMS
and uploads the immutable tag; no local full-suite/race/long-wait rerun or
six-binary distribution build is repeated for release preparation.

Published assets, checksums and actual public-module retrieval are verified
after publication. Native execution here is Linux amd64 only; no paid model
call is made. Local installation and process restarts are not authorized by
this release request. Repository-root/PATH binaries, user event logs and
caches remain untouched and excluded from commits.

## v2.7.1 Release validation — 2026-10-26

- Annotated tag `v2.7.1` points to
  `e4e297a32faac7f19bb8094fa436760072163352`. Its peeled remote tag matches
  the successful workflow revision. Its difference from checked source
  `a7b3dfd` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/40)
  succeeded (API run ID 221) with the unchanged lightweight workflow.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.7.1)
  is published, neither draft nor prerelease (Release ID 153).
  Its body matches the tagged [English release notes](v2.7.1.md).

All seven assets were downloaded; all six binary hashes match SHA256SUMS.
The Linux amd64 asset reports `noe v2.7.1`, the tagged source revision,
`vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0 and go-intl v0.8.0.
Its SHA256 is
`5f60d2eb4f040383d14e4ec0c08c558a97f49ab169ce36f61fa739b8a255b4cf`.

Against the actual downloaded binary, arithmetic, module block declarations
and shadowing, node:path direct named re-export, corrected Intl year/locale
fallback and historical timezone seconds all passed. A deterministic
local-provider task also completed normally through the restored task
re-export, retained the before/final hook failures and returned the unchanged
original answer without an event file or extra model request.

Clean external modules fetched `stdlib@v2.7.1` and `agent@v2.7.1` from the
actual published module without a local replacement or synthetic proxy.
Both built, ran and passed `go mod verify`. MVS selected go-quickjs v0.29.0
and go-intl v0.8.0 in both consumers, and both public declaration files match
the tagged source. The agent returned `The total is 31.` and passed public
HookFailure wire/retained-result checks.

Evidence is retained at `/var/tmp/noe-v2.7.1-release-EI1leu`: workflow
metadata/log archive, published assets, build metadata, engine/hook probe
outputs, module consumers, published-verification.json and
public-module-verification.json. No paid model calls were made. Other five
targets have build/hash verification without native execution on this host.
Valid implementation source-test results were reused, not repeated for tagging.

This documentation-only follow-up does not move or replace the release tag.
Repository-root noe, the PATH binary and running processes are unchanged;
installation remains separate. User event logs and caches are preserved and
excluded from these commits.

## v2.8.0 preparation — 2026-10-26

The user authorized release of the completed HTTP/HTTPS ESM URL import feature.
Latest remote release is v2.7.1. Feature commit
`c1f4690ae864063b44c210db49eb8cc92378622c` contains the four implementation
slices, tests, independent code reviews and usage documentation.
See the [implementation evidence](../development/url-import-implementation.md)
and [English release notes](v2.8.0.md).

Checked clean release source:
`4260b6a9bd0f513bc1f3f32fcc76a326a35c997e`.
Its only production-source change from the verified feature is the CLI
Version string changing from v2.7.1 to v2.8.0. Other changes are current-version
links, release notes and source-only wording. This preparation follow-up
changes this evidence document only.

Implementation results are reused: four slice-specific test/review passes,
the full unit/local-E2E execution with one obsolete docs phrase assertion
corrected and its affected package rechecked, whole-tree vet, five affected
package race passes, external Go consumers, saved-JS lint and live public
lodash-es export use through direct and alias/dynamic imports. There is no
remaining implementation finding. Source suites, race, long-client waits and
six distribution artifact builds are not repeated for publication.

| Release verification | Result |
| --- | --- |
| CLI configured-version test | PASS |
| Clean native release-flags build | PASS, CGO disabled, checked revision above, vcs.modified=false |
| Native version/arithmetic | PASS, noe v2.8.0 and 2 |
| URL artifact fixture | PASS, extensionless redirect to .data module, relative .txt dependency, text/plain/JS MIME, static/re-export/dynamic aliases and canonical namespace |
| Independent runtime source | PASS, fixture changes 42 to 43 and new run/eval sees new source while each namespace evaluates once |
| Embedded dependencies / go mod verify | go-quickjs v0.29.0, go-intl v0.8.0, all modules verified |
| Current README/release/Go-guide links and diff checks | PASS, 278 relative references resolve |

Evidence and clean detached source:
`/var/tmp/noe-v2.8.0-release-cXWw0u`.
Go 1.27.2, all selected dependencies, NOE-managed stdlib origin v0.27.0,
the no-JIT configuration and lightweight workflow are unchanged.
CI builds the six distribution targets, creates SHA256SUMS and uploads the
immutable tag, without repeating local source tests. Published assets and
actual public-module retrieval are checked after publication.

Native execution here is Linux amd64; other five targets receive CI
build/checksum verification, not native execution. No paid model-provider
call is made. This request authorizes publication, not installation:
repository-root/PATH binaries and running processes remain unchanged.
Existing user event logs and caches are preserved and excluded from commits.

## v2.8.0 Release validation — 2026-10-26

- Annotated tag `v2.8.0` points to
  `9aa185018773c30ee0e10082f7e12b8759299a9e`. The peeled remote tag matches the successful
  workflow revision. Its difference from checked source `4260b6a` is the
  preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/41) succeeded (API run ID
  222) with the unchanged lightweight build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.8.0) is published, neither draft nor prerelease
  (Release ID 154). Its body matches the tagged English
  [release notes](v2.8.0.md).

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
The downloaded Linux amd64 asset reports `noe v2.8.0`, the tagged source
revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0 and
go-intl v0.8.0. Its SHA256 is
`a1ef5c013aacb812779425aef2ef6ae5b200f03c62e5acd0b85effe2a9f5e600`.

Against the actual distributed binary, version/arithmetic and the focused
URL fixture passed: extensionless URL redirects to a .data module, relative
.txt dependencies, text/plain and JavaScript MIME, static/re-export/dynamic
imports, alias/final-URL namespace identity, and fresh source in separate
run/eval runtimes. The downloaded binary also fetched public
lodash-es@4.17.21 from esm.sh and chunk returned `[[1,2],[3,4],[5]]`
with exit 0 and empty stderr.

Clean external Go modules fetched stdlib@v2.8.0 and agent@v2.8.0 from the
actual published module, without local replacements or synthetic proxies.
Both consumer fixtures built, ran and passed go mod verify. The stdlib
consumer exercises the new explicit URL provider, public capability helper,
independent-runtime source and fetch/FS separation. MVS selected go-quickjs
v0.29.0 and go-intl v0.8.0. The downloaded loader/HTTP/Host source files and both
public declaration files match the tagged source. No paid model-provider
request was made.

Evidence is retained at `/var/tmp/noe-v2.8.0-release-cXWw0u`: workflow metadata/log archive,
seven downloaded assets, build metadata, URL fixture results, live public-ESM
output, public-module consumers, published-verification.json and
public-module-verification.json. Native execution is Linux amd64; other five
targets have CI build/hash verification without native execution on this host.
Successful implementation suites were reused rather than rerun for tagging.

This documentation-only follow-up does not move or replace the release tag.
Repository-root and PATH binary hashes match their pre-release baseline;
running processes are unchanged and installation remains separate. Existing
event logs and caches are preserved and excluded from these commits.

## v2.8.1 preparation — 2026-10-26

The user authorized release and local installation of the completed
import.meta.url compatibility correction. Latest remote release: v2.8.0.
Implementation commit `b8dad18e9500db6cb201c6dcd120cd3da1a75883` contains
the runtime metadata hook, public/CLI/agent/Worker tests and documentation,
plus the external find helper, ls default-page update, URL-import example
and esbuild investigation requested in the same work. esbuild is not added
as a dependency and TypeScript is not implemented.

Checked clean release source:
`4ba2e8ec9c6dc07845828ab43e2346338d8b7df4`.
Its only production-Go-source difference from the verified implementation
is the CLI Version changing from v2.8.0 to v2.8.1. Other changes are release
notes and current-version links. This preparation follow-up changes only
this evidence document. Go dependencies and release workflow are unchanged.

Implementation evidence is reused: the full local unit suite, focused
CLI/agent URL-import E2E, public local/HTTP/HTTPS/Worker/embedding metadata
paths, encoding unit tests and independent review passed. The external
find helper passed 46 fd/find/fallback/error/limit checks, the file helper
passed 37 checks, and the small external-library example ran with lint
success. See the [metadata record](../development/import-meta-url-implementation.md)
and [release notes](v2.8.1.md). No full suite, race, long wait or six-binary
local distribution build is repeated for release preparation.

| Release verification | Result |
| --- | --- |
| Configured CLI version test | PASS |
| Clean native release-flags build | PASS, CGO disabled, checked source above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.8.1 and 2 |
| Candidate metadata fixture | PASS, encoded local module path, module-relative asset read, redirected remote URL/query/fragment and asset fetch, file/eval Worker, CLI virtual entry |
| Current release/README/guide links | PASS, 138 relative references resolve |
| Source/formatting/dependency delta | Version only in production Go; unchanged dependencies and workflow |

Evidence and detached source:
`/var/tmp/noe-v2.8.1-release-161635626`.
This includes native build information, candidate fixture output, reused
implementation-validation.json and implementation-review.md, and
preparation-verification.json.

The unchanged lightweight CI builds six distribution targets, creates
SHA256SUMS and publishes the immutable tag. Published checksums, native
metadata behavior and actual module retrieval will be checked before
installing the verified Linux amd64 asset with backups and atomic
replacement. Native runtime verification here is Linux amd64; the other
targets have build/hash verification, not native execution. Existing
running processes will not be restarted. User logs, caches and the
Git-excluded reference checkouts are preserved and excluded from commits.

## v2.8.1 Release validation and local installation — 2026-10-26

- Annotated tag `v2.8.1` points to
  `416a9c8d12faad061069f4021a3fb593f00cf8e5`. The remote peeled tag
  matches the successful workflow revision. Its difference from checked
  source `4ba2e8e` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/42)
  succeeded (API run ID 223) using the unchanged lightweight job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.8.1)
  is published, neither draft nor prerelease (Release ID 155).
  Its body matches the tagged [English release notes](v2.8.1.md).

All seven assets were downloaded; all six binary hashes match SHA256SUMS.
The downloaded Linux amd64 asset reports `noe v2.8.1`, the tagged source
revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0 and
go-intl v0.8.0. Its SHA256 is
`4d7a3fdab0a5e17273ab2800cfde5f39f9b1940bab9db70ffd90b060e2219bf6`.

The actual distributed binary passed version/arithmetic and the metadata
fixture: encoded local module paths, module-relative asset read, remote
redirect/query/fragment identity, remote asset fetch, file/eval Workers
and the synthetic CLI eval URL. No paid model-provider request was made.

Clean external modules fetched `stdlib@v2.8.1` and `agent@v2.8.1` from
the actual public module, without local replacements or a synthetic proxy.
Both consumer examples built, ran and passed `go mod verify`. The stdlib
consumer additionally checked the new virtual-entry import.meta.url and
relative asset URL, printing `PUBLISHED_IMPORT_META_PASS`.
MVS selected official go-quickjs v0.29.0 and go-intl v0.8.0. Metadata/loader/
Host source files and both public declaration files match the tagged source.

The user's request also authorized local installation. The verified
published Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both hashes match the published checksum and both report `noe v2.8.1`.
PATH resolves to the updated user binary. Previous executables are backed
up at `/var/tmp/noe-v2.8.1-release-161635626/installation-ly5qadev`.
Existing running processes are not restarted or interrupted; they pick up
the new implementation after restart.

Evidence is retained at `/var/tmp/noe-v2.8.1-release-161635626`, including workflow metadata/logs,
seven downloaded assets, native build information, metadata fixture results,
public-module consumers, published-verification.json,
public-module-verification.json and installation.json.
Other five targets have CI build/hash evidence without native execution here.
Previously successful source tests were reused rather than rerun for release.

This documentation-only follow-up does not move or replace the release tag.
User event logs, caches and Git-excluded reference checkouts remain preserved.

## v2.8.2 preparation — 2026-10-26

The user authorized committing and releasing the completed maintenance work.
Latest published release is v2.8.1. Implementation commit
`2cbb7beed0af523e3f364f27db00eb61aa2f6c20` removes obsolete image I/O and
unused internal wrappers, preserves live image-output safety tests, avoids
duplicate context normalization, and adds image-only rejection of
non-regular files. The release also includes the earlier Staticcheck
cleanup commit `f2a49db`.

Checked clean release source:
`9cff990b5bdd3087e6080e10c796fd910faa849a`.
Its only production-source difference from the verified implementation is
the CLI Version changing from v2.8.1 to v2.8.2. Dependencies and release
workflow are unchanged. This preparation follow-up changes only this
evidence document.

Implementation evidence is reused:

- The cleanup passed `go test ./... -count=1` and independent review.
- The subsequent FIFO fix passed `go test ./internal/modelbinding ./internal/agent ./agent/model ./internal/filesystem -count=1`
  and managed runtime `TestImage*` tests.
- The image-binding tests cover selected read-only/rooted filesystems,
  regular images, symlinks, non-regular inputs and cancellation.
- The FIFO test rejects without a writer. A temporary Go overlay restoring
  the previous reader fails that same test by blocking in open/read.
- Development Staticcheck (8371db75e9da), changed-JavaScript Biome lint,
  gofmt and diff checks passed. No unreviewed broad commonization was added.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test | PASS |
| Current README/release relative links | PASS, 120 references resolve |
| Clean native release-flags build | PASS, CGO disabled, checked source above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.8.2 and 2 |
| Engine dependencies | Unchanged: go-quickjs v0.29.0, go-intl v0.8.0 |
| Source delta after implementation | CLI version and release documentation only |

No full suite, race, long-duration check or six-binary local distribution
build was repeated for release preparation. The unchanged lightweight CI
will build six distribution targets, create SHA256SUMS and publish the
immutable tag. Published assets, native smoke behavior and actual Go-module
retrieval are verified after publication. Native execution is Linux amd64;
other targets receive build/hash verification, not native execution here.

The image guard is a pre-read type check, not atomic protection against
concurrent path replacement. Generic filesystem APIs remain unchanged.
See the [release notes](v2.8.2.md).

Evidence and detached source:
`/tmp/noe-v2.8.2-release-3336898421`.
This request authorizes publication, not local installation; repository-root
and PATH executables and existing processes remain unchanged. Existing user
logs/caches and the separately modified development instruction file are
preserved and excluded from release commits.

## v2.8.2 Release validation — 2026-10-26

- Annotated tag `v2.8.2` points to
  `3cd4d996e31df553206839924005bf001e92a61f`. The remote peeled tag and
  successful workflow revision agree. Its difference from checked source
  `9cff990b` is the preparation evidence document only.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/43)
  succeeded (API run ID 224) using the unchanged lightweight
  build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.8.2)
  is published, neither draft nor prerelease (Release ID 156).
  Its body matches the tagged [English release notes](v2.8.2.md).

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
The actual distributed Linux amd64 binary passed version/arithmetic smoke
checks, reporting `noe v2.8.2` and `2`, the tagged source revision,
`vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0 and go-intl
v0.8.0. Its SHA256 is
`4fc82d25a5794304b0c7b5e5037c4e24b17fce229dbdd84d3666cd543133f160`.

Clean external modules fetched `stdlib@v2.8.2` and `agent@v2.8.2`
from the actual published Go module, without local replacements or a
synthetic proxy. Both consumers built and passed `go mod verify`;
the stdlib consumer and the agent portable/gohost modes ran successfully.
MVS selected official go-quickjs v0.29.0 and go-intl v0.8.0.

The downloaded module's image binding/codec and agent API/task module
sources match the checked source, including the image-only regular-file
guard and single normalization. Both public declaration files also match.
The implementation's FIFO regression and managed image behavior evidence
are reused; source suites were not repeated merely for publication.
No paid model-provider request was made.

Evidence is retained at `/tmp/noe-v2.8.2-release-3336898421`, including the
clean native candidate, seven published assets, build metadata,
published-verification.json, public-module-verification.json and both
external consumers. Native runtime verification is Linux amd64; other five
targets have CI build/hash verification without native execution here.

This documentation-only follow-up does not move or replace the release tag.
Local installation was not requested: repository-root/PATH executables and
running processes remain unchanged. Existing user logs, caches and the
separately edited development instruction file remain preserved and
excluded from these commits.

## v2.8.3 preparation — 2026-10-26

The user authorized release of the instruction changes made in another session.
Implementation commit `1b84390db3414bd4b7e9805fd4a53f25e262bc1d` separates
runtime/API facts from editable behavioral guidance, removes the CLI's embedded
policy injection, and updates external guidance, notices and related tests.

Checked clean release source:
`122272c32983419445c1e8c903cc592a06d16044`.
Only CLI version/release documentation changed after the checked implementation.
Dependencies and the six-target lightweight release workflow are unchanged.
This preparation follow-up changes only this evidence document.

Implementation verification passed:
- `go test ./internal/agent ./internal/noeprofile ./internal/runtime ./internal/apidocs ./internal/agentexec -count=1`.
- CLI instruction-file run/eval E2E:
  `go test -tags=e2e ./tests -run '^TestAgentInstructionFilesRunAndEval$' -count=1`.
- Instruction absence, replacement/removal, instance snapshots, child loading,
  no-comment run_js data, and retained context-history behavior are covered.
- Development Staticcheck, changed-JavaScript Biome lint, gofmt and diff checks.
- No remaining live references to the removed internal Policy function/file.

Light release verification passed the configured version test, 302 current
documentation links, and a clean CGO-free native release-flags build.
The candidate reports `noe v2.8.3`, evaluates arithmetic to `2`, and its
`noe docs noe:run_js run_js` detail contains the updated optional-comment
contract. Provenance is the checked source with `vcs.modified=false`,
go-quickjs v0.29.0 and go-intl v0.8.0.

No unrelated full suite, race, long-duration check, or six-binary local
distribution build was repeated. CI builds/checksums/uploads the immutable
tag without duplicating local source tests. Published assets and public-module
availability are checked afterward. Native execution is Linux amd64; other
targets receive build/hash verification.

Evidence and clean source: `/tmp/noe-v2.8.3-release-23267156`.
[Release notes](v2.8.3.md) explain the intended CLI guidance change and the
unchanged public Go host policy option. External files are not installed or
recreated by the binary. Local installation and process restarts are not
part of this request. User event logs and caches are preserved/excluded.

## v2.8.3 Release validation — 2026-10-26

- Annotated tag `v2.8.3` points to
  `4e527ffe7dc489bf53cd3359e2408a4cf8e5e89a`, matching the successful
  workflow revision. Only preparation evidence differs from checked source
  `122272c3`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/44)
  succeeded (API run ID 225) using the unchanged lightweight job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.8.3)
  is published, neither draft nor prerelease (Release ID 157), with a body
  matching the tagged [English release notes](v2.8.3.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
The actual distributed Linux amd64 binary reports `noe v2.8.3`, evaluates
arithmetic to `2`, and its detailed run_js documentation contains the updated
optional-comment contract, not the former default-policy wording.
Provenance is the tagged source with `vcs.modified=false`,
`CGO_ENABLED=0`, go-quickjs v0.29.0 and go-intl v0.8.0.
Its SHA256 is
`07099800b5f94d0cc3357dccaf0f43efa7a5177e379bde96c9546194816b4886`.

Clean external modules fetched `stdlib@v2.8.3` and `agent@v2.8.3`
without local replacements or a synthetic proxy. The stdlib consumer and
agent portable/gohost modes built and ran; both modules passed
`go mod verify`. Selected engine/intl versions match those above.
Published runtime facts, run_js description, instruction-reader/CLI
composition and embedded reference sources match the checked source.
The removed internal policy.md is absent from the published module.

Implementation instruction-composition and CLI run/eval evidence is reused;
source suites were not repeated for publication. No paid model-provider
request was made. Evidence is retained at
`/tmp/noe-v2.8.3-release-23267156`, including seven published assets,
workflow/release metadata, candidate and published verification records,
embedded contract output and public-module consumers.

Native runtime verification is Linux amd64; other targets have CI build/hash
verification, not native execution here. This documentation-only follow-up
does not move the release tag. Local executable installation/process restarts
were not requested and were not performed. External instruction files remain
user-controlled; the binary does not install or restore them. Existing user
logs and caches are preserved and excluded from commits.

## v2.9.0 preparation — 2026-10-27

The user authorized release after committing the streamlined development
workflow and completing an isolated smoke task. Latest published release:
v2.8.3. The new minor version includes the portable agent-led workflow and
the five core cleanup/efficiency slices. See [release notes](v2.9.0.md).

Checked clean candidate source:
`bcdb28699040db64e1cab3d8bf70b34707a9a8d5`.
Its only production-Go difference from implementation `b362011` is the
CLI version string. Dependencies, Go 1.27.2, go-quickjs v0.29.0, go-intl
v0.8.0, no-JIT configuration and lightweight release workflow are unchanged.
This preparation follow-up changes only this evidence document.

Implementation evidence is reused:
- Five ordered core slice commits `038bfcc`, `54f904b`, `fcdbd4e`,
  `6e0d6fe` and `3050fdc` passed focused checks and independent reviews.
  Coordinated whole-tree unit tests and vet passed, as did targeted
  cancellation race checks. Windows command-environment checks were
  cross-compiled and reviewed, not executed natively.
- Workflow simplification `b362011` passed offline configuration/termination,
  copied-package/no-config and help checks, JavaScript lint/type checks and
  source/diff checks. Decision configuration/defaults were removed; only
  role settings remain.
- A real one-slice isolated display-label task completed independent
  normal/critical plan reviews, Terra implementation with focused tests,
  independent code review, a local commit and a verified push to a local
  bare remote. Wall time was 408,330 ms; 2,141 recorded events contain zero
  decision events. This is not a controlled speed comparison.
- The bounded thinking-fragment benchmark in the release notes is reused;
  it demonstrates local prefix-copy reduction, not end-to-end speedup.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test | PASS |
| Clean CGO-free native release-flags build | PASS, checked revision above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.9.0 and 2 |
| Candidate workflow offline contract/configuration/termination checks | PASS, no provider calls |
| Current README/release relative links | PASS, 127 references resolve |
| Formatting/diff and production/dependency delta checks | PASS |
| Unrelated tracked edits and local executable hashes | Unchanged and excluded |

Evidence and clean detached source:
`/tmp/noe-v2.9.0-release-2166384416`.
Core command evidence and the real workflow smoke result are copied into
its reused-evidence directory. No full suite, E2E, race, long wait, repeated
paid task or six-binary local distribution build was rerun for release.
CI builds the six profile targets, generates SHA256SUMS and uploads the
immutable tag without duplicating local source tests. Published assets
and actual Go-module retrieval are checked after publication.

Native execution here is Linux amd64; the other five targets receive
build/hash verification. This request authorizes publication, not local
installation or process restarts. Repository-root/PATH binaries, user
logs/caches and unrelated worktree changes are preserved.

## v2.9.0 Release validation — 2026-10-27

- Annotated tag `v2.9.0` points to
  `9aee19f73819ed9a46020dafefbc20f3be6e836c`. The peeled remote tag and
  successful workflow revision agree. Only this preparation evidence
  document differs from checked source `bcdb286`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/45)
  succeeded (API run ID 226) using the unchanged lightweight
  six-build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.9.0)
  is published, neither draft nor prerelease (Release ID 158). Its body
  matches the tagged [English release notes](v2.9.0.md).

All seven assets were downloaded; all six binary hashes match SHA256SUMS.
The actual distributed Linux amd64 binary reports `noe v2.9.0`, the tagged
source revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0
and go-intl v0.8.0. Its SHA256 is
`25991ff74bbf24966c99499ee21cdeb812ab19ecfb23f24d2a6ae8e8787312d0`.
Version/arithmetic and the copied workflow's offline configuration,
instruction and native-termination contract checks pass under this asset.

Clean external modules fetched `stdlib@v2.9.0` and `agent@v2.9.0` from the
actual published module with GOPROXY=direct, without local replacements or
a synthetic proxy. Both built and passed `go mod verify`; the stdlib
consumer and the agent portable/gohost modes ran successfully.
MVS selected official go-quickjs v0.29.0 and go-intl v0.8.0.
The downloaded core source files for all five cleanup areas and both
public declaration files match the checked source.

The first consumer-verification helper used an incorrect Intl module path
and failed its metadata query after a successful module fetch. The helper
was corrected to github.com/go-quickjs/go-intl, completed steps were reused,
and all final consumer checks passed. This was a verification-script typo,
not a product failure; its initial result is retained with the final evidence.

Evidence is retained at `/tmp/noe-v2.9.0-release-2166384416`, including
clean source/candidate, reused implementation and real-workflow smoke
evidence, native Actions metadata, published release metadata, all seven
assets, checksums/build information and public-module consumer logs/results.
No paid model-provider calls or full source-suite reruns were made during
release preparation/publication. Native execution here is Linux amd64;
the other five targets have CI build/hash evidence, not native execution.

This documentation-only follow-up does not move or replace the release tag.
Local installation/process restarts were not requested and were not
performed. Repository-root and PATH executable hashes and the original
unrelated worktree status remain unchanged; user files/logs/caches are
preserved and excluded.

## v2.10.0 preparation — 2026-10-28

The user authorized committing the short instruction-option names, release,
and local package placement. Latest published release: v2.9.0.
Implementation `c4fa378` makes `--inst DIR` / `--inst=DIR` and
`--no-inst` canonical, retaining the original long compatibility aliases.
This release also contains directory-selection `d20d883`, its help-test
correction `63aa502`, and the previously committed Terra catalog metadata.
See [release notes](v2.10.0.md).

Checked clean release source:
`d9602b39077ff0a47c3f4e059e1cfb1661ce7f8d`.
Its only production-source difference from verified implementation
`c4fa378` is the CLI Version string. Go dependencies and the unchanged
six-target lightweight release workflow are unchanged. This preparation
follow-up adds only this evidence section.

Valid implementation evidence is reused:
- The original directory-selection feature passed independent plan/code
  reviews and deterministic CLI/runtime/source-reader checks. Its single
  overall unit run passed all packages except a stale help-test assertion;
  after the test-only correction, the complete CLI package passed.
  Affected CLI/runtime/profile vet passed.
- Short names, old aliases, mixed ordering/conflicts, empty selection,
  actual run/eval composition, lazy behavior and script boundaries passed
  the complete CLI package (`go test ./internal/cli -count=1`, 3.972s).
  CLI vet, gofmt and diff checks passed.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test | PASS |
| Current README/release/instruction relative links | PASS, 138 references |
| Clean CGO-free native release-flags build | PASS, checked revision above, vcs.modified=false |
| Candidate version/help/arithmetic | PASS, noe v2.10.0 and 2 |
| Native run/eval local-provider fixture | PASS, default/ordered replacement/explicit empty/old aliases and cwd |
| Native usage and script boundaries | PASS, missing value/conflict errors and unchanged arguments |
| Dependencies and release workflow | Unchanged |

The candidate fixture makes only deterministic loopback provider requests;
it makes no paid or external model-provider request. No full suite, race,
long wait or six-binary local distribution build is repeated for release.
CI builds six targets, creates SHA256SUMS and uploads the immutable tag.
Published checksums, native instruction-option behavior and actual public
Go-module retrieval will be verified after publication.

Evidence and clean detached source: `/tmp/noe-v2.10.0-release-ymFznQ`.
The user also authorized local package placement: install only the verified
published Linux amd64 asset into repository-root `./noe` and
`/home/agent/.local/bin/noe`, with backups and atomic replacement.
Both currently report v2.8.1. Existing running processes will not be restarted.
Native runtime verification is Linux amd64; other five targets have
CI build/hash verification, not native execution here.
The three pre-existing local discussion/run memos, user logs and caches
are preserved and excluded from commits.

## v2.10.0 Release validation and package placement — 2026-10-28

- Annotated tag `v2.10.0` points to
  `8637edcd17d91e7737777fd8a5c6ee490aaf9809`, matching the peeled remote tag and
  successful native workflow revision. Only preparation evidence differs
  from checked clean source `d9602b39077ff0a47c3f4e059e1cfb1661ce7f8d`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/46)
  succeeded (API run ID 227) using the unchanged lightweight
  six-target build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.10.0)
  is published, neither draft nor prerelease (Release ID 159).
  Its body matches the committed English [release notes](v2.10.0.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
The actual distributed Linux amd64 asset reports `noe v2.10.0`, the tagged
source revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0
and go-intl v0.8.0. Its SHA256 is
`4659e68efce9a33a82979f88d76d03a5ae4bfe28c279fd8c1c0d423912c86aaa`.

The published binary passed version/help/arithmetic and the deterministic
local-provider fixture: both run/eval, default sources, ordered explicit
replacement and cwd, explicit-empty selection, old aliases, usage errors,
and unchanged script arguments. Built-in facts and explicit system text
remain. These fixture requests are loopback-only; no paid model-provider
request was made.

Clean external modules fetched stdlib@v2.10.0 and agent@v2.10.0 from the
actual published module with GOPROXY=direct, no local replacements or
synthetic proxy. Both built and passed `go mod verify`; the stdlib consumer
and agent portable/gohost modes ran. MVS selected official go-quickjs
v0.29.0 and go-intl v0.8.0. Published instruction-reader, managed-host,
CLI-option, catalog and both public declaration files match the checked source.

The verified published asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both hashes match the published checksum and both report `noe v2.10.0`.
PATH resolves to the updated user binary. Installed invocation checks for
`--inst` and `--no-inst` passed. Previous v2.8.1 executables are backed up at
`/tmp/noe-v2.10.0-release-ymFznQ/installation`.
Existing running processes were not restarted or interrupted.

Evidence is retained at `/tmp/noe-v2.10.0-release-ymFznQ`, including
candidate/source evidence, native Actions and Release metadata, all seven
assets, published checksums/build info, CLI fixture results, actual
external module consumers and installation.json. Other five targets have
CI build/hash verification, not native execution here. Previously valid
source suites were reused rather than repeated for publication.

This documentation-only follow-up does not move or replace the release tag.
The three pre-existing local memos remain unchanged and untracked;
user instruction files, logs and caches are preserved.

## v2.10.1 preparation — 2026-10-30

The user authorized release and local executable placement after the NOE-local
mkdtemp correction. Latest published release: v2.10.0. Implementation
`6120981` preserves the prefix parent in both synchronous and Promise APIs;
upstream issue filing is deferred. See [release notes](v2.10.1.md).
The already committed thin noebot example is also included; unrelated
uncommitted instruction/workflow edits and local memos are excluded.

Checked clean candidate source:
`cb8c4cead6231e06165f65fc31104a4bf93ce997`.
The only production-Go changes from v2.10.0 are fsHost.mkdtemp and the CLI
Version string. Dependencies and the six-target release workflow are unchanged.
This preparation follow-up changes only this evidence document.

Implementation evidence is reused: the new regression tests failed against
the old implementation, then `go test ./internal/stdlib -run '^TestFiles'
-count=1` passed after correction (2.687s). This includes both APIs, rooted
and unrooted prefixes, configured cwd, trailing separators, missing and
non-directory parents, parent symlinks, root confinement and ReadOnly.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean native release-flags build, CGO disabled | PASS, checked revision above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.10.1 and 2 |
| Candidate actual run/eval mkdtemp smoke | PASS, both APIs, absolute/relative/bare/trailing-separator prefixes and missing parent |
| Current README/release/provenance relative links | PASS, 125 references |
| Formatting/diff and production/dependency scope | PASS |

Evidence and detached clean source:
`/tmp/noe-v2.10.1-release-rn782yfe`.
No full suite, unrelated E2E, race, long wait, paid provider calls or six-binary
local distribution build is repeated for this patch. CI builds the six profile
targets, generates SHA256SUMS and publishes the immutable tag. Published assets,
native mkdtemp behavior and actual public Go-module retrieval are checked next.

Only the verified published Linux amd64 asset will replace repository-root
`./noe` and `/home/agent/.local/bin/noe`, with backups and atomic replacement.
Running processes are not restarted. Native execution here is Linux amd64;
other targets receive CI build/hash verification. User instruction files,
logs, caches and pre-existing worktree changes remain untouched.

## v2.10.1 Release validation and package placement — 2026-10-30

- Annotated tag `v2.10.1` points to
  `a30179295fb14106d92014e0e4496ed41839df4b`, matching the peeled remote tag
  and successful workflow revision. Only preparation evidence differs from
  the checked clean candidate source above.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/47)
  succeeded (API run ID 228) using the unchanged lightweight six-target
  build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.10.1)
  is published, neither draft nor prerelease (Release ID 160). Its body
  matches the committed English [release notes](v2.10.1.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
The distributed Linux amd64 asset reports `noe v2.10.1`, the tagged source
revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0 and go-intl
v0.8.0. Its SHA256 is
`2671e61f4ad410c82a2fd34eeb3937b360f47dadeb1eb35867285252edd0cd49`.

The published binary passed version/arithmetic and actual CLI run/eval checks
for both mkdtemp APIs, absolute/relative/bare/trailing-separator prefixes and
missing-parent rejection. A clean external module fetched
`stdlib@v2.10.1` with GOPROXY=direct, without a local replacement or synthetic
proxy. It built and ran a focused public embedding consumer that created six
directories under a configured root/cwd through both APIs. `go mod verify`
passed; MVS selected go-quickjs v0.29.0 and go-intl v0.8.0. The published
filesystem implementation, regression tests and snapshot provenance match
the checked candidate source.

The verified published asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both hashes match the published checksum and both report `noe v2.10.1`.
PATH resolves to the updated user binary, whose installed run/eval mkdtemp
smoke checks also pass. Previous v2.10.0 executables are backed up at
`/tmp/noe-v2.10.1-release-rn782yfe/installation`.
Existing running processes were not restarted or interrupted.

Evidence is retained at `/tmp/noe-v2.10.1-release-rn782yfe`, including the
clean candidate source, smoke scripts/results, workflow/release metadata,
all published assets and checksums, build provenance, actual external module
consumer and installation records. Native execution here is Linux amd64;
the other five targets have CI build/hash verification. Existing implementation
evidence was reused; no full source-suite rerun or paid provider call was made.

All 13 pre-existing uncommitted instruction/workflow files and local memos
retain their original hashes and remain excluded from release commits.
This documentation-only follow-up does not move or replace the release tag.

## v2.11.0 preparation — 2026-11-01

The user authorized committing all remaining local changes, push and release.
Latest published release: v2.10.1. Image implementation `6a1cd31` adds
`edit_image`, the separate `openai-codex-images` generation/editing provider,
NOE-owned native OAuth/refresh and explicit external-readonly credentials.
Guidance and the three existing discussion/run records are included in
`c7356d6`, as explicitly requested. See the [release notes](v2.11.0.md).

Checked clean native candidate source:
`1d3e9f0b4df1cc473a09f732fbe46b0c8db2c0fd`.
Its only production-source change from the reviewed image implementation is
the CLI Version string. The 38 implementation source/declaration/example
hashes match the [implementation results](../development/image-api-extension-results.json).
Go dependencies and the six-target release workflow are unchanged. This
preparation follow-up changes only documentation.

Implementation evidence is reused: whole-tree unit tests and vet passed;
auth and image lifecycle race checks, TypeScript positive/negative checks,
local/artifact Go consumers and optional-editor compatibility passed.
Independent review's login completion/cancellation finding was fixed, verified
with focused package/race checks, and independently re-reviewed as resolved.
An authorized actual subscription workflow completed one generation and one
edit, each followed by explicit image reading on later actual model requests;
known usage was checked against distinct provider events. Both output PNGs
were visually inspected. See the
[implementation record](../development/image-api-extension-implementation.md).

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Six-target `go list -export ./...`, CGO disabled | PASS, compilation only |
| Clean native release-flags build | PASS, checked source above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.11.0 and 2 |
| Candidate image/model/auth exports and image catalog | PASS, six exports and generation/edit capabilities |
| Native login helper offline help | PASS, no login/provider request |
| Selected README/release/implementation/discussion links | PASS, 166 references |
| Source hashes, dependencies/workflow and diff checks | PASS |

Evidence is retained at `/tmp/noe-v2.11.0-release-47n8dcz6`; implementation
logs and live images remain at `/tmp/noe-image-implementation-evidence`.
No whole-tree suite, race suite, E2E, long wait, paid provider requests or
six-binary local distribution build was repeated for release. CI builds six
targets, creates SHA256SUMS and publishes the immutable tag. Published
checksums, native image/auth bindings and actual Go-module consumers are
verified after publication.

The user explicitly skipped native NOE fresh-login confirmation. Native login
and managed refresh have deterministic fixture/race evidence, without real
account confirmation; the successful actual image workflow used the external
read-only path. This accepted live-authentication gap remains recorded.
Native execution here is Linux amd64; other targets receive compile/build/hash
evidence. No local installation or process restart is part of this release.

## v2.11.0 Release validation — 2026-11-01

- Annotated tag `v2.11.0` points to
  `1fcd84d1fef06640a02137ff8ee4bd7b505c4c4d`, matching the peeled remote tag
  and successful workflow revision. Only implementation/publication evidence
  documentation differs from the clean native candidate source above.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/48)
  succeeded (API run ID 229) using the unchanged lightweight six-target
  build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.11.0)
  is published, neither draft nor prerelease (Release ID 161). Its body
  matches the tagged English [release notes](v2.11.0.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
The actual distributed Linux amd64 asset reports `noe v2.11.0`, the tagged
source revision, `vcs.modified=false`, `CGO_ENABLED=0`, go-quickjs v0.29.0
and go-intl v0.8.0. Its SHA256 is
`aa7d4370a7ee5ec7a5dcbbea282836a4ecb7bf7955f4f000b1b2a77db3daf18d`.

The published Linux asset passed version/arithmetic, actual image/model/auth
export checks, the new image-provider catalog/capabilities and the native
login helper's offline help. These checks made no provider or login request.

Three clean external modules fetched stdlib@v2.11.0, agent@v2.11.0 and
agent/model@v2.11.0 with GOPROXY=direct, without local replacements or a
synthetic proxy. All built, ran and passed `go mod verify`. The agent consumer
ran in portable and gohost modes; the optional-editor consumer proved legacy
required Service compatibility and explicit editor dispatch with actual PNG
bytes. MVS selected official go-quickjs v0.29.0 and go-intl v0.8.0. All 38
recorded implementation source/declaration/example hashes match the downloaded
published module in each consumer.

A nonessential full dependency-metadata query stalled after the successful
agent checks. That query was cancelled; completed checks were reused, and
metadata collection was narrowed to the three already fetched public/engine
modules with network retrieval disabled. Final consumer verification passed;
both the initial helper log and the completed evidence are retained.

Evidence is retained at `/tmp/noe-v2.11.0-release-47n8dcz6`, including native
Actions/Release metadata, all seven assets, checksums/build provenance,
public-binary smoke results and actual public-module consumer logs/results.
Native execution here is Linux amd64; other five targets have CI build/hash
evidence. Implementation suites were reused rather than repeated. The
user-accepted native-login/managed-refresh live gap remains unchanged.

All previously uncommitted guidance files and discussion/run memos were
included as requested. No local executable placement or process restart was
performed. This documentation-only follow-up does not move or replace the
release tag.

## v2.11.0 local package placement — 2026-11-01

After publication verification, the user explicitly requested local placement.
The verified published Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both installed SHA256 hashes match the published checksum
`aa7d4370a7ee5ec7a5dcbbea282836a4ecb7bf7955f4f000b1b2a77db3daf18d`
and both report `noe v2.11.0`. PATH resolves to the updated user binary.
Installed arithmetic and image/model/auth export/catalog smoke checks passed
without a provider or login request.

Previous v2.10.1 executables are backed up at
`/tmp/noe-v2.11.0-release-47n8dcz6/installation`, with per-path hashes,
versions and installed smoke results. Existing running processes were not
restarted or interrupted. This documentation-only follow-up preserves the
published release tag.


## v2.11.1 preparation — 2026-11-01

The user authorized committing the engine integration, release and local
placement, with JIT explicitly disabled. Latest published release: v2.11.0.
Engine integration `20c80f3` updates go-quickjs v0.29.0 to v0.31.1. This
release also includes previously committed image-helper fixes `2ffebde`:
callback-URL paste relay, private per-attempt pending records, short messages,
and automatic use of registered alternate port 1457 when 1455 is unavailable.
See the [release notes](v2.11.1.md).

Checked clean native candidate source:
`c7cd49d41144e3c132776feb74128d203c318a7e`.
Its production-source difference from verified engine integration `20c80f3`
is only the CLI Version string. go-intl remains v0.8.0, Go remains 1.27.2,
and the maintained stdlib snapshot and distribution workflow are unchanged.
This preparation follow-up adds only this evidence section.

Implementation evidence is reused from the
[engine record](../development/go-quickjs-v0.31.1-upgrade.md) and
`/tmp/noe-quickjs-v0311-zgxw87c3/results.json`: full unit, vet, four affected
lifecycle race packages, external local/artifact agent consumers in both
modes, all six target compilations, and module verification passed. The
initial E2E run passed all except one instruction-sensitive fixture; the
same failure reproduced under v0.29.0. Its CLI invocation now uses --no-inst,
and its unchanged assertions pass on both engines; other successful E2E
results are reused. Ordinary non-race long-turn deadline, Worker termination
and node:vm timeout/reuse probes passed. Independent integration review found
no actionable defect. The build graph selects disabled JIT code on all six
targets and no JIT packages in the native CLI.

The image-helper implementation has separate process/native OAuth fixture
save evidence, URL/state/failure/redaction/cleanup checks, auth race and
independent review evidence. The pending cleanup finding was fixed and
re-reviewed; alternate-port selection review found no actionable defect.
Those sources still match `/tmp/noe-image-login-align-ov4pfacb/results.json`.
Real browser login acceptance on port 1457 remains unverified.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean native release-flags build | PASS, checked revision above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.11.1 and 2 |
| Candidate image/model/auth exports and image catalog | PASS |
| Image helper offline login/complete help | PASS |
| Build provenance | go-quickjs v0.31.1, go-intl v0.8.0, CGO_ENABLED=0, no JIT tag |
| Selected README/release/upgrade relative links | PASS, 131 references |
| Verified implementation hashes/workflow/diff | PASS |

Release evidence is retained at `/tmp/noe-v2.11.1-release-r2wh403h`.
Source suites, six-target compile checks, race and prior cancellation/provider
experiments are not repeated for release. CI builds six targets, generates
SHA256SUMS and uploads the immutable tag. Published hashes/build metadata,
native smoke and actual public-module stdlib/agent consumers are verified
after publication. The published source manifest covers 11 changed Go/JS
source and module files.

The verified published Linux amd64 asset will atomically replace
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`, with backups.
Current executables are v2.11.0+local; running noebot and other processes are
not restarted. Native execution here is Linux amd64; other five targets
receive compile/build/hash evidence.


## v2.11.1 Release validation and local placement — 2026-11-01

- Annotated tag `v2.11.1` points to
  `74bb0f22209ba283efc3754ea2bc488913f8b9ed`, matching the peeled remote tag
  and successful native workflow revision. Only preparation evidence differs
  from checked clean candidate `c7cd49d41144e3c132776feb74128d203c318a7e`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/49)
  succeeded (API run ID 230) using the unchanged lightweight six-target
  build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.11.1)
  is published, neither draft nor prerelease (Release ID 162). Its body
  matches the tagged English [release notes](v2.11.1.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
All six embedded build records name the tagged source revision, go-quickjs
v0.31.1, go-intl v0.8.0 and CGO_ENABLED=0, without the quickjs_jit tag.
The Linux amd64 asset reports `noe v2.11.1` and `vcs.modified=false`.
Its SHA256 is
`df08292ccc51bc3b03973cd7c9a2cbfa3ece38e85afdf0dfce317cc9c5024905`.
Published native version/arithmetic, image/model/auth exports/catalog and
image-helper offline login/complete help passed, without provider or login
requests.

### Build metadata observation

The five assets built after Linux amd64 stamp `vcs.modified=true`. The existing
workflow writes binaries sequentially into dist/, which is not ignored by the
existing .gitignore. A clean local clone of the same immutable tag was used to
reproduce the metadata: adding only an untracked dist/noe-linux-amd64 output,
without any tracked-source difference, makes a new native build stamp true.
The build revision, dependencies and checksum verification of every published
asset still agree. This is recorded as a build-output provenance limitation;
the installed native asset is the first build and stamps false. The initial
verification helper's assumption that all six stamp false failed, then the
verified cause and per-asset states were recorded explicitly. All completed
downloads and checksums were reused; release assets/tag were not replaced.

### Public modules and installation

Clean external modules fetched stdlib@v2.11.1 and agent@v2.11.1 with
GOPROXY=direct, without replacements or a synthetic proxy. Both built, ran
and passed go mod verify; the agent ran in portable and gohost modes.
MVS selected official go-quickjs v0.31.1 and go-intl v0.8.0. Each consumer
selects disabled JIT VM code. All 11 recorded changed Go/JS/module file hashes
match the downloaded published module.

The verified published Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`.
Both installed hashes match the published checksum and both report
`noe v2.11.1`. PATH resolves to the updated user binary. Installed
version/arithmetic, image/model/auth exports/catalog and helper help passed.
Previous v2.11.0+local executables are backed up at
`/tmp/noe-v2.11.1-release-r2wh403h/installation` with per-path hashes and
versions. Running noebot and other processes were not restarted or interrupted;
they adopt the new executable when restarted normally.

Evidence is retained at `/tmp/noe-v2.11.1-release-r2wh403h`, including
Actions/Release metadata, all assets, checksums/build information, provenance
reproduction, native smoke, public consumers and installation records.
Implementation unit/E2E/race/compilation evidence was reused; no paid provider
request or full source-suite rerun was made for release. Native runtime
verification is Linux amd64; other five targets have compile/build/hash
verification. Real-account browser login on alternate port 1457 remains
unverified. This documentation-only follow-up preserves the release tag.

## v2.11.2 preparation — 2026-11-05

The user authorized committing the go-quickjs update, release, and local
placement. Latest published release: v2.11.1. Engine integration `db1bdb8`
updates go-quickjs v0.31.1 to v0.32.0 and ports upstream's two lifecycle-test
fixes. The release also includes previously committed remote authentication
callback-paste guidance `6b89d1a`. See the [release notes](v2.11.2.md).

Checked clean native candidate source:
`3c21505a7a3565da049648547ee99c7ed0a79905`.
Its production-Go and module difference from the verified integration is
only the CLI Version string. go-intl remains v0.8.0 and Go remains 1.27.2.
The maintained stdlib implementation and distribution workflow are unchanged.

Implementation evidence is retained at
`/tmp/noe-quickjs-v0320-xfR0og/results.json`, including hashes of the three
integration files. Those hashes still match. The combined unit/local CLI E2E
suite passed, including public stdlib/agent external consumers and both agent
modes; full vet, module verification, and repeated lifecycle tests passed.
Each changed lifecycle test passed 15 times normally across CPU counts 1, 2,
and 4, then six times under the race detector across CPU counts 1 and 4.
The test bodies and helpers match upstream v0.32.0 with NOE's imports retained.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean native release-flags build | PASS, candidate revision above, vcs.modified=false |
| Candidate version/arithmetic | PASS, noe v2.11.2 and 2 |
| Candidate regular expressions, JSON output, and switch dispatch | PASS |
| Candidate image/model/auth, Worker, and node:vm module exports | PASS |
| Conversation/image helper offline help | PASS |
| Build provenance | go-quickjs v0.32.0, go-intl v0.8.0, CGO_ENABLED=0, no JIT tag |
| Native dependency graph | Disabled JIT VM code; no JIT packages |
| Selected README/release relative links | PASS, 127 references |
| Implementation hashes, source scope, and diff formatting | PASS |

Release evidence and detached candidate source are retained at
`/tmp/noe-v2.11.2-release-lNyMxL`. Existing source suites are reused rather
than repeated for release. The unchanged CI builds six distribution targets,
generates SHA256SUMS, and publishes the immutable tag. Published assets,
source/dependency metadata, native smoke behavior, and actual public-module
consumers are checked after publication. The previously documented dist/
build-output provenance limitation remains applicable to later CI builds.

The verified published Linux amd64 asset will atomically replace
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`, with backups
of the current v2.11.1 executables. Running processes adopt it on their next
normal restart. Native execution here is Linux amd64; the other five targets
receive build and checksum verification.

## v2.11.2 Release validation and local placement — 2026-11-05

- Annotated tag `v2.11.2` points to
  `21e17fc9f1062c844db0e43829b397d4ce4ad649`, matching the peeled remote tag
  and the successful release workflow revision. Only preparation evidence
  differs from checked candidate `3c21505a7a3565da049648547ee99c7ed0a79905`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/50)
  succeeded (API run ID 231) using the unchanged six-target build/checksum/
  upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.11.2)
  is published, neither draft nor prerelease (Release ID 163). Its body
  matches the tagged English [release notes](v2.11.2.md).

All seven published assets were downloaded, and the six binary hashes match
SHA256SUMS. All six embedded build records name the tagged source revision,
go-quickjs v0.32.0, go-intl v0.8.0, the expected OS/architecture, and
CGO_ENABLED=0, without the quickjs_jit tag. The Linux amd64 asset reports
`noe v2.11.2` and `vcs.modified=false`. Its SHA256 is
`18668203fb84b68f4b2db3fff310d7b59b65ab790e752a2d34b90d8208ab7bd3`.
The five later assets stamp `vcs.modified=true` under the existing dist/
build-output provenance limitation documented for v2.11.1; their recorded
revision, dependency versions, target settings, and published hashes match.

The actual Linux amd64 asset passed version, arithmetic, regular-expression/
JSON/switch, main/Worker/node:vm module export, and both authentication-helper
offline help checks, all with exit 0 and empty stderr. No provider or login
requests were made.

Clean external modules fetched stdlib@v2.11.2 and agent@v2.11.2 with
GOPROXY=direct, without replacements or a synthetic proxy. Both built, ran,
and passed go mod verify; the agent ran in portable and gohost modes. MVS
selected official go-quickjs v0.32.0 and go-intl v0.8.0, and both consumers
select disabled JIT VM code. All six changed Go/JS/module file hashes match
the downloaded published module. A verification helper's Go-template quoting
error was corrected; completed consumer executions and checks were reused.

The verified Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`. Both installed
hashes match the published checksum, both report `noe v2.11.2`, and installed
version/arithmetic checks passed. PATH resolves to the updated user binary.
Previous v2.11.1 executables are backed up under
`/tmp/noe-v2.11.2-release-lNyMxL/installation`, with per-path hashes and
versions. Existing processes were not restarted or interrupted and adopt the
new executable on their next normal restart.

Evidence is retained at `/tmp/noe-v2.11.2-release-lNyMxL`, including Actions/
Release metadata, all assets, per-target build information, checksums, native
smoke, public consumers, and installation records. Implementation evidence
was reused; full source suites were not rerun for release. Native runtime
verification is Linux amd64. This documentation-only follow-up preserves the
immutable release tag.

## v2.12.0 preparation — 2026-11-05

The user authorized release after the JSON migration and live-provider
verification. This release includes timer/queue improvements `41c5a9b`,
stream/decompression/cancellation improvements `21f57b1`, and native JSON v2
migration `430c983`. See the [release notes](v2.12.0.md) and
[JSON migration note](../development/json-v2-migration.md).

Checked clean native candidate source: `358156da51726c722dc50f6e6930304c520d3d5e`.
The only production-Go/module change after the validated migration is the
CLI Version string. Go remains 1.27.2, go-quickjs v0.32.0, and go-intl v0.8.0.
The distribution workflow is unchanged; JIT remains disabled.

### Reused implementation evidence

- Stdlib timer/queue and Streams work passed whole-tree unit/local CLI E2E,
  focused race checks, public Go consumers, TypeScript declarations, and
  embedded-JavaScript lint. Evidence:
  `/tmp/noe-transform-backpressure-jmxi3c1i/results.json` and
  `/tmp/noe-stdlib-next-il7YTI/results.json`.
- JSON migration evidence and source hashes:
  `/tmp/noe-json-v2-migration-0rw5q7sj/results.json`. Whole-tree unit/local
  CLI E2E and broad race runs covered unchanged production sources. Initial
  failures were confined to three tests: v1-based context byte estimates,
  an object-member ordering assertion, and a socket shutdown assertion
  before its native-operation join. All affected normal/race cases passed
  after correcting those tests, including ten repeated socket race checks.
  Full vet, adjusted-package vet, JSON API audit, and formatting passed.
  Independent review found and verified the fix for supervisor nil versus
  explicitly empty process environments; no actionable findings remain.
- Live-provider evidence: `/tmp/noe-json-v2-live-sam0z9ch/results.json`.
  Six cases passed: OpenCodeGo Chat/Responses, OpenRouter Chat, OpenAI API
  Responses, ChatGPT OAuth Responses, and the public Go agent client through
  OpenRouter. Fourteen model calls and twelve tool executions checked JSON
  value/presence, hooks, context/usage/events, and typed Go result retrieval.
  Models returned unknown proof values inserted by afterTool, confirming
  the effective tool JSON reached provider continuation requests. All paths
  use agentlib. This covers successful dummy exchanges, not every response
  or long-running workload; large integers beyond JS's safe range were text.

All 96 migration file hashes matched before the migration commit; its
subsequent edits are documentation only. All 95 migration code/test/example
hashes still match the implementation evidence at release preparation.
The source checks, candidate, and release helpers are retained at
`/tmp/noe-v2.12.0-release-osvi0xaf`.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean native release-flags build | PASS; candidate revision above, vcs.modified=false |
| Candidate version/arithmetic, regular expressions, JSON and switch | PASS |
| Candidate image/model/auth, Worker and node:vm module exports | PASS |
| Authentication helpers' offline help | PASS |
| Engine/dependency metadata and disabled JIT VM selection | PASS |
| Selected relative documentation links | PASS, 130 references |
| Source scope, implementation hashes and diff formatting | PASS |

Existing passing implementation checks are reused. CI builds six CGO-free
binaries, checksums, and the immutable tag release without repeating source
tests. Published assets/build records, native smoke, and clean external Go
consumers are checked before local placement. The previously documented
dist/ build-output provenance limitation still applies to later CI targets.
The verified published Linux amd64 executable will replace repository-root
`./noe` and `/home/agent/.local/bin/noe` atomically with v2.11.2 backups.
Existing processes adopt it at their next normal restart. Native execution
here is Linux amd64; other targets receive build/checksum verification.

## v2.12.0 Release validation and local placement — 2026-11-05

- Annotated tag `v2.12.0` points to `a0cd77ae573fa325afa60f05a70e38247294ecbc`, matching the peeled
  remote tag and release workflow revision. Only preparation documentation
  differs from checked candidate `358156d`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/51) succeeded
  (API run ID 232) using the unchanged six-target build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.12.0) is published,
  neither draft nor prerelease (Release ID 165). Its body matches
  the tagged English [release notes](v2.12.0.md).

All seven assets were downloaded, and all six binary hashes match SHA256SUMS.
Each build record names the tagged revision, go-quickjs v0.32.0, go-intl v0.8.0,
its expected OS/architecture, and CGO_ENABLED=0, without quickjs_jit.
The Linux amd64 asset reports `noe v2.12.0` and `vcs.modified=false`.
Its SHA256 is `8fbc3b7d61bd85da49d1e23a5084b10f4b844f6abe210ef22e26a7838919d8d1`.
The five later CI assets retain the documented dist/ output-provenance
limitation (`vcs.modified=true`); their source revision, dependencies, target
settings, and published hashes match.

The published Linux amd64 asset passed version, arithmetic, regular-expression/
JSON/switch, image/model/auth/Worker/node:vm exports, and both authentication
helpers' offline help checks with exit 0 and empty stderr. Release verification
made no additional provider requests; the six pre-release live cases above
remain the provider evidence.

Clean external Go modules fetched stdlib@v2.12.0 and agent@v2.12.0 using
GOPROXY=direct without replacements or a synthetic proxy. Both ran and passed
go mod verify; agent ran in portable and gohost modes. MVS selected official
go-quickjs v0.32.0 and go-intl v0.8.0, and both consumers selected disabled JIT
VM code. All 108 changed Go/JS/module file hashes matched the published module.

The verified published Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`. Both installed
hashes match the published checksum; both report `noe v2.12.0` and passed
installed version/arithmetic checks. PATH resolves to the updated user binary.
Previous v2.11.2 executables are backed up under
`/tmp/noe-v2.12.0-release-osvi0xaf/installation` with per-path
versions and hashes. Existing processes were not restarted or interrupted;
they adopt the new executable on their next normal restart.

Evidence is retained at `/tmp/noe-v2.12.0-release-osvi0xaf/results.json`,
including pointers to implementation/live-provider evidence, Actions/Release
metadata, all assets/build records, checksums, native smoke, public consumers,
and installation records. Passing source-suite results were reused rather
than repeated for release. Native execution is Linux amd64; the other five
targets received build and checksum verification. This documentation-only
follow-up preserves the immutable release tag.

## v2.13.0 preparation — 2026-11-05

The user authorized commit, release, and the established local placement
flow after filesystem phases 1 and 2 were completed. Phase 2 is committed as
`67528d9`; this release also includes filesystem integration `e4368d2` and
agent-library optimizations `08fedd6` and `7b7df57` after v2.12.0. See the
[release notes](v2.13.0.md) for the intentionally breaking JS migration.
The public Go API/import paths remain on the existing `/v2` module line.

Checked clean native candidate: `832e4a27fbd7b22b2bde11ded016bde0ae57bc2e`.
The only production-Go difference after the verified feature source is the
CLI Version string. Go 1.27.2, go-quickjs v0.32.0, go-intl v0.8.0, disabled
JIT, the release profile, and the six-target CI workflow are unchanged.

### Reused implementation evidence

- [Filesystem phase 1](../development/stdlib-fs-integration.md) and
  [phase 2](../development/stdlib-fs-basics.md): affected core/public/runtime
  and API catalog units, targeted race checks, CLI run/eval/Workers/agent
  tools, Root/ReadOnly and lifecycle regressions, TypeScript fixtures,
  JS lint, vet, and independent reviews. The finalized phase 2 consumer
  artifact ran and built for all six targets; library suites and 170 remote
  noebot tests passed without consumer changes. Evidence and source hashes:
  `/tmp/noe-fs-phase1-IJeRd4` and `/tmp/noe-fs-phase2-0N5iae`.
- [Agent context serialization](../development/agentlib-optimization.md):
  unit/public/runtime, race, CLI context E2E, vet, and serialization/benchmark
  evidence at `/tmp/noe-agentlib-opt-g7j4w93x/results.json`.
- [Conversation appends and SSE](../development/agentlib-checkpoint-sse-optimization.md):
  agent/public/model/bridge/runtime checks, scoped race, complete local CLI
  E2E, vet, JS lint, and measurements at
  `/tmp/noe-agentlib-checkpoint-sse-t57yl1gy/results.json`.

All 52 changed Go/JS/module paths since v2.12.0 match the layered implementation
source manifests, including removed files, or the checked version-only update.
Both dependency files are unchanged. The full passing source suites are
reused rather than repeated for release.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean release-flags native build | PASS; candidate revision above, vcs.modified=false |
| Candidate version/arithmetic, regexp/JSON/switch | PASS |
| Candidate image/model/auth/Worker/node:vm exports | PASS |
| Authentication helpers' offline help | PASS |
| Filesystem migration smoke | PASS; legacy module absent, normalized error/metadata, create/truncate/sync/append/Dirent |
| Dependency/build metadata and disabled JIT | PASS |
| Selected documentation links | PASS, 150 references |
| Source manifests and diff formatting | PASS |

Release helpers, the candidate, source/evidence manifests, native smoke,
and metadata are retained at `/tmp/noe-v2.13.0-release-ujSR0q`. CI builds and
publishes the immutable tag without rerunning these source checks. Published
checksums/build records, native behavior, and clean external stdlib/agent
consumers will be checked before placement.

The existing dist/ build-output provenance limitation remains: later CI
binaries can report vcs.modified=true after earlier outputs are created.
Their source revision, dependencies, target settings, and published hashes
must still match. Native runtime checks here are Linux amd64; other targets
receive build/checksum verification.

The verified Linux amd64 release asset will atomically replace repository
`./noe` and `/home/agent/.local/bin/noe`, with v2.12.0 backups. Existing
processes are not restarted and adopt it at their next normal restart.

## v2.13.0 Release validation and local placement — 2026-11-05

- Annotated tag `v2.13.0` points to
  `821bdd0679481949adc48a30a632f2a35758cf33`, matching the peeled remote tag
  and successful release workflow revision. Only preparation documentation
  differs from checked candidate `832e4a2`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/52)
  succeeded (API run ID 233) using the unchanged build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.13.0)
  is published, neither draft nor prerelease (Release ID 166). The body matches
  the tagged English [release notes](v2.13.0.md).

All seven assets were downloaded, and all six binary hashes match SHA256SUMS.
Their embedded build records name the tag revision, go-quickjs v0.32.0,
go-intl v0.8.0, expected OS/architecture, and CGO_ENABLED=0, without quickjs_jit.
Linux amd64 reports `noe v2.13.0` and `vcs.modified=false`; its SHA256 is
`397a30f77967408893afadebe86585f7c7e70a032400c6d7f9d3986b7b52142b`.
The other five targets retain the existing dist/ output-provenance limitation
(`vcs.modified=true`); revision, dependencies, target settings, and published
hashes match.

The actual Linux amd64 asset passed version/arithmetic, regexp/JSON/switch,
image/model/auth/Worker/node:vm exports, both authentication helpers' offline
help, and filesystem migration smoke with exit 0 and empty stderr. The
filesystem check confirmed the removed module, symbolic errors and native
errno, Date/type-bit metadata, and create/truncate/sync/append/Dirent behavior.
No additional provider or login requests were made for release verification.

Clean external modules fetched stdlib@v2.13.0 and agent@v2.13.0 directly,
without replacements or a synthetic proxy. Both ran and passed go mod verify;
agent ran in portable and gohost modes. MVS selected official go-quickjs
v0.32.0 and go-intl v0.8.0, and both consumers selected disabled JIT VM code.
All 52 changed Go/JS/module paths matched the downloaded published module or
were confirmed absent when removed by this release.

The verified Linux amd64 asset atomically replaced both
`/home/agent/projects/noe/noe` and `/home/agent/.local/bin/noe`. Both hashes
match the published checksum, both report `noe v2.13.0`, and installed
version/arithmetic checks passed. PATH resolves to the updated user binary.
Previous v2.12.0 executables are backed up under
`/tmp/noe-v2.13.0-release-ujSR0q/installation`, with hashes and versions.
Existing processes were not restarted or interrupted; they adopt the new
executable at their next normal restart.

Evidence is retained at `/tmp/noe-v2.13.0-release-ujSR0q/results.json`, including
implementation/source manifests, candidate checks, Actions/Release metadata,
assets/build records, published smoke, public consumers, and installation.
Passing source-suite results were reused. Native runtime verification is
Linux amd64; the other five targets received build/checksum verification.
This documentation-only follow-up preserves the immutable release tag.


## v2.14.0 preparation — 2026-11-06

The user authorized release publication and a consolidated noebot instruction.
This release contains process integration `64bd5c4`, standard-I/O integration
`eb460bf`, and combined cancellation/asynchronous disposal `02b4bb7` after
v2.13.0. See the [release notes](v2.14.0.md),
[roadmap](../development/stdlib-roadmap.md), and
[noebot migration instructions](../development/noebot-v2.14.0-migration.md).
The public Go API/import paths retain the existing `/v2` module line.

Checked clean native candidate: `3f8d4934c7f581dc34d2ca43ace275f4fb3910e6`.
All 59 feature Go/JS/module paths match the finalized phase 4 source manifest,
including removed paths. The only additional production-Go change is the CLI
Version string updated for this release. Go 1.27.2, go-quickjs v0.32.0, go-intl v0.8.0, disabled JIT, both
dependency files, the distribution profile, and the six-target CI workflow
are unchanged.

### Reused implementation evidence

- Process integration: affected internal/public/runtime units, focused race,
  process CLI/E2E, aliases and capability separation, external consumers and
  six-target builds, library/noebot suites, declarations, API docs, lint, vet,
  and independent review. Evidence:
  `/tmp/noe-process-integration-863auo4a/results.json`.
- Standard-I/O integration and pipe shutdown: affected units, focused race,
  ProcessIO/low-level/HTTP/stdin CLI E2E, external consumers and six-target
  builds, library/noebot suites, authentication helper fixtures, declarations,
  docs, lint, vet, and independent review. Evidence:
  `/tmp/noe-stdio-integration-dkaizbjk/results.json`.
- Combined cancellation and resource disposal: affected units, focused race
  and GC/lifetime checks, CLI run/eval/Worker/events/fixture-agent E2E, external
  consumers and six-target builds, declarations, API docs, JS lint, vet, and
  independent review. Temporary remote noebot revision
  `45de74771d9c048448afb1e7f1039b0b45a01443` passed 208 checks with only the
  two spawn imports changed. Evidence:
  `/tmp/noe-cancellation-cleanup-v90s154r/results.json`.

| Lightweight release verification | Result |
| --- | --- |
| Configured CLI version test, CGO disabled | PASS |
| Clean release-flags native build | PASS; candidate above, vcs.modified=false |
| Candidate version/arithmetic, regexp/JSON/switch | PASS |
| Candidate image/model/auth/Worker/node:vm exports | PASS |
| Authentication helpers' offline help | PASS |
| Filesystem migration and await-using disposal | PASS |
| Spawn aliases, removed module, output/status, repeated disposal | PASS |
| Standard-I/O aliases, input/output, removed synchronous/module entry points | PASS |
| Combined signal reason, synthetic events, pending pipe cancellation and lock release | PASS |
| Dependency/build metadata and disabled JIT | PASS |
| Selected documentation links | PASS, 328 local references |
| Source manifests and diff formatting | PASS |

Release helpers, source continuity records, the clean candidate, and focused
smoke results are under `/tmp/noe-v2.14.0-release-zghyjsva`.
CI builds and publishes the immutable tag without repeating source suites.
Published checksums/build records, native behavior, and clean external Go
consumers will be checked after publication.

The remote noebot main was rechecked at the same revision. No real noebot
repository or running service is changed by this release. The existing
shared NOE executable remains installed until noebot's rollout coordinates
its required import/minimum-version changes with the v2.14.0 executable.
Both repository `./noe` and `/home/agent/.local/bin/noe` are kept on v2.13.0.
The migration instructions include the earlier optional filesystem work.

The existing dist/ output-provenance limitation remains: later CI binaries
can report vcs.modified=true after earlier outputs are created. Revision,
dependency, target, and published hash checks still apply. Native execution
is Linux amd64; the other five targets receive build/checksum verification.


## v2.14.0 publication and coordinated rollout — 2026-11-06

- Annotated tag `v2.14.0` points to `d62723041863523283f2d750bd83be9d4feee00e`, matching the
  peeled remote tag and successful workflow revision. Only preparation
  documentation differs from the verified native candidate `3f8d493`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/53) succeeded (API run ID 234) using the
  unchanged six-target build/checksum/upload job.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.14.0) is published, neither draft nor prerelease
  (Release ID 167). Its body matches the tagged English
  [release notes](v2.14.0.md).

All seven assets were downloaded. Every binary matches SHA256SUMS, its expected
OS/architecture and CGO_ENABLED=0, the tag revision, official go-quickjs v0.32.0,
and go-intl v0.8.0, without quickjs_jit. Linux amd64 reports `noe v2.14.0`,
`vcs.modified=false`, and SHA256
`5cff27e4e6d837f8a08a0eb193e0629807b2a5215dae0b773d4f7ec9f88f4235`.
The other five targets retain the existing dist/ output-provenance limitation
(`vcs.modified=true`); revision, dependency, target, and checksum checks pass.

The published Linux amd64 asset passed all ten focused native smoke cases:
version/arithmetic, regexp/JSON/switch, image/model/auth/Worker/node:vm exports,
both authentication helpers' offline help, filesystem migration, spawn
migration/status/disposal, stdio with combined cancellation and pipe shutdown,
and await-using file disposal. Every check exited 0 with empty stderr.
No provider requests or login flows were needed for release verification.

Clean external modules fetched stdlib@v2.14.0 and agent@v2.14.0 directly,
without replacements or a synthetic proxy. Both passed go mod verify; agent
ran in portable and gohost modes. MVS selected official go-quickjs v0.32.0
and go-intl v0.8.0, and both consumers selected disabled JIT VM code.
All 60 changed Go/JS/module paths since v2.13.0 match the downloaded modules
or are absent when removed. These comprise the 59 feature paths checked
before version preparation plus the CLI version update.

The consolidated [noebot instructions](../development/noebot-v2.14.0-migration.md)
cover the two required spawn-import edits, the new minimum NOE version,
validation commands, coordinated deployment/rollback, and the previously
recorded optional filesystem adoption and cancellation considerations.
The actual noebot repositories and running services were not changed.
Repository `./noe` and `/home/agent/.local/bin/noe` were verified unchanged
on v2.13.0 with their published hash. Executable placement is part of the
coordinated noebot rollout because old noebot imports fail under v2.14.0.

Evidence is retained at `/tmp/noe-v2.14.0-release-zghyjsva/results.json`, with source continuity,
candidate/published smoke, Actions/Release metadata, all assets and build
records, published-consumer manifests, and installed-binary hashes.
Passing implementation source suites were reused. Native execution is Linux
amd64; the other five targets received build/checksum verification.
This documentation-only follow-up preserves the immutable release tag.

## v2.15.0 preparation — 2026-11-06

The user authorized committing WebSocket headers and publishing a release.
The checked feature commits are filesystem watching `10a8f70`, default source
maps `baa984d`, data imports/prefixes/scopes `fd8702b`, and WebSocket headers
`7db6835`. See [release notes](v2.15.0.md) for behavior and compatibility.

All 54 changed Go/JS/declaration/module paths since v2.14.0 match the combined
implementation manifests. The sole additional production-Go adjustment is the
CLI Version string. The workflow/profile and engine remain unchanged; native
watching adds fsnotify v1.10.1. Go 1.27.2, official go-quickjs v0.32.0,
go-intl v0.8.0, and disabled JIT remain selected.

### Reused implementation verification

- Filesystem watching: affected units/race, CLI/Worker/agent paths, capability
  and cleanup checks, external consumers and six-target builds, declarations,
  vet, and independent review. Evidence: `/tmp/noe-fs-watch-7lk4w_xp/`.
- Source maps: affected units/race, run/eval/Worker/events/agent diagnostics,
  selected-filesystem boundaries, public stdlib/agent consumers and cross
  builds, vet, and bounded review. Evidence: `/tmp/noe-source-maps-qy4kygxm/`.
- Data imports and import maps: local/HTTP raw bytes, canonical-ID/type cache
  identity, nested scope/prefix resolution, CLI/Workers/parent-child agents,
  filesystem/HTTP capability boundaries, units/race, public consumers, vet,
  and resolution review. Evidence: `/var/tmp/noe-module-loading-5rpc_di3/`
  and final HTTP policy `/var/tmp/noe-http-data-m4spw6b5/`.
- WebSocket headers: affected units, WS/WSS main/Worker profile and snapshot
  checks, race, CLI/Worker/fixture-agent exchange, standalone public Go module,
  TypeScript fixtures, vet, and bounded review/re-review. Evidence:
  `/var/tmp/noe-websocket-headers-syq4pang/`.

### Lightweight release verification

Clean native candidate: `9312fd30a497e6005231d8f9220a3ef65d853236`.
Its release-flags build passed, with CGO disabled, the expected revision,
`vcs.modified=false`, official engine/Intl versions, fsnotify v1.10.1, and no JIT
build tag. The configured-version unit test passed. Candidate smoke passed
version/arithmetic, watcher construction/disposal, inline source mapping,
local JSON/text/bytes through map prefixes/scopes, HTTP raw-body data imports
(including BOM behavior), and authenticated WebSocket exchange/clean close.
All seven checks exited zero with empty stderr.

The public module import paths retain `/v2`. Source suites are reused rather
than repeated for release preparation. CI will build the six distribution
artifacts, create SHA256SUMS, and publish the immutable selected tag; it will
not rerun source tests. Published assets/build metadata, native smoke, and
clean external Go modules will be checked after publication.

Release helpers, source continuity, clean candidate, and smoke records are at
`/var/tmp/noe-v2.15.0-release-e2jll9xq/`. Local executable placement and service
restarts are not part of this publication. The inspected repository/user
executables still report v2.13.0. No provider or login requests were made.
Native execution is Linux amd64. Other targets receive CI build/checksum
verification, with the existing later-artifact dist/ vcs.modified limitation.

## v2.15.0 publication — 2026-11-06

- Annotated tag `v2.15.0` points to
  `8ba4067db0458cd618b7c360505c46ef0c67e837`, matching the peeled remote tag
  and release workflow source. Only preparation documentation differs from
  the clean candidate `9312fd3`.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/54)
  succeeded (API run ID 235), using the existing six-target build/checksum/
  upload job without repeating source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.15.0)
  is published, neither draft nor prerelease (Release ID 168). Its body
  matches the tagged English [release notes](v2.15.0.md).

All seven assets were downloaded and all six binary hashes match SHA256SUMS.
Build metadata confirms the expected tag revision, target OS/architecture,
CGO_ENABLED=0, official go-quickjs v0.32.0 and checksum, go-intl v0.8.0,
fsnotify v1.10.1, and no quickjs_jit build tag. Linux amd64 reports
`noe v2.15.0`, `vcs.modified=false`, and SHA256
`a73fa313bf960fee028e404ccdf1ea7e9de475126a8fe0526ac7d86130eaea35`.
The other five artifacts retain the existing dist/ vcs.modified=true
limitation; their revision, dependencies, settings, and hashes match.

The published Linux amd64 binary passed all seven focused checks:
version/arithmetic, native watcher construction/disposal, inline source-map
stack mapping, local JSON/text/bytes imports through prefixes/scopes, HTTP
raw-body imports and BOM behavior, and authenticated WebSocket exchange with
clean close. Every check exited zero with empty stderr. Native execution on
other targets was not performed.

Clean external modules fetched public stdlib@v2.15.0 and agent@v2.15.0
using direct module resolution, without replacements or a synthetic proxy.
Both passed go mod verify. The stdlib consumer exercised the public runtime,
including watching, source maps, local/HTTP data imports, and WebSocket
headers. The agent consumer passed portable and Go-host modes. MVS selected
the official engine/Intl versions and disabled-JIT VM files. All 55 changed
Go/JS/declaration/module paths since v2.14.0 match both downloaded modules.

The implementation feature commits are `10a8f70`, `baa984d`, `fd8702b`, and
`7db6835`. This documentation-only publication record does not move the tag.
Evidence, assets, source manifests, build metadata, smoke results, and clean
public Go consumers are at `/var/tmp/noe-v2.15.0-release-e2jll9xq/`.
Local repository/user executables were verified unchanged at v2.13.0; this
publication did not place binaries, restart applications, modify noebot, or
make paid provider/login requests.

## v2.16.0 preparation — 2026-11-07

The user authorized releasing the completed standard-library work. The
implementation checkpoints are EventSource/SQLite `1d04402`, filesystem
`295fb53`, process/HTTP/Serve `3997dc0`, WebSocket opening `248e74a`, and
connected close/interruption `617cfcd`. See [release notes](v2.16.0.md) and
the consolidated [migration guide](v2.16.0-migration.md) for breaking imports,
namespace defaults, body limits, asynchronous shutdown, and close events.

All 198 changed Go/JS/declaration/module paths since v2.15.0 match the final
implementation manifest, except the checked CLI Version string update.
The release workflow/profile are unchanged. SQLite adds ncruces/go-sqlite3
v0.36.0 and its translated SQLite dependencies; Go 1.27.2, official
QuickJS v0.32.0, Intl v0.8.0, and disabled JIT remain selected.

### Reused implementation evidence

- EventSource: parsing/reconnection/IDs/terminal failures, Fetch capability,
  body and timer cancellation, TLS/cookies, Worker cleanup, race and CLI/
  fixture-agent checks. `/var/tmp/noe-eventsource-q6gsfklc`.
- SQLite: queue/transaction/rollback, types/BLOB/int64, Root/Cwd/ReadOnly and
  sidecars, cancellation and Worker cleanup, external consumers, CGO-free
  candidate and six-target compilation. `/var/tmp/noe-sqlite-w4mhlx_e`.
- Filesystem/process/HTTP migrations: full affected core/public/integration
  suites, capability selections, native ownership, cancellation, types,
  examples/hidden libraries, consumer artifacts and six-target builds.
  `/var/tmp/noe-fs-policy-aj2_zwmi`, `/var/tmp/noe-process-policy-6fHylF`,
  and `/var/tmp/noe-http-policy-8FsuKH`.
- Serve limits/async close/disposal: exact/over-limit streaming behavior,
  handler progress, shared close promise, graceful deadline/forced cleanup,
  race, real CLI/Worker/agent paths and consumers.
  `/var/tmp/noe-serve-policy-bOYsbk`.
- WebSocket lifecycle: opening cancellation, late delivery, blocked-write
  interruption, queued sends, peer ACK and code/reason/wasClean, native
  progress while JS is busy, Worker cancellation, final affected race and
  CLI/consumer checks. `/var/tmp/noe-websocket-lifecycle-P6J6DU` and
  `/var/tmp/noe-websocket-close-apjtaav1`.

Every listed slice has a passed verification record. New release preparation
changes version and documentation only; unchanged source suites, race/E2E,
consumer cross-builds, and long waits were not repeated for this release.

### Lightweight release verification

Clean candidate revision: `2634c7608542bb8356eb03d5de35b238936cec4e`.
The CGO-disabled release-flags build passed with the expected revision,
`vcs.modified=false`, target metadata, official engine/Intl and SQLite
versions, and no quickjs_jit tag. The configured-version unit test passed.

Eight native checks passed with zero exits and empty stderr: version,
arithmetic, filesystem/process imports and command execution (including
rejection of all ten removed imports), shared asynchronous HTTP close,
EventSource messages/named events, SQLite bigint/BLOB/transaction/rollback,
authenticated WebSocket exchange and clean empty close, and bundled docs.
Both README release entries and the English release/migration notes are
updated. Relative-link/whitespace checks and a scoped independent docs review
passed without actionable findings.

The public Go packages retain `/v2`. CI will build the six distribution
binaries, create SHA256SUMS, and publish the selected immutable annotated tag
without repeating local source suites. Downloaded artifacts, metadata, smoke,
and direct published-module consumers are verified after publication.

Evidence and helpers: `/var/tmp/noe-v2.16.0-release-e9ux2qxa`.
Native execution verification is Linux amd64. Other targets receive existing
implementation compilation plus CI build/checksum verification. This release
does not install binaries, restart services, modify noebot, or make provider
or login requests.

## v2.16.0 publication — 2026-11-07

- Annotated tag `v2.16.0` points to
  `797b9fbfa9884cabdd682fdf79afc2d80015fae5`, matching the peeled remote tag
  and CI source. Only the preparation record differs from clean native
  candidate `2634c76`; the validated runtime source is unchanged.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/55)
  succeeded (API run ID 236, job 257), building all six targets and publishing
  checksums/assets without repeating local source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.16.0)
  is published, neither draft nor prerelease (Release ID 169). Its body
  matches the tagged English release notes.

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
Build metadata confirms the expected tag revision and target OS/architecture,
CGO_ENABLED=0, official go-quickjs v0.32.0 and checksum, go-intl v0.8.0,
fsnotify v1.10.1, SQLite driver v0.36.0/translated SQLite v6.4.35401, and no
quickjs_jit tag. The Linux amd64 SHA256 is
`13782c9bf8c30c64808da7a9fd577d978e8e123928d7dfbc41cfaae8b601849e`;
it reports `vcs.modified=false`. Other artifacts retain the existing generated-
dist/ `vcs.modified=true` limitation; their tag revisions, settings,
dependencies, and checksums match.

The downloaded Linux amd64 binary passed the same eight native checks as the
candidate: version/arithmetic, filesystem/process migration and removed imports,
asynchronous HTTP close, EventSource, SQLite bigint/BLOB/transaction/rollback,
authenticated WebSocket exchange/clean empty close, and bundled docs. Each
exited zero with empty stderr. Native execution on other targets was not
performed.

Clean external modules fetched stdlib@v2.16.0 and agent@v2.16.0 through direct
module resolution, without checkout replacements or a synthetic proxy. Both
passed go mod verify; stdlib and portable/Go-host agent consumers ran
successfully. Engine/Intl versions and disabled-JIT VM files match the release.
For both downloaded modules, all 195 changed in-module Go/JS/declaration/
dependency paths match the tag. Three additional changed paths belong to a
nested experimental module and are correctly excluded from the parent Go
module archive. The published-source verification helper was corrected to
handle that exclusion; successful runtime checks were reused.

Publication evidence, downloaded assets, build metadata, smoke records,
module manifests, and helpers are at
`/var/tmp/noe-v2.16.0-release-e9ux2qxa`. Repository/user executables match
their pre-release hashes and versions. This documentation-only result record
does not move the release tag. No installed executable replacement, service
restart, noebot change, or paid provider/login request was performed.

## v2.17.0 preparation — 2026-11-07

The continuation request was used for local preparation of the completed
HTTPS/WSS listener slice at `6cdc02fbdd803dbace8cf484d100bdbfde0a8f7c`.
Publication is pending. See the [release notes](v2.17.0.md) for JavaScript PEM
options, host TLS, HTTP/1.1/WSS transport, and the Go keyed-literal migration.
The published download/module instructions continue to identify v2.16.0.

### Reused implementation evidence

The [HTTPS/WSS record](../development/stdlib-https.md) and
`/var/tmp/noe-https-vm9c6p5e` retain successful affected HTTP/Serve/WebSocket
and Worker checks, new public HTTPS/WSS cases, race checks, real CLI E2E,
types, embedded docs, example lint, vet, and bounded static review.
Public consumers run against the checkout and an isolated module artifact
with CGO disabled, and build for all six distribution targets.

The initial aggregate race command failed only in the existing queued-opening
WebSocket test. Its owner-delivery assumption was corrected by gating the
handshake response until Eval returns; the focused race check passes. No
socket production behavior changed for that correction.

All 72 recorded implementation/dependency source paths still match their
verified manifest. Source changes after `6cdc02f` consist only of the checked
CLI version literal. The 17 changed Go/JS/declaration paths since v2.16.0 are
recorded in the release source manifest. Dependencies and the release
profile/workflow are unchanged from v2.16.0. Unchanged source suites, race/E2E,
long waits, and consumer cross-builds were not repeated for this preparation.

### Lightweight release verification

Clean candidate revision: `e7d8f5e418eba434d5d131dc31a2b9931669b7b3`.
The configured-version unit test and CGO-disabled release-flags build passed.
Build metadata confirms that revision, `vcs.modified=false`, Linux amd64,
Go 1.27.2, official go-quickjs v0.32.0, go-intl v0.8.0, and no quickjs_jit tag.

Four native smoke checks passed with zero exits and empty stderr: version
(`noe v2.17.0`), arithmetic, HTTPS configuration validation/redaction, and
the bundled Serve reference. The release notes, both README source-version
examples, Go migration notice, and local links/whitespace are checked.

Candidate: `/var/tmp/noe-v2.17.0-release-yk3xb7im/candidate`, SHA256
`fe54e4b84797a24b84ced19c71e5ca156bf41dda8f193f5d50ff7f8790df0bbf`.
That directory retains source continuity, build metadata, smoke logs, and
implementation evidence links. The following preparation record changes
documentation only and does not invalidate this candidate's source checks.

No new tag, push, release, executable installation, service restart, noebot
change, or provider/login request was performed. Both installed copies remain
the verified v2.16.0 asset. On an explicit publication instruction, tag the
documentation-only successor without changing validated source; CI builds
the six binaries and checksums. Downloaded assets, metadata, focused native
smoke, and direct published-module consumers are post-publication checks.

## v2.17.0 publication — 2026-11-07

- Annotated tag `v2.17.0` points to
  `438f0bf119a8f1989ccd41679ee42d6f9773db1a`, matching the peeled remote tag
  and CI source. Its tag object is `2a82d8a7f03805dad767a53c3a94abb22add155c`.
  Only documentation differs from the clean candidate `e7d8f5e`; all 17
  validated changed source/declaration paths remain identical.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/56)
  succeeded (API run ID 237, job 258), building all six targets and publishing
  assets/checksums without repeating local source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.17.0)
  is published, neither draft nor prerelease (Release ID 170). Its body
  matches the tagged English release notes.

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
Build metadata confirms the tag revision, expected OS/architecture,
CGO_ENABLED=0, go-quickjs v0.32.0 and checksum, go-intl v0.8.0,
fsnotify v1.10.1, SQLite driver v0.36.0/translated SQLite v6.4.35401, and no
quickjs_jit tag. The Linux amd64 SHA256 is
`82873c67be492a9adf977c88ef141451a4206718cfac0fc43d65ef093ae7f483`;
it reports `vcs.modified=false`. The other five artifacts retain the previously
recorded generated-dist/ `vcs.modified=true` limitation; revision, settings,
dependencies, and checksums match.

The downloaded Linux amd64 binary passes the candidate's four native checks:
version (`noe v2.17.0`), arithmetic, HTTPS validation/redaction, and bundled
Serve documentation, each with exit zero and empty stderr. Additional native
smoke runs the HTTPS/WSS example with an ephemeral certificate and explicit
client trust: health/JSON requests, HTTP/1.1 ALPN despite an HTTP/2 offer, WSS
text/binary echo, and a normal close exchange pass. Interrupting the CLI gives
the expected status 1/cancellation diagnostic and releases its listener port.
Native execution on other targets was not performed.

Clean external modules fetch stdlib@v2.17.0 and agent@v2.17.0 with direct
module resolution, without replacements or a synthetic proxy. Both pass
go mod verify; the stdlib HTTPS/WSS consumer and portable/Go-host agent modes
run successfully. Engine/Intl versions and disabled-JIT VM files match the
release. All 17 changed Go/JS/TypeScript source paths match the tag in both
downloaded modules. The initial manifest omitted two TypeScript fixture paths;
the helper now includes them, and the final 17-path comparison passes while
reusing the successful execution results.

Evidence, assets, build metadata, source manifests, smoke records, public
consumers, and helpers are at `/var/tmp/noe-v2.17.0-release-yk3xb7im`.
Both installed binaries retain the verified v2.16.0 SHA256 and were not
replaced. This documentation-only publication record does not move the tag.
No service restart, noebot change, or paid provider/login request was performed.

## v2.17.0 local installation and standing release instruction — 2026-11-07

After publication, the user requested installation and instructed that future
releases include local installation. This standing authorization is recorded in
AGENTS.md and the session handoff: complete publication verification, then
install at both local executable paths without a separate approval prompt.
Running-service restarts and noebot changes remain separate actions.

The verified published Linux amd64 asset atomically replaced both
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
`noe v2.17.0` and match the published SHA256
`82873c67be492a9adf977c88ef141451a4206718cfac0fc43d65ef093ae7f483`.
PATH resolves to `/home/agent/.local/bin/noe`. Installed version/arithmetic and
both authentication-helper help paths pass with zero exits and empty stderr.
The identical release asset's HTTPS/WSS and other runtime results were reused.

Previous v2.16.0 executables, checksums/versions, and installed verification
records are retained at `/var/tmp/noe-v2.17.0-install-edf2149e`
(`installation.json`, `previous-0-noe`, and `previous-1-noe`). No running
process was restarted, noebot was not changed, and no login/provider request
was made. This documentation-only follow-up does not move the release tag.

## Distribution build metadata correction — 2026-11-07

The root `.gitignore` now excludes `/dist/`. This prevents earlier distribution
outputs from marking subsequent builds dirty. The workflow, application code,
dependencies, and published artifacts are unchanged.

A minimal Go/Git reproduction using the repository's ignore rules confirms
`vcs.modified=false` for the initial build and `true` after a distribution
output exists under the old rules. With `/dist/` ignored and the rule committed,
subsequent output remains clean; an actual tracked source edit still produces
`vcs.modified=true`. Evidence: `/var/tmp/noe-ci-provenance-28dxjsmx/verification.json`.
No full runtime suite or six-target distribution rebuild was needed for this
ignore-only change. Future releases use the correction; existing v2.17.0 assets
retain their recorded metadata. No new release or installation was performed.

## v2.18.0 preparation — 2026-11-07

The user explicitly requested release and local installation of the completed
raw TLS (`ba5c37d`) and UDP (`8acc44b`) slices. The distribution-output ignore
correction is `acb1ee2`. See [release notes](v2.18.0.md) for the new APIs and
the Go Modules keyed-literal migration.

### Reused implementation evidence

- Raw TLS trust/hostname/mTLS, configuration snapshots, stream shutdown,
  handshake/callback/queued-result ownership, cancellation, Worker cleanup,
  native blocked I/O and read-cancel correction, affected race, types/docs,
  CLI examples, standalone consumers, six-target builds, and bounded review:
  `/var/tmp/noe-raw-tls-940je7qo`.
- UDP binary/text/empty/max packets and source addresses, IPv4/IPv6/hostname,
  byte snapshots, scoped cancellation/deadline reset, bind handoff, close/
  disposal/Worker/runtime cleanup, affected TCP/Unix/TLS race regressions,
  types/docs, CLI, standalone consumers, six-target builds, and bounded review:
  `/var/tmp/noe-udp-mkdxtl0z`.
- Generated output exclusion with clean/dirty metadata reproduction:
  `/var/tmp/noe-ci-provenance-28dxjsmx`.

All 293 runtime/dependency/reference paths match the final implementation
manifest except two exact version-only changes: the CLI version literal and
two release-availability sentences in the embedded socket reference. No API
logic or dependency changed during preparation. Profile/workflow are unchanged
from v2.17.0. Completed source suites, race/E2E and consumer cross-builds were
reused, without repeating them for the release.

### Lightweight release verification

Clean candidate revision: `666116dee34fa0b6d9fc4242f72132b4ac1ca5d3`.
CGO-disabled release-flags build, configured-version unit test, and the affected
embedded-doc catalog pass. Metadata confirms that revision, vcs.modified=false,
Linux amd64, Go 1.27.2, official go-quickjs v0.32.0/go-intl v0.8.0, and no JIT.

Five native checks pass with zero exits and empty stderr: version
(`noe v2.18.0`), arithmetic, UDP packet round-trip, verified TLS stream round-trip
with an ephemeral identity, and bundled socket reference. An initial docs
smoke assertion expected full member text from the module inventory command;
the helper was corrected to the documented inventory output and passed,
reusing the successful runtime checks. Product source did not change.

Candidate: `/var/tmp/noe-v2.18.0-release-ur4u1vbf/candidate`, SHA256
`096f1ee615d9b2b46d6932d72b3e32c66c9a5eb92f29ca27f2038fee60875465`.
That directory retains source continuity, build metadata, native checks,
implementation evidence links, and publication/install helpers.

Tag a documentation-only successor of the clean candidate. CI builds the six
distribution binaries and checksums without repeating local source suites.
After publication, verify downloaded assets/metadata, native smoke and direct
public Go consumers, then install the verified native asset at both authorized
paths with backups and installed checksum/version/PATH checks. Running services,
noebot, and real-account/provider access remain outside this release.

## v2.18.0 publication and installation — 2026-11-07

- Annotated tag `v2.18.0` points to
  `51f08bc3dac66d133bd7a58caacd414471e5154b`, matching the peeled remote tag
  and CI source. Tag object: `b69cea33b3ad6815cba30f2c4e8d9b2ebae5c84d`.
  Only preparation/handoff documentation differs from clean candidate
  `666116d`; the validated runtime/reference source is unchanged.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/57)
  succeeded (API run 238, job 259), building all six targets and uploading
  checksums/assets without repeating completed source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.18.0)
  is published, neither draft nor prerelease (Release ID 171). Its body matches
  the tagged English release notes.

All seven assets were downloaded. All six binary hashes match SHA256SUMS.
Metadata confirms the tag revision, target OS/architecture, Go 1.27.2,
CGO_ENABLED=0, go-quickjs v0.32.0 and checksum, go-intl v0.8.0,
fsnotify v1.10.1, SQLite driver v0.36.0/translated SQLite v6.4.35401, and no
quickjs_jit tag. All six now report `vcs.modified=false`, confirming that
ignoring generated dist/ resolved the previous later-build metadata issue.

The Linux amd64 asset SHA256 is
`94d5976b9ae253790019a54ea4fbf227bcfa2a460f8a468059df5d8a4585fde1`.
It passes five native checks with zero exits and empty stderr: version
(`noe v2.18.0`), arithmetic, UDP packets/echo/source addresses, trusted TLS
stream/half-close echo with an ephemeral identity, and bundled socket docs.
Native execution on other targets was not performed.

Clean external modules fetch stdlib@v2.18.0 and agent@v2.18.0 with direct
resolution, without replacements or a synthetic proxy. Both pass go mod
verify; stdlib's TLS/UDP cases and portable/Go-host agent modes run successfully.
Engine/Intl versions and disabled-JIT VM files match. All 27 changed Go/JS/TS
paths match the tag in both downloaded module copies.

After publication verification, the downloaded native asset atomically replaced
both `/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both hashes
match the published checksum and both report `noe v2.18.0`. PATH resolves to
the user binary. Installed arithmetic and both authentication-helper help
checks pass with zero exits and empty stderr. Identical-asset runtime checks
were reused. Previous v2.17.0 binaries and installation records are retained at
`/var/tmp/noe-v2.18.0-install-ltin8afa` (`installation.json` and per-path backups).

Release evidence, assets, metadata, native smoke, source manifests and public
consumers are at `/var/tmp/noe-v2.18.0-release-ur4u1vbf`. This documentation-only
follow-up preserves the immutable tag. No running service was restarted,
noebot was not changed, and no paid provider or login request was made.

## v2.19.0 preparation — 2026-11-07

The user explicitly authorized publishing Storage implementation `dfa497e`
and installing its verified asset at both existing vm201 executable paths,
with backups and post-install version/Storage checks. Other hosts, service
restarts, and noebot changes are excluded.

Implementation evidence is `/var/tmp/noe-web-storage-bvqxqjs1`: affected unit
packages, focused storage/profile/CLI race, actual CLI process/Worker/example
E2E, declarations, docs, vet/lint, and external checkout/module-artifact Go
consumers pass. The review's inherited descriptor getter deadlock is fixed;
the regression fails against the earlier artifact, passes on current source,
and one fix-only re-review confirms resolution. Reuse these results.

All 309 implementation runtime/dependency/reference paths match except the
exact CLI version update and availability wording in three embedded reference
pages. Runtime logic, dependencies, release profile, and workflow are unchanged.
No full source/E2E/race or consumer cross-build suite was rerun for release.

Clean candidate revision: `885af1f3df33bdf9c20fc43cd969dc05506cffc7`.
The CGO-disabled release-flags candidate, configured-version unit test, and
changed embedded-doc catalog pass. Metadata confirms this revision,
vcs.modified=false, Linux amd64, Go 1.27.2, official go-quickjs v0.32.0 /
go-intl v0.8.0, and no JIT. Seven native checks pass: v2.19.0 version, default
sessionStorage, explicit-file writes/prototype-hook regression, fresh-process
persistence with Worker sharing/session isolation, two real example counter
runs, and bundled Storage reference. All exits are zero with empty stderr.

Candidate: `/var/tmp/noe-v2.19.0-release-pmyv5yje/candidate`, SHA256
`38b896a6e5992bb7a15bcebe6f877ea50d59eff7a3d68f7486468a9f90ddcf15`.
This directory retains source continuity, smoke, metadata, and publication /
installation helpers. Tag a documentation-only successor of this candidate;
CI builds six assets and SHA256SUMS without repeating local source tests.
Verify downloaded assets, metadata, native smoke and direct published Go
consumers before installing at both authorized paths.

## v2.19.0 publication and installation — 2026-11-07

- Annotated tag `v2.19.0` points to
  `4e6721d84c5fdef7bc3b4482cd3b8d5d43df86a0`, matching the peeled remote tag
  and CI source. Tag object: `bdd709adbc8539c7f07b4d9bd1d9982e90dd6442`.
  Only preparation/handoff documentation differs from candidate `885af1f`;
  all 309 validated runtime/dependency/reference paths remain identical.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/58)
  succeeded (API run 239, job 260), building six targets and publishing assets
  and checksums without repeating completed source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.19.0)
  is published, neither draft nor prerelease (Release ID 172). Its body matches
  the tagged English release notes.

All seven assets were downloaded. All six binary hashes match SHA256SUMS;
metadata confirms the tag revision, expected OS/architecture, Go 1.27.2,
CGO_ENABLED=0, trimpath, pinned engine/Intl/SQLite dependencies, and no JIT.
All six report vcs.modified=false. A temporary verifier assertion expected
ldflags in trimpath build metadata; that unavailable-field assertion was
removed. Native version is verified by execution, with no product change.

Linux amd64 SHA256:
`ebead4e5c3b7ae1d9ebcc41b1a3c742566eae6ae8306e5740b5be937b7015d83`.
The downloaded native asset passes the seven version/Storage/prototype-hook/
process-persistence/Worker/example/reference checks, with zero exits and
empty stderr. Other targets were not executed natively.

External modules fetch stdlib@v2.19.0 and agent@v2.19.0 directly, without
replacements or a synthetic proxy. Module verification, stdlib Storage
main/Worker/persistence cases, and both portable and Go-host agent modes pass.
All 22 changed Go/JS/TS paths match the immutable tag in both downloaded module
copies. Engine/Intl versions and disabled-JIT VM files are confirmed.

After publication verification, both vm201 executables were backed up, staged,
and atomically replaced with that verified Linux asset:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.19.0` and match the published SHA256. Both execute default
sessionStorage and explicit-file localStorage writes/fresh-process reads,
including UTF-16 preservation, session reset, and the prototype-hook regression.
Installed arithmetic and authentication-helper help checks also pass; no real
login or provider request is made. Storage checks use private fixture files.

Previous v2.18.0 copies, each SHA256
`94d5976b9ae253790019a54ea4fbf227bcfa2a460f8a468059df5d8a4585fde1`,
are retained as `previous-0-noe` and `previous-1-noe` under
`/var/tmp/noe-v2.19.0-install-4yu_9iy0`, alongside `installation.json` and
post-install stdout/stderr. Release evidence, downloaded assets, source
continuity, native checks and public consumers are at
`/var/tmp/noe-v2.19.0-release-pmyv5yje`.

Publication and both requested installations are complete. This record does
not move the immutable tag. Other VMs/hosts, noebot placement/restarts, and
service restarts were not changed; no paid provider or real login was used.


## v2.20.0 preparation — 2026-11-08

The user explicitly authorized releasing the Web Crypto correction and
installing the verified native asset at both vm201 executable paths. The
implementation is `6c8a23d` with error-order follow-up `2e8a197`; other hosts,
service restarts, noebot changes, real login and application-provider calls
remain excluded.

Implementation evidence is `/var/tmp/noe-webcrypto-46m8xyzx`, the independent
pi GLM 5.3 / max report and parent primary-specification dispositions are at
`/var/tmp/noe-webcrypto-pi-review-dodw0o1o`, and the accepted finding's fix is
verified at `/var/tmp/noe-webcrypto-derivekey-qgsnbji4`. Reuse affected units,
focused race, types/docs/lint/vet, checkout/source-artifact consumers and SDK
results for unchanged paths. The error-order regression fails before the fix,
passes after it, and its focused public/native/legacy tests and CLI cases pass.
No independent fix re-review or complete Web Crypto audit is claimed.

All 312 implementation runtime/dependency/reference paths match the verified
source except the exact CLI version and availability wording in two embedded
reference pages. Runtime logic, dependencies, release profile and workflow are
unchanged. No full unit/E2E/race or six-target local build was repeated.

Clean candidate revision: `a6b3bc754b34eca565f66befa62499759b2238dd`.
The CGO-disabled release-flags build, configured-version unit and changed
embedded-doc catalog pass. Metadata confirms that revision, vcs.modified=false,
Linux amd64, Go 1.27.2, go-quickjs v0.32.0 / go-intl v0.8.0, and disabled JIT.
Seven native checks pass: v2.20.0 version, arithmetic, key authority/branding /
BufferSource offsets, nine review cases including corrected deriveKey error
precedence, the HMAC usage example, and crypto/global reference entries.
The unchanged jose 6.2.15 SDK also passes main/Worker HS256/384/512 JWT/JWS,
claim/signature rejection and two-way Node interoperability; 46 original SDK
files retain their fingerprints. All commands exit zero with empty runtime
stderr. Explicit unsupported-operation probes remain recorded as gaps.

Candidate: `/var/tmp/noe-v2.20.0-release-el4vn8lo/candidate`, SHA256
`b2526c31f8e803deb8a58ad458a56c04ce10d6eacf1f5605fdfe2246b73858c4`.
The directory retains source continuity, checks, metadata and publication /
installation helpers. Tag a documentation-only successor; CI builds six
assets and SHA256SUMS without repeating local source suites. Verify downloaded
assets, native runtime and direct published Go consumers before backing up and
installing at both authorized paths.


## v2.20.0 publication and installation — 2026-11-08

- Annotated tag `v2.20.0` points to
  `6a2891df95de4fed0d3fdfaa340a820903d38caa`, matching the peeled remote tag
  and CI source. Tag object: `2d20310a9d5ed6bf8544e5e8e28b96c9583079ff`.
  Only preparation/handoff/current Go-guide documentation differs from clean
  candidate `a6b3bc7`; all 312 runtime/dependency/reference paths are identical.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/59)
  succeeded (API run 240, job 261), building the six targets and publishing
  assets/checksums without repeating completed source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.20.0)
  is published, neither draft nor prerelease (Release ID 173). Its body matches
  the tagged English release notes.

All seven assets were downloaded. All six binaries match SHA256SUMS and report
the tag revision, vcs.modified=false, expected OS/architecture, Go 1.27.2,
CGO_ENABLED=0, trimpath, pinned engine/Intl/SQLite dependencies, and disabled JIT.
Linux amd64 SHA256:
`1a0258122e215067b479a2696bd3a445d6e2a938ad4024279de00e2c0dc12f6a`.
Other targets were not executed natively.

The downloaded native asset passes the seven version/arithmetic/key-policy /
branding/BufferSource/review/example/reference checks, including the corrected
deriveKey error precedence. The unmodified jose 6.2.15 fixture passes main and
Worker execution (27 checks each), HS256/384/512 JWT/JWS and claim/signature
rejection, deterministic two-way Node interoperability, and known-gap probes.
All 46 SDK source files retain their fingerprints. Runtime exits are zero
with empty stderr; no login or application-provider request is used.

External modules fetch stdlib@v2.20.0 and agent@v2.20.0 directly, without
replacements or a synthetic proxy. Module verification, stdlib Web Crypto
main/Worker cases and both portable/Go-host agent consumer modes pass. All 17
changed Go/JS/TS paths match the immutable tag in both downloaded module copies.
Engine/Intl versions and disabled-JIT VM files are confirmed.

After publication verification, both vm201 executables were backed up, staged,
and atomically replaced with the verified Linux asset:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.20.0` and match the published SHA256. Installed arithmetic
and both authentication-helper help commands pass; identical-asset Web Crypto
runtime/SDK checks are reused. No real authentication or model call is made.
Previous v2.19.0 copies, each SHA256
`ebead4e5c3b7ae1d9ebcc41b1a3c742566eae6ae8306e5740b5be937b7015d83`,
are retained as `previous-0-noe` and `previous-1-noe` under
`/var/tmp/noe-v2.20.0-install-9cx42on9`, with `installation.json` and per-command
stdout/stderr. The release evidence directory is
`/var/tmp/noe-v2.20.0-release-el4vn8lo`.

Publication and both requested installations are complete. This documentation
follow-up preserves the immutable tag. No required release/install work remains;
other VMs/hosts, running services and noebot placements/restarts are unchanged.

## v2.21.0 preparation — 2026-11-08

The user authorized release and vm201 placement. This release includes the
encoding/User Timing/CustomEvent implementation `a5a52ed` and the UTF-8 decoder /
EventTarget correction `2e7228f`. Both existing executable paths are included;
other hosts, running-service restarts and noebot changes remain excluded.

Reuse implementation evidence at `/var/tmp/noe-web-basics-ivf40e59` and
`/var/tmp/noe-decoder-events-uagwfg5_`: all seven affected packages, focused race,
positive/negative declarations, reference catalog, lint/vet, actual CLI examples,
legacy installation without a Loop, and checkout/standalone-artifact Go consumers
pass. The parent reviewed the decoder. A bounded independent listener review
found a private-abort early-check defect; it was fixed and independently checked
within that review. No full standards audit is claimed.

All 306 selected runtime/dependency/reference paths match verified implementation
`2e7228f` except the exact CLI version and availability wording in the embedded
global reference. Runtime logic, dependencies, release profile and workflow are
unchanged. No full unit/E2E/race or local six-target build was repeated.

Clean candidate: `c68073657e908702c75724909c39019ca7cd39cd`.
The CGO-disabled release-flags build, configured-version unit and changed
reference catalog pass. Metadata reports that revision, vcs.modified=false,
Linux amd64, Go 1.27.2, pinned go-quickjs v0.32.0 / go-intl v0.8.0, trimpath and
disabled JIT. Ten native checks pass: version, arithmetic, UTF-8/listener comparison,
primary listener contract, fatal queue/detached/metadata decoder cases, primary
and common User Timing/CustomEvent cases, the example, and listener/timing
reference entries. All exit zero with empty runtime stderr.

Candidate: `/var/tmp/noe-v2.21.0-release-1lwzess2/candidate`, SHA256
`21d47ad5cd62aecac34aeeac58ce609f0fa7cdafbfb1f989a7c0c752208a91e7`.
The directory retains source continuity, metadata, native checks and publication /
installation helpers. The release notes and current consumer guides are updated.
Tag this documentation-only successor; CI builds six assets and SHA256SUMS
without repeating source suites. Verify publication, downloaded assets, native
runtime and direct published Go consumers before backing up and atomically
installing at both authorized vm201 paths.

## v2.21.0 publication and installation — 2026-11-08

- Annotated tag `v2.21.0` points to
  `904f3e770ae1e780601e503bd09127642a33d2a3`, matching the peeled remote tag
  and CI source. Tag object: `502b9d9568448e60ef22150a9f8c79138ff7d027`.
  Only preparation/handoff documentation differs from clean candidate `c680736`;
  application code and dependencies remain identical.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/60)
  succeeded (API run 241, job 262), building six targets and publishing binaries /
  SHA256SUMS without repeating completed implementation suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.21.0)
  is published, neither draft nor prerelease (Release ID 174). Its body matches
  the tagged English notes, including behavior compatibility and supported limits.

All seven assets were downloaded. Each binary matches SHA256SUMS, the immutable
revision, vcs.modified=false, its target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, pinned engine/Intl/SQLite dependencies and disabled JIT. Native Linux
amd64 SHA256:
`bcf7441b17c7293278ecc0feb63756c9ace75a09403cffb33b526b3e7563b059`.
The other targets were not executed natively.

The downloaded native asset passes all ten release checks: version/arithmetic,
UTF-8 replacement/BOM and listener comparison, primary listener behavior, fatal
stream queue/detached/metadata decoder cases, primary/common User Timing and
CustomEvent cases, the actual example, and listener/timing reference entries.
Runtime exits are zero with empty stderr. Primary assertions retain documented
Deno differences. Unchanged implementation units/race/types and earlier Web
Crypto/SDK evidence are reused; no full suites or SDK dependency preparation
were repeated for release.

External modules fetch stdlib@v2.21.0 and agent@v2.21.0 directly without local
replacements or a synthetic proxy. All 11 consumer checks pass, including module
verification, main/Worker Web API basics and corrected decoder/listener cases,
portable/Go-host agent modes, engine/Intl versions and disabled-JIT VM files.
All 23 changed Go/JS/TS paths match the immutable tag in both downloaded modules;
nested-module exclusions are checked explicitly.

After publication verification, both vm201 executables were backed up, staged,
and atomically replaced with the verified Linux amd64 asset:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.21.0` and match the published SHA256. Installed arithmetic
and both authentication-helper help commands pass; runtime behavior checks are
reused for the identical downloaded/installed asset. No real authentication or
model-provider call was used.

Previous v2.20.0 copies, each SHA256
`1a0258122e215067b479a2696bd3a445d6e2a938ad4024279de00e2c0dc12f6a`,
are retained as `previous-0-noe` and `previous-1-noe` under
`/var/tmp/noe-v2.21.0-install-b1p37kdd`, with `installation.json` and per-command
stdout/stderr. Full release evidence remains at
`/var/tmp/noe-v2.21.0-release-1lwzess2`.

Publication and both requested installations are complete. This documentation
follow-up preserves the immutable tag. No required release/installation work
remains. Other VMs/hosts, running services and noebot were not changed.

## v2.22.0 preparation — 2026-11-08

The user authorized release and installation, followed by local URL/URLSearchParams
normalization and encoding work. This release includes `edb5e73` (abort interfaces /
text streams) and `f1ad07a` (compression contracts / URLPattern inputs). Both vm201
executables are included; other hosts, services and noebot remain outside scope.

Reuse implementation evidence at `/var/tmp/noe-abort-text-streams-o4yke3sm` and
`/var/tmp/noe-compression-pattern-4xda37jx`: all seven affected packages, focused
race, declarations/catalog/lint/vet, CLI primary/common/examples and checkout /
standalone-module main/Worker consumers pass. Bounded abort, URLPattern and
compression reviews found issues that were fixed and checked in one fix-only
follow-up each. The parent reviewed text-stream internals. No full audit is claimed.

All 649 selected runtime/dependency/reference paths match `f1ad07a` except the CLI
version. Dependencies, runtime logic, release profile and workflow are unchanged.
No full unit/E2E/race, SDK dependency preparation or local six-target build was
repeated. Go consumer publication readiness was verified during implementation.

Clean candidate: `a8cef553ba6c7030037959b9f0f50ea29b6ed210`.
The CGO-disabled release-flags build and configured-version unit pass. Build info
reports that revision, vcs.modified=false, Linux amd64, Go 1.27.2, trimpath and the
pinned engine/Intl dependencies. Twelve native checks pass: version/arithmetic,
primary abort and URLPattern contracts, common abort/text-stream behavior,
three-format DataView round trips and invalid-write outcomes, both new examples,
and abort/pattern/compression references. Runtime stderr is empty.

Candidate: `/var/tmp/noe-v2.22.0-release-2azd2wrn/candidate`, SHA256
`f864414b2c04804cdc5405823f01b9993c68a2bc9092b8218ae028e8e9f72a81`.
Tag a documentation-only successor. CI builds six binaries and SHA256SUMS;
verify publication, downloaded assets, native behavior and direct published Go
consumers before backing up and atomically installing both authorized paths.

## v2.22.0 publication and installation — 2026-11-08

- Annotated tag `v2.22.0` points to `a8e05457064b455c1e21b5e89a630ce9660ada63`,
  matching the peeled remote tag and CI source. Tag object:
  `e923678cf6a1a8b84defe4d375317696edc821d8`. Only preparation/handoff documentation
  differs from clean candidate `a8cef55`; all 649 selected source paths match.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/61)
  succeeded (API run 242, job 263), building six targets and publishing binaries /
  SHA256SUMS without repeating implementation source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.22.0) is
  published, neither draft nor prerelease (ID 175), with the tagged English notes.

All seven assets were downloaded. All six binaries match checksums, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, pinned engine/Intl/SQLite dependencies and disabled JIT. Native Linux
amd64 SHA256: `ebc985ca2c554c5ac01a578eec98cdc4bc794320d723ecd7173fa0bdb2f2c6ae`.
Other targets were not executed natively.

The downloaded native asset passes the twelve preparation runtime checks,
including primary abort and URLPattern contracts, compression invalid-write and
shared-buffer outcomes, DataView round trips and both new examples. Runtime
stderr is empty. Earlier units/race/types/SDK evidence is reused where unchanged.

Direct stdlib@v2.22.0 and agent@v2.22.0 consumers fetch without replacements or a
synthetic proxy. Module verification, main/Worker cancellation/text-stream /
compression/route helpers, portable/Go-host agent modes and pinned engine/Intl /
disabled-JIT checks pass. Changed Go/JS/TS paths match the immutable tag in both
downloaded modules; nested-module exclusions are checked.

After publication verification, both vm201 executables were backed up and replaced
atomically with the verified native asset:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.22.0` and match the published SHA256. Installed arithmetic and
both authentication-helper help commands pass; behavior checks are reused for the
identical asset. No real login or model-provider request was used.

Previous v2.21.0 copies (SHA256
`bcf7441b17c7293278ecc0feb63756c9ace75a09403cffb33b526b3e7563b059`) are retained at
`/var/tmp/noe-v2.22.0-install-6j35fb5e`, with `installation.json` and per-command
stdout/stderr. Release evidence: `/var/tmp/noe-v2.22.0-release-2azd2wrn`.
Publication and installation are complete. Other hosts, running services and
noebot were not changed. Subsequent URL/URLSearchParams work is local and is not
included in this immutable release.

## v2.23.0 preparation — 2026-11-08

The user authorized release and both vm201 installations. This release includes
`99f7f4b` (URL/query normalization and encoding) and `68d9437` (Request URL/method).
Other hosts, running services and noebot remain outside scope.

Reuse implementation evidence at `/var/tmp/noe-url-encoding-87ffe6i1` and
`/var/tmp/noe-request-inputs-u_xbfrv4`: all seven affected packages, focused race,
types/catalog/lint/vet, actual CLI primary/common/example checks and checkout /
standalone-module main/Worker consumers pass. The unchanged prepared MCP SDK
loopback fixture passes initialize/list and three parallel Unicode echo calls.
Bounded URL/query review findings were fixed and checked in one fix-only review;
the separate Request review found no required findings and independently verified
both installer orders, incoming metadata/body ownership and private factory cleanup.

All 654 selected runtime/dependency/reference paths match `68d9437` except the CLI
version. Dependencies, runtime logic, release profile and workflow are unchanged.
No full unit/E2E/race, SDK dependency preparation or local six-target build was
repeated. Publication readiness was verified during implementation.

Clean candidate: `7f44127e85a495ad5c84272921550e13e1da0d02`.
The CGO-disabled release-flags build and configured-version unit pass. Metadata
reports that revision, vcs.modified=false, Linux amd64, Go 1.27.2, trimpath and
the pinned engine/Intl dependencies. Thirteen native checks pass: version /
arithmetic, primary/common URL and Request contracts, both examples, native
Request/HTTP transport, three reference entries and the prepared MCP SDK fixture.
Runtime stderr is empty; SDK bundle/lock/source fingerprints remain unchanged.

Candidate: `/var/tmp/noe-v2.23.0-release-rzascld6/candidate`, SHA256
`19c80ef55414bd3e614d1231a7bf759d1dda8fbd8b7cb518c1f4b0c6ea75ce3c`.
Tag a documentation-only successor. CI builds six binaries and SHA256SUMS without
repeating source suites. Verify publication, downloaded assets/native behavior and
direct published Go consumers before backing up and atomically installing both
authorized paths.

## v2.23.0 publication and installation — 2026-11-08

- Annotated tag `v2.23.0` points to `a2efaa4de9ffd0368c323a5da8a7802e75ccc9c8`,
  matching the peeled remote tag and CI source. Tag object:
  `16af6cc9e9428de469d73a9e18160dcd3924c7af`. Only preparation/handoff documents
  differ from clean candidate `7f44127`; all 654 selected source paths match.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/62)
  succeeded (API 243, job 264), building six targets and publishing binaries /
  SHA256SUMS without repeating implementation suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.23.0) is
  published, neither draft nor prerelease (ID 176), with the tagged English notes.

All seven assets were downloaded. All six binaries match checksums, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, pinned engine/Intl/SQLite dependencies and disabled JIT. Native Linux
amd64 SHA256: `7b7ff1dffbe40b35339e3f999b7a247442f4e91384104d211b6e226ed7cc4cd9`.
Other targets were not executed natively.

The downloaded native asset passes thirteen release checks: version/arithmetic,
primary/common URL and Request contracts, both examples, private Request metadata
through native HTTP transport, three reference entries and prepared MCP SDK
initialize/list/parallel Unicode echo. SDK bundle/lock/source fingerprints are
unchanged. Runtime stderr is empty. Unchanged implementation units/race/types and
independent-review evidence are reused.

Direct stdlib@v2.23.0 and agent@v2.23.0 consumers fetch without replacements or a
synthetic proxy. All eleven checks pass, including module verification, main/Worker
URL/query/Request cases, portable/Go-host agent modes and pinned engine/Intl /
disabled-JIT files. Changed Go/JS/TS paths match the immutable tag in both downloaded
module copies; nested-module exclusions are verified.

After publication verification, the previous binaries were retained and the verified
native asset was staged and atomically installed at both authorized vm201 paths:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.23.0` and match the published SHA256. Installed arithmetic and
both authentication-helper help commands pass; runtime verification is reused for
the identical asset. No real login, model/provider request or external SDK service
was used.

Previous v2.22.0 copies, SHA256
`ebc985ca2c554c5ac01a578eec98cdc4bc794320d723ecd7173fa0bdb2f2c6ae`, are retained at
`/var/tmp/noe-v2.23.0-install-rdk00efo`, with `installation.json` and command logs.
Release evidence: `/var/tmp/noe-v2.23.0-release-rzascld6`.

Publication and both installations are complete. No required release/install work
remains. Other VMs/hosts, running services and noebot were not changed. This record
does not move the immutable release tag.

## v2.24.0 preparation — 2026-11-08

The user authorized push, release and both vm201 installations. This release
includes `66c5703` (Headers/Response), `efa3f82` (Body consumption/ownership),
`48659fe` (tee lifecycle), `f280741` (clone byte isolation) and `6ca7ec2`
(multipart boundaries/text values). Other hosts, running services and noebot
remain outside scope.

Reuse implementation evidence at `/var/tmp/noe-headers-response-j6pkokoa`,
`/var/tmp/noe-body-consumption-mxrejb5s`, `/var/tmp/noe-stream-tee-1rb7gg8o`,
`/var/tmp/noe-body-clone-bytes-xp2univ6` and `/var/tmp/noe-multipart-e_ykurvl`.
Affected-package tests, focused race, declaration/catalog/lint/vet, native HTTP /
Worker transfer, examples and checkout/standalone-module main/Worker consumers
pass. Required findings from four bounded independent reviews were fixed and
verified. Multipart additionally passes Deno and Go MIME interoperability.
Prepared MCP SDK and Exa fixtures passed without real provider calls.

All 888 selected source/dependency paths match `6ca7ec2` except the CLI default
version. Runtime logic, dependencies, profile and workflow are unchanged. SDK
bundle/lock/source fingerprints match the prior evidence. No full unit/E2E/race,
SDK dependency preparation or local six-target build was repeated.

Clean candidate: `c4f94f4253aacba805a4d6ad5a2c1320f5f6751c`.
The CGO-disabled release-flags build and configured-version unit pass. Metadata
reports that revision, vcs.modified=false, Linux amd64, Go 1.27.2 and trimpath.
Eighteen native checks pass: version/arithmetic, six affected contracts, five
examples, Worker transfer, native HTTP cloning and three embedded reference
entries. Runtime stderr is empty.

Candidate: `/var/tmp/noe-v2.24.0-release-n29lthrc/candidate`, SHA256
`3ff9a02016dd20ccae76710e670a6458743f47c47c8870f3639eb1a4e1357ba5`.
Tag a documentation-only successor. CI builds six binaries and SHA256SUMS without
repeating source suites. Verify publication, all downloaded assets/native checks
and direct published Go consumers before backing up and atomically installing
both authorized paths. Release evidence: `/var/tmp/noe-v2.24.0-release-n29lthrc`.

## v2.24.0 publication and installation — 2026-11-08

- Annotated tag `v2.24.0` points to `0ab4e4eb678e3d8614a7adae5e2bcadf7e63a2c1`,
  matching the peeled remote tag and CI source. Tag object:
  `dba177eae65fdb3eafa8f78122c12581350e8006`. Only this preparation record differs
  from clean candidate `c4f94f4`; all 888 selected source/dependency paths match.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/63)
  succeeded (API 244, job 265), building six targets and publishing binaries /
  SHA256SUMS without repeating implementation suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.24.0) is
  published, neither draft nor prerelease (ID 177), with the tagged English notes.

All seven assets were downloaded. All six binaries match checksums, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, pinned engine/Intl/SQLite dependencies and disabled JIT. Native Linux
amd64 SHA256: `8027239c183ac11cc83236b3a08b3d4a9b8bae265ac4ea149209ab7831c5fc70`.
Other target binaries were not executed natively.

The downloaded native asset passes eighteen release checks: version/arithmetic,
Headers/Response/Body/tee/clone/multipart contracts, five examples, Worker buffer
transfer, native HTTP cloning and three reference entries. Runtime stderr is
empty. Unchanged implementation tests, focused race, types, review and SDK evidence
are reused; no dependency refresh or real provider request occurred.

Direct stdlib@v2.24.0 and agent@v2.24.0 consumers fetch without replacements or a
synthetic proxy. All eleven checks pass, including module verification, main/Worker
cases for the five slices, portable/Go-host agent modes and pinned engine/Intl /
disabled-JIT files. Changed Go/JS/TS paths match the immutable tag in both downloaded
module copies; nested-module exclusions are verified.

After publication verification, previous binaries were retained and the verified
native asset was staged and atomically installed at both authorized vm201 paths:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.24.0` and match the published SHA256. Installed arithmetic and
both authentication-helper help commands pass; runtime verification is reused for
the identical asset. No real login or external model/SDK service was used.

Previous v2.23.0 copies, SHA256
`7b7ff1dffbe40b35339e3f999b7a247442f4e91384104d211b6e226ed7cc4cd9`, are retained at
`/var/tmp/noe-v2.24.0-install-78clp24q`, with `installation.json` and command logs.
Release evidence: `/var/tmp/noe-v2.24.0-release-n29lthrc`.

Publication and both installations are complete. No required release/install work
remains. Other VMs/hosts, running services and noebot were not changed. This record
does not move the immutable release tag.

## v2.25.0 preparation — 2026-11-09

The user explicitly authorized commit, release and both local binary replacements.
Implementation commit `c29d466` selects go-quickjs v0.37.1 / go-intl v0.9.0 with
JIT disabled, adopts upstream standards behavior and corrects Web Crypto's
resizable BufferSource conversion. The [release notes](v2.25.0.md) and
[integration record](../development/go-quickjs-v0.37.1-upgrade.md) describe the
behavior changes and migration. Other hosts, services and noebot are excluded.

Reuse implementation evidence at `/var/tmp/noe-quickjs-v0371-4cwggjqx`:
unit/E2E checks with scoped correction reruns, affected race, main/Worker/realm
regressions, production interruption, standalone stdlib/agent consumers,
unmodified jose/Node interoperability and six disabled-JIT compilation targets.
All 864 selected source/dependency/reference paths match that evidence except
the CLI default version. No full source suite, race run, SDK preparation or
local six-target build was repeated for release preparation.

Clean candidate: `f0b94b727a4d93cd8ed2ab370336c741d03fe70e`.
The CGO-disabled release-flags build and configured-version unit pass.
Metadata reports this revision, vcs.modified=false, Linux amd64, Go 1.27.2,
trimpath, the official new engine/Intl versions and no quickjs_jit tag.
Nine native checks pass: version/arithmetic, 13 engine/binding cases in each
of main and Worker, node:vm timeout/reuse, long-turn deadline/termination,
two updated reference entries and both authentication-helper help commands.
No live provider call occurs.

Candidate: `/var/tmp/noe-v2.25.0-release-t7y1gqoz/candidate`, SHA256
`78c4cd77831219e454140a2c1407997dedcda3daa3a2855fa88007253f72c60e`.
Tag this documentation-only successor. CI builds six binaries and SHA256SUMS
without repeating source checks. Verify publication, downloaded asset hashes /
metadata, affected native behavior and direct published Go consumers before
retaining and atomically replacing both authorized executable paths.
Release evidence: `/var/tmp/noe-v2.25.0-release-t7y1gqoz`.

## v2.25.0 publication and installation — 2026-11-09

- Annotated tag `v2.25.0` points to `f3ce20bce50e32b237698d66ec316f5caeaff1a2`,
  matching the peeled remote tag and CI source. Tag object:
  `e8279e708bf5644fa5df5a8b034382d6316a4bb1`. Only this preparation record differs
  from clean candidate `f0b94b7`; all 864 selected source/dependency/reference
  paths match except the already verified CLI version relative to implementation.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/64)
  succeeded (API 245, job 266), building six targets and publishing binaries /
  SHA256SUMS without repeating source suites.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.25.0) is
  published, neither draft nor prerelease (ID 178), with the tagged English notes.

All seven assets were downloaded. All six binaries match checksums, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, official go-quickjs v0.37.1 and checksum, go-intl v0.9.0, pinned
SQLite dependencies and disabled JIT. Native Linux amd64 SHA256:
`cb97cb017892b3cd29d87b3208c8a425b61eae559b4bd7eab3171a9003975bee`.
Other target binaries were not executed natively.

The downloaded native asset passes nine release checks: version/arithmetic,
13 engine/binding cases in each of main and Worker, node:vm timeout/reuse,
long-turn deadline/Worker termination, two updated reference entries and both
helper help commands. Unchanged implementation unit/E2E/race/SDK evidence is
reused. No dependency refresh, live login or real provider request occurred.

Direct stdlib@v2.25.0 and agent@v2.25.0 consumers fetch without replacements or
a synthetic proxy. All eleven checks pass, including module verification,
main/Workers, portable/Go-host agent modes, new engine/Intl selection and disabled
JIT. All eight changed Go/JS/TS/dependency paths match the immutable tag in each
downloaded module; nested-module exclusions are verified.

After publication verification, previous binaries were retained and the verified
native asset was staged and atomically installed at both authorized vm201 paths:

- `/home/agent/.local/bin/noe` (PATH resolves here).
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.25.0` and match the published SHA256. Installed arithmetic
and both authentication-helper help commands pass; native runtime verification
is reused for the identical installed asset. No running process was restarted.

Previous v2.24.0 copies, SHA256
`8027239c183ac11cc83236b3a08b3d4a9b8bae265ac4ea149209ab7831c5fc70`, are retained
at `/var/tmp/noe-v2.25.0-install-lqrqy7g4`, with `installation.json` and logs.
Release evidence: `/var/tmp/noe-v2.25.0-release-t7y1gqoz`.

Publication and both installations are complete. No required release/install
work remains. Other VMs/hosts, running services and noebot were not changed.
This publication record does not move the immutable release tag.


## v2.26.0 preparation — 2026-11-10

The user authorized commit, release and both local executable replacements.
Implementation `33f5c39` updates OpenAI Go SDK to v3.98.0 and OpenRouter Go SDK
to v0.9.116, and removes the discarded Chat JSON encoding from Responses
request validation. Public/wire contracts remain unchanged. The
[release notes](v2.26.0.md) and
[implementation record](../development/agentlib-sdk-request-optimization.md)
include scope and measured request-construction improvements. WebSocket
continuation remains a deferred improvement idea.

Implementation evidence at `/var/tmp/noe-sdk-request-a5qnx1o2` is reused:
provider tests (182 tests/subtests), other agent/public/bridge/executor packages
(299), focused CLI E2E, vet, module verification, checkout and independent
module-artifact consumers, and five alternating benchmark pairs. Six changed
source/dependency paths match their recorded hashes. Only the CLI default
version changes after the implementation commit; no full source/E2E/race suite,
long-wait check, or local six-target build is repeated.

Clean native candidate: `8a918e37a213fa25f996940f441c1b19f5a70392`. The CGO-free release-flags build and
configured-version unit pass. Build metadata reports vcs.modified=false,
Linux amd64, Go 1.27.2, trimpath, both new SDK versions, go-quickjs v0.37.1 /
go-intl v0.9.0 and disabled JIT. Seven native checks pass: version, arithmetic,
both authentication-helper help commands and local HTTP/SSE tool cycles for
OpenAI Responses/custom tools, OpenRouter Responses/function tools, and
OpenRouter Chat. The cycles retain session identity, tool outputs and opaque
reasoning through two requests each. No live provider request occurs.

Candidate SHA256: `b27d87e054570ae11d23bc5ccf196894eecae2c11cdfd5ded324f161c69fbfd6`.
Tag a documentation-only successor. CI builds and publishes the six binaries
and SHA256SUMS without repeating source checks. Verify the downloaded assets,
native behavior and direct published Go consumers before retaining and
atomically installing the native asset at both authorized paths.
Evidence: `/var/tmp/noe-v2.26.0-release-9c__k3in`.


## v2.26.0 publication and installation — 2026-11-10

- Annotated tag `v2.26.0` points to `72cc4c5e3659d60109d6b9fd99420bca1cb73710`,
  matching the peeled remote tag and CI source. Tag object:
  `b0eb35fcb63df021c5b34143af96fa37b6d9338c`. The successor to clean candidate `8a918e3`
  changes only preparation documentation; implementation source/dependencies match.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/65) succeeded
  (API 246, job 267), building six targets and publishing binaries and
  SHA256SUMS without repeating implementation tests.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.26.0) is published,
  neither draft nor prerelease (ID 179), with the tagged English notes.

All seven assets were downloaded. All six binaries match SHA256SUMS, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, OpenAI SDK v3.98.0, OpenRouter SDK v0.9.116, go-quickjs v0.37.1 /
go-intl v0.9.0, pinned native dependencies and disabled JIT. Native Linux amd64
SHA256: `da420d03a5f77942e0c40488c5aa535ee182f1e8a6f276c11e41ab1c26126e6c`. Other targets were not executed natively.

The downloaded native asset passes seven release checks: version, arithmetic,
both authentication-helper help commands and local SDK tool cycles through
OpenAI Responses/custom tools, OpenRouter Responses/function tools and
OpenRouter Chat. The six loopback model requests retain session identity,
tool outputs and opaque reasoning. No live provider request occurs.

Direct stdlib@v2.26.0 and agent@v2.26.0 consumers fetch without replacements or
a synthetic proxy. All eleven checks pass, including module verification,
portable/Go-host execution and selection of the two new SDK versions. All seven
changed Go/dependency paths match the immutable tag in both downloaded modules;
nested-module exclusions and disabled JIT are verified. Unchanged implementation
checks and benchmark results are reused.

After publication verification, the previous executables were retained and the
verified native asset was staged and atomically installed at both vm201 paths:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.26.0` and match the published SHA256. Installed hash, version
and PATH checks pass. The identical asset's published runtime verification is
reused rather than repeating it after installation.

Previous v2.25.0 copies, SHA256 `cb97cb017892b3cd29d87b3208c8a425b61eae559b4bd7eab3171a9003975bee`,
are retained at `/var/tmp/noe-v2.26.0-install-n26nwhi2`, with `installation.json`.
Release evidence: `/var/tmp/noe-v2.26.0-release-9c__k3in`.

Publication and both installations are complete. No required release/install
work remains. The WebSocket continuation memo remains deferred. Other hosts,
running services and noebot were not changed. This record does not move the
immutable release tag.

## v2.26.1 preparation, publication and installation — 2026-11-15

The user requested releasing the small built-in JavaScript instruction change.
The standing release instruction also authorizes both local installations.
JavaScript is now the agent's primary programming language for task logic,
data processing and automation. The guidance is embedded in `facts.md`, applies
to CLI and Go-hosted agents, and remains with `--no-inst`. Other-language choices
remain available for explicit requests, project requirements or concrete task
benefits. The initial external-file addition was removed.

Six successful implementation tests across `agent`, `internal/runtime` and
`internal/cli` are reused after matching the tested source; only the CLI version
changes afterward. The configured-version unit and clean CGO-disabled native
release-flags build pass. Candidate revision:
`47710b9e074f93ef4f6587be165ef4e248bcd9f4`, vcs.modified=false.
Public APIs, execution logic, dependencies and distribution definitions are
unchanged. No full unit/E2E/race suite, long-wait check, dependency refresh or
local six-target build was repeated.

- Annotated tag `v2.26.1` points to `47710b9e074f93ef4f6587be165ef4e248bcd9f4`;
  tag object `aef338d3fbea314b23d73ba3004ceb4564501d97`. Remote refs match.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/66)
  succeeded (API 247, job 268), building six binaries and SHA256SUMS without
  repeating source checks.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.26.1)
  is published, neither draft nor prerelease (ID 180), with the tagged English notes.

All seven assets were downloaded. All six binaries match checksums, the tag
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath and the unchanged pinned dependencies, with JIT disabled. Native Linux
amd64 SHA256:
`8de83a852914d96893920066e47bd24249ca3029fa7f2a9871a8ebda779168aa`.
Other target binaries were not executed natively.

Both candidate and downloaded native assets pass four targeted checks: version,
arithmetic, CLI help and a two-request loopback model/tool cycle. The cycle
checks that JavaScript guidance leads the system message with `--no-inst`, is
preserved after `run_js`, and composes with explicit system text. No live
provider request occurred.

An independent Go consumer downloads v2.26.1 directly, without replacements or
a synthetic proxy. The embedded instruction, changed Go files and dependency
files match the immutable tag. A Go-hosted parent/child/queued-task check confirms
the guidance without an external instruction source. Unchanged public-consumer
and dependency evidence from v2.26.0 is reused.

After publication verification, both previous executables were retained and
the verified native asset was staged and atomically installed at:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.26.1` and match the published SHA256. Installed hash, version
and PATH checks pass; runtime verification is reused for the identical asset.
Previous v2.26.0 copies, SHA256
`da420d03a5f77942e0c40488c5aa535ee182f1e8a6f276c11e41ab1c26126e6c`,
are retained at `/var/tmp/noe-v2.26.1-install-iqifpj6p`, with `installation.json`.
Release evidence: `/var/tmp/noe-v2.26.1-release-idjbq1j5`.

Publication and both installations are complete. Other hosts, running services
and noebot were not changed. The publication record does not move the release tag.

## v2.27.0 preparation — 2026-11-17

The user authorized committing and releasing the completed work. Fast-mode
documentation is committed as `0add3b1`; engine and OS implementation as
`60bc1b7`; CLI version and release notes as `c99b9cc`. The
[release notes](v2.27.0.md) cover go-quickjs v0.38.0, disabled JIT, Windows CRLF
for `os.EOL`, and the existing OpenAI Fast configuration and investigation.

The seven implementation source/dependency/reference hashes match the completed
verification at `/var/tmp/noe-quickjs-v0380-kjt3ylch`. Whole-tree unit/E2E, focused
race, vet, module verification, external stdlib/agent consumers and all six
compilation targets are reused. Eight compiler/parser cases reproduce under
v0.37.1 and pass under v0.38.0 in main, Workers, and repeated node:vm Scripts,
matching Node. Windows and macOS were compiled, not run natively.

Only the CLI default version changes after implementation verification; the
configured-version unit passes. No full source/E2E/race suite, long-wait check,
dependency refresh, or local six-target distribution build is repeated.

Release evidence: `/var/tmp/noe-v2.27.0-release-rh8ai7_1`. The clean native
release-flags candidate and publication checks are recorded there. CI builds
and publishes the immutable tag's six binaries and SHA256SUMS without repeating
source suites. Publication verification must precede retaining and atomically
installing the verified native asset at both authorized vm201 executable paths.

## v2.27.0 publication and installation — 2026-11-17

- Annotated tag `v2.27.0` points to `0b2082ae710ca155daa326bdcda410c5d66e5650`,
  matching the peeled remote tag and CI source. Tag object:
  `8972e4a26b5033da4bb858424f11e9472fb17bb1`. The clean native candidate was
  built from this revision with vcs.modified=false.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/67)
  succeeded (API 248, job 269), building six binaries and SHA256SUMS without
  repeating implementation tests.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.27.0)
  is published, neither draft nor prerelease (ID 181), with the tagged English notes.

All seven assets were downloaded. All six binaries match SHA256SUMS, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, official go-quickjs v0.38.0 and its checksum, go-intl v0.9.0, pinned
provider/native dependencies and disabled JIT. Native Linux amd64 SHA256:
`67f729c9e13f38c4c5a6b1f1514f109d0575a10a4b055dbf1eec387955673591`.
Other target binaries were not executed natively; the Windows EOL branch still
needs a native Windows run for runtime confirmation.

The clean candidate and downloaded native asset each pass six checks: version,
arithmetic, CLI help, the captured-loop compiler regression, `os`/`node:os` EOL,
and a two-request loopback agent/tool cycle. The cycle verifies built-in
JavaScript guidance with `--no-inst`, explicit system text and `run_js` output.
No live provider request occurred during release verification.

Direct stdlib@v2.27.0 and agent@v2.27.0 consumers fetch without replacements or
a synthetic proxy. All eleven checks pass, including module integrity,
portable/Go-host execution, v0.38.0 selection and disabled JIT. Eight changed
Go/TS/dependency/embedded-reference files match the immutable tag in each
downloaded module; nested-module exclusions are verified.

The seven implementation-source hashes still match the completed verification
at `/var/tmp/noe-quickjs-v0380-kjt3ylch`; only the CLI default version changes
after implementation. Whole-tree unit/E2E, focused race, vet, module integrity,
external-consumer and six-target compilation evidence is reused. No full source
suite, long-wait check or local six-target distribution build was repeated.

After publication verification, both previous executables were retained and the
verified native asset was staged and atomically installed at:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report `noe v2.27.0` and match the published SHA256. Installed hash, version
and PATH checks pass; runtime verification is reused for the identical asset.
Previous v2.26.1 copies, SHA256
`8de83a852914d96893920066e47bd24249ca3029fa7f2a9871a8ebda779168aa`,
are retained at `/var/tmp/noe-v2.27.0-install-d1tx5vaw`, with `installation.json`.
Release evidence: `/var/tmp/noe-v2.27.0-release-rh8ai7_1`.

Publication and both installations are complete. Other hosts, running services
and noebot were not changed. This record does not move the immutable release tag.

## v2.28.0 preparation — 2026-11-17

The user authorized committing and releasing the completed SQLite iteration
work. Its implementation is `aa79508`; the release also includes the earlier
stream/reasoning corrections in `3334012` and binary-data/context-cache
improvements in `e2c8cfc`. The [release notes](v2.28.0.md) describe the additive
iterator API and the Blob/File/FormData compatibility changes.

The completed SQLite verification source hashes match before release edits.
Only the CLI default version and release documentation change afterward; the
version source is checked against an exact version-only replacement. Earlier
stream/reasoning and binary/context Go/JS/dependency sources also match their
completed evidence. Dependencies and the distribution workflow are unchanged.

Whole-tree unit/E2E, focused race, vet, TypeScript fixtures, JS lint, embedded
API/runtime checks, and separate checkout/artifact consumers are reused. The
last transaction cleanup guard was followed by all SQLite tests under race
detection, API/runtime checks, and both external stdlib consumer forms. Its
deterministic regression fails without the guard and passes 20 consecutive
runs with it. No full source suite, long-wait check, dependency refresh, or
local six-target distribution build is repeated for this release request.

Implementation evidence: `/var/tmp/noe-sqlite-iterate-u1jr3bxw`,
`/var/tmp/noe-sqlite-cursor-yk8oNw`, `/var/tmp/noe-binary-forms-h0lav1qm`, and
`/var/tmp/noe-iterator-observation-_sp3nse5`. Release evidence:
`/var/tmp/noe-v2.28.0-release-pxlju_92`. The configured-version unit, clean
native release-flags candidate, targeted CLI/runtime checks, direct published
Go consumers, and publication verification are recorded there.

CI builds and publishes six binaries and SHA256SUMS from the immutable tag
without repeating implementation tests. Publication verification precedes
retaining and atomically installing the verified native asset at both
authorized vm201 executable paths. No running-service restart or noebot change
is included.

## v2.28.0 publication and installation — 2026-11-17

- Annotated tag v2.28.0 points to `4d72c30ce98e15cc49fd9caee45dd67aceac8143`,
  matching the peeled remote tag and CI source. Tag object:
  `ec2e624b433f0b3c936caeb14d9291ab985442e5`. The clean native candidate uses this revision with
  vcs.modified=false.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/68) succeeded
  (API 249, job 270), building six binaries and SHA256SUMS without repeating
  implementation tests.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.28.0)
  is published, neither draft nor prerelease (ID 182), with the
  exact tagged English notes.

All seven assets were downloaded. The six binaries match SHA256SUMS, the
immutable revision, vcs.modified=false, target OS/architecture, Go 1.27.2,
CGO_ENABLED=0, trimpath, go-quickjs v0.38.0 and its checksum, go-intl v0.9.0,
pinned provider/native dependencies, and disabled JIT. Native Linux amd64
SHA256: `b8ab6ea62380ce24020fd27dc7a8e2873a0b4b67bfa8920152dfc71e5f0c3ad3`.
Other targets were not executed natively.

The clean candidate and published native asset each pass eight targeted
checks: version, arithmetic, help, the captured-loop compiler regression,
os/node:os EOL, SQLite iteration/statement reuse/cancelled-transaction rollback,
Blob/FormData behavior, and a two-request loopback agent/tool cycle. The tool
executes SQLite iteration in run_js and verifies the built-in JavaScript
instructions with --no-inst and explicit system text. No live provider request
occurred.

Direct stdlib@v2.28.0 and agent@v2.28.0 consumers fetch without replacements or
a synthetic proxy. All eleven checks pass, including module integrity,
SQLite iteration and prepared cleanup, portable/Go-host execution, pinned SDK
selection, and disabled JIT. All 32 changed Go/JS/TS source paths match the tag
in both downloaded modules; nested-module exclusions are verified.

Implementation checks are reused from the preparation record after matching
source/dependency hashes. The only post-verification runtime edit is the CLI
default version, checked as an exact version-only replacement and by the
configured-version unit. No full unit/E2E/race suite, long-wait check, dependency
refresh, or local six-target build was repeated for release preparation.

After publication verification, the previous executables were retained and
the verified native asset was staged and atomically installed at:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report noe v2.28.0 and match the published SHA256. Installed hash, version,
and PATH checks pass. Runtime verification is reused for the identical asset.
Previous v2.27.0 copies, SHA256
`67f729c9e13f38c4c5a6b1f1514f109d0575a10a4b055dbf1eec387955673591`,
are retained at `/var/tmp/noe-v2.28.0-install-vr5mw9e7`, with installation.json.
Release evidence: `/var/tmp/noe-v2.28.0-release-pxlju_92`.

Publication and both installations are complete. No required release or
installation work remains. Other hosts, running services, and noebot were not
changed. This record does not move the immutable release tag.

## v2.29.0 preparation — 2026-11-18

The user authorized committing and releasing managed OpenAI Responses
WebSocket continuation, committed as `7209bc4`. The
[release notes](v2.29.0.md) describe managed-run ownership, delta uploads,
recovery, provider transport configuration, and standalone SSE compatibility.

All 918 implementation source/dependency hashes match the final verification
before release edits. The broad unit/E2E, affected race, and vet checks are
reused; their final two-file handshake-status delta was covered by focused
provider/public-agent race checks, provider vet, and repeated external agent
consumers. Checkout/artifact consumers passed all thirteen checks. Prior live
functional checks cover both OpenAI authentication routes; no additional paid
request is needed for release verification.

After implementation, only the CLI default version and release documentation
change. The CLI source is checked as an exact version-only replacement and
its configured-version unit is run. Dependencies and distribution definitions
remain unchanged. No full source suite, long-wait check, dependency refresh,
or local six-target distribution build is repeated.

Release evidence: `/var/tmp/noe-v2.29.0-release-zbxez98h`; implementation evidence:
`/var/tmp/noe-managed-websocket-nc1xtl0n`. A clean release-flags native candidate
and the published native asset are checked against loopback WebSocket/tool
continuation and explicit SSE configuration. Direct published Go consumers,
all six asset checksums/build metadata, immutable tag/CI/release correspondence,
and atomic local installation are recorded after publication.

CI builds six binaries and SHA256SUMS without repeating source checks.
Publication verification precedes retaining and replacing both authorized
local executables. Running-service restarts and noebot changes are separate.

## v2.29.0 publication and installation — 2026-11-18

- Annotated tag v2.29.0 points to `260c60a06f33c82aab779066a22c7402d0fded75`,
  matching the peeled remote tag and CI source. Tag object:
  `9c72eec1e444bcf8458cf90cf2cebdb225587d12`. The clean native candidate has
  the same source revision and vcs.modified=false.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/69)
  succeeded (API 250, job 271), building six binaries and SHA256SUMS without
  repeating implementation checks.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.29.0)
  is published, neither draft nor prerelease (ID 183), with the exact tagged
  English notes.

All seven assets were downloaded. Six binaries match SHA256SUMS, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, go-quickjs v0.38.0 and its checksum, go-intl v0.9.0, pinned
provider/native dependencies, and disabled JIT. Native Linux amd64 SHA256:
`a40bb121452cd6c9062bc1e9198b59b2fca18086c6e45c436ff9a10423796129`.
Other target binaries were not executed natively.

The clean candidate and downloaded native asset each pass six checks: version,
arithmetic, help, managed openai-api WebSocket, managed openai-chatgpt WebSocket,
and openai-api with explicit SSE configuration. Each transport fixture completes
two generations around an actual run_js execution returning 42. WebSocket cases
use one upgrade, no Responses POST, and exactly the new tool output/context
notification in the second input. Custom and function run_js tools, configured
endpoint/header policy, connection cleanup, and the SSE override are exercised.
No paid provider request occurred during release verification.

Direct stdlib@v2.29.0 and agent@v2.29.0 consumers fetch without replacements
or a synthetic proxy. Eleven checks pass, including module integrity,
portable/GoHost execution, managed WebSocket continuation with standalone SSE,
pinned dependencies, and disabled JIT. All 24 changed source/configuration paths
match the immutable tag in both downloaded modules; nested-module exclusions
are preserved.

All 918 final implementation source/dependency hashes matched before release
edits; only the CLI default version changes afterward, verified as an exact
replacement and by its configured-version unit. Broad unit/E2E/race/vet results
are reused with the recorded final two-file handshake delta covered by focused
race/vet and repeated external consumers. No full source suite, long-wait check,
dependency refresh, or local six-target distribution build was repeated.

After publication verification, previous executables were retained and the
verified native asset was staged and atomically installed at:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report noe v2.29.0 and match the published SHA256. Installed hashes,
versions, and PATH checks pass. Runtime verification is reused for the identical
asset. Previous v2.28.0 copies, SHA256
`b8ab6ea62380ce24020fd27dc7a8e2873a0b4b67bfa8920152dfc71e5f0c3ad3`,
are retained at `/var/tmp/noe-v2.29.0-install-n_en9l0e`, with installation.json.
Release evidence: `/var/tmp/noe-v2.29.0-release-zbxez98h`.

Publication and both installations are complete. No required release or
installation work remains. Other hosts, running services, and noebot were not
changed. This record does not move the immutable release tag.


## v2.30.0 preparation — 2026-11-18

The user authorized committing and releasing filesystem streaming and HMAC/JWK,
committed as `f4a1418`. The [release notes](v2.30.0.md) describe bounded copies,
lazy directory iteration and resource lifetime, supported HMAC generation/JWK,
and compatibility limits.

All 927 final implementation source/dependency hashes match before release
edits. The filesystem's 26 affected runtime/fixture paths also match its earlier
whole-tree unit/E2E and stdlib race evidence. The final broad unit/E2E run passed
40 other packages; its only failing package was stdlib because an external
consumer fixture requested a verify-only import of a sign-only generated JWK.
The fixture was corrected and the complete stdlib package passed afterward.
Crypto race, vet, types, lint, embedded references, and ten checkout/artifact
consumer checks pass. Unmodified jose 6.2.15 interoperability covers all four
Node/main/Worker directions, including nine generated peer tokens per direction.
These passing results are reused against their recorded source hashes.

Only the CLI default version changes after implementation verification, checked
as an exact replacement and by its configured-version unit. Dependencies and
distribution definitions are unchanged. No whole-tree suite, long-wait check,
dependency refresh, or local six-target build is repeated for preparation.

Evidence: `/var/tmp/noe-v2.30.0-release-x4woupol`; implementation evidence:
`/var/tmp/noe-fs-streaming-u5ir24u_` and `/var/tmp/noe-hmac-jwk-pfai1v01`.
A clean release-flags native candidate and the published native asset receive
filesystem, HMAC/JWK, embedded-reference and unmodified SDK smoke checks.
CI builds six binaries and SHA256SUMS without repeating implementation tests.
Direct published Go consumers, checksums/build metadata, immutable tag/CI/release
correspondence, and atomic installation at both authorized local executable
paths are recorded after publication verification. Previous executables will be
retained. Running-service restarts and noebot changes are outside this release.


## v2.30.0 publication and installation — 2026-11-18

- Annotated tag v2.30.0 points to `3a132e2817f4fb73f1cc69bedc75a41319b0f872`,
  matching the peeled remote tag and CI source. Tag object:
  `b7b26be6c7e6e1d7e499db310bb60050f81a19c6`. The clean native candidate has
  the same revision and vcs.modified=false.
- [Release workflow](https://forge.harakara.site/littleisland/noe/actions/runs/70) succeeded
  (API 251, job 272), building six binaries and SHA256SUMS without
  repeating implementation tests.
- [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.30.0) is published,
  neither draft nor prerelease (ID 184), with exact tagged English notes.

All seven assets were downloaded. Six binaries match SHA256SUMS, the immutable
revision, vcs.modified=false, target OS/architecture, Go 1.27.2, CGO_ENABLED=0,
trimpath, go-quickjs v0.38.0 and its checksum, go-intl v0.9.0, pinned
provider/native dependencies, and disabled JIT. Native Linux amd64 SHA256:
`0d9f9d51e6901c815d9db0ba7a6927804c2b4131e541551cf0666ad788ea691b`.
Other targets were not executed natively.

The clean candidate and published native asset each pass eleven checks:
version, arithmetic, help, filesystem copy/directory iteration, HMAC/JWK,
five embedded member references, and unmodified jose 6.2.15 interoperability.
Filesystem checks include async/sync copying, same-path/hard-link aliases,
initial-source-error destination preservation, Dirent iteration in batches,
EOF/break cleanup, lazy opening, and exact abort reasons. Crypto checks cover
all four supported hashes, default and explicit bit lengths, raw/JWK exchange,
sign/verify, private imported state, and nonextractability. The SDK exercises
main and Worker runtimes and Node interoperability in all four directions,
with nine generated-key peer tokens per direction. No paid provider request
occurred during release verification.

Direct stdlib@v2.30.0 and agent@v2.30.0 consumers fetch without replacements
or a synthetic proxy. Eleven checks pass, including module integrity,
main/Worker filesystem and HMAC/JWK use, portable/GoHost execution, managed
WebSocket/standalone SSE fixtures, pinned dependencies, and disabled JIT.
All 23 changed source/reference paths match the tag in both downloaded
modules, preserving nested-module exclusions.

All 927 final implementation source/dependency hashes matched before release
edits; only the CLI default version changes afterward, verified as an exact
replacement and by its configured-version unit. Earlier filesystem race and
whole-tree results remain valid for its 26 unchanged paths. Final unit/E2E
results reuse forty passing packages and the corrected full stdlib rerun;
crypto race, vet, types, lint, consumers and SDK results also pass as recorded
above. No whole-tree suite, long-wait check, dependency refresh, or local
six-target build was repeated for release preparation.

After publication verification, previous executables were retained and the
verified native asset was staged and atomically installed at:

- `/home/agent/.local/bin/noe`, which PATH resolves to.
- `/home/agent/projects/noe/noe` (`./noe`).

Both report noe v2.30.0 and match the published SHA256. Installed hashes,
versions, and PATH checks pass. Runtime verification is reused for the identical
asset. Previous v2.29.0 copies, SHA256
`a40bb121452cd6c9062bc1e9198b59b2fca18086c6e45c436ff9a10423796129`,
are retained at `/var/tmp/noe-v2.30.0-install-1ar32utq`, with installation.json.
Release evidence: `/var/tmp/noe-v2.30.0-release-x4woupol`.

Publication and both installations are complete. No required release or
installation work remains. Other hosts, running services, and noebot were not
changed. This documentation follow-up does not move the immutable release tag.

## v2.31.0 preparation — 2026-11-18

This release combines provider retries and measured context from `b06d8b0`,
saved tool output from `1622a8b`, and GPT-6.2 catalog entries from `fa6e8cc`.
See the [release notes](v2.31.0.md).

All 932 source hashes match the catalog verification before the CLI version
update. Only three catalog source paths differ from the saved-output evidence.
The saved-output whole-tree unit/E2E, vet, types, lint, artifact consumers, and
Windows amd64 and macOS arm64 compilation passed. The affected race run had
two CLI timeout failures, both reproduced on the unchanged baseline with the
filesystem-watch startup diagnostic. The final catalog provider/runtime tests
and six-entry native catalog check passed on the combined source.

Implementation evidence is stored at `/var/tmp/noe-agentlib-pi-9y8pf8ac`,
`/var/tmp/noe-tool-output-_zw_eqop`, and `/var/tmp/noe-gpt62-catalog-wje78qht`.
Release verification is recorded at `/var/tmp/noe-v2.31.0-release-o9pmsMq2`.
Dependencies and distribution configuration are unchanged. Forgejo builds the
six distribution binaries and checksums. Published artifacts and direct Go
consumers are checked before installing the native asset.

## v2.31.0 publication and installation — 2026-11-18

- The annotated tag points to `f059c06c577af9e87b1ccb3a003eb0b28020f668`,
  matching the peeled remote tag and the workflow checkout. The tag object is
  `7f75b9b3df37cb3eef212103a9917a4179d54fb6`.
- The [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/71)
  succeeded (API run 252, job 273). It built six binaries and SHA256SUMS.
- The [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.31.0)
  is published (ID 185) with the tagged English notes.

All seven assets were downloaded. All six binaries match the published
checksums, target metadata, clean tagged revision, Go 1.27.2, CGO-free build,
and pinned dependencies. The Linux amd64 candidate and the published native
asset passed nine checks each, including version, evaluation, built-in
references, six catalog entries, saved-stream rereads by a later tool,
retry hints, quota handling, and measured context. Model requests went only
to loopback fixtures. Runtime checks used Linux amd64.

Direct stdlib and agent consumers selected v2.31.0 without a replacement or
synthetic proxy. All eleven checks passed, including module integrity,
portable and GoHost execution, and rooted saved-stream output. The 48
changed source and reference paths matched the tag in each downloaded module.

The verified Linux amd64 asset was atomically installed at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both paths
report noe v2.31.0 and match SHA256
`9e3fe2fd8fa1d20301be2ebab092b51dba3783bb4d7a6e14f00be1efd9e100b2`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.30.0 copies are
retained in `/var/tmp/noe-v2.31.0-install-etu3qblg`. Installed verification
reuses the identical asset's runtime results.

Verification evidence is stored at `/var/tmp/noe-v2.31.0-release-o9pmsMq2`.

## v2.31.1 preparation — 2026-11-18

The timeout fix is committed as `38dc168`. During watcher setup, the original
context error now reaches the CLI so it can report the expiry of its own
`--timeout` with exit code 124. See the [release notes](v2.31.1.md).

Implementation verification passed the complete CLI race suite, filesystem
watch race tests, the CLI timeout E2E tests, and the internal stdlib, jsexec,
runtime, and public stdlib unit suites. The two CLI race failures documented
for v2.31.0 are covered by the passing CLI race suite. The new expired-context
regression failed on the original code. A native candidate returned code 124
for 5 ms and 20 ms deadlines during startup, where the installed v2.31.0
returned code 1.

The release preparation changes the CLI version and documentation.
Dependencies and distribution configuration are unchanged. Verification
evidence is stored at `/var/tmp/noe-v2.31.1-release-l7x7tS9K`.

## v2.31.1 publication and installation — 2026-11-18

- The annotated tag points to `bf7f68d27eed45e49f96bb24c6ce7c4fcf2cbda4`,
  matching the peeled remote tag and workflow checkout. The tag object is
  `26db429f26058828ef1901e992909790e71c4ef9`.
- The [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/72)
  succeeded (API run 253, job 274) and published six binaries and SHA256SUMS.
- The [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.31.1)
  is published (ID 186) with the exact tagged notes.

All seven assets were downloaded. The six binaries match the published
checksums, target metadata, clean tagged revision, Go 1.27.2, CGO-free build,
and pinned dependencies. The native Linux amd64 candidate and published
asset each passed version, arithmetic, and run/eval timeouts during setup
and JavaScript execution. These were native checks on Linux amd64.

Direct stdlib and agent consumers selected v2.31.1 without a local
replacement or synthetic proxy. All eleven checks passed, and the four
changed Go source paths match the tag in each downloaded module.

The verified Linux amd64 asset was atomically installed at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both
report noe v2.31.1 and match SHA256
`30be49588797c661661fc41e1e317532f84b8dbd57353ecadbbf947c0d9b20b2`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.31.0 binaries
are retained under `/var/tmp/noe-v2.31.1-install-ewhdq8jq`.
Installed verification reuses the identical asset's runtime results.

## v2.32.0 preparation — 2026-11-18

The release includes `run_js` deadlines, saved data, and live progress
(`5a8c27a`), runtime and agent reuse (`1afa16e`), stdlib optimizations
(`2b2d7a0`), agent library improvements (`865d6db`), and built-in API
search (`6738675`). See the [release notes](v2.32.0.md).

The combined implementation passed whole-tree unit and E2E tests, vet,
declaration checks, focused race tests, and native API search in the main
runtime and a Worker. The stdlib and agent changes also have targeted race
and compatibility evidence. The implementation manifests match their
committed files. This release preparation changes the CLI version and
documentation. Dependencies and distribution configuration are unchanged.
The version-command test passed. A Linux amd64 candidate built with CGO
disabled reports v2.32.0 and passes the documented API search example and
Worker search.

Implementation evidence is stored at `/var/tmp/noe-api-search-Q8Kp6ers`,
`/var/tmp/noe-agentlib-implementation-KPR0OrEi`, and
`/var/tmp/noe-stdlib-optimization-wapxKbHh`. Release verification evidence
is stored at `/var/tmp/noe-v2.32.0-release-TIv5W9yi`.

## v2.32.0 publication and installation — 2026-11-18

- The annotated tag points to `bcc0b082b2c52521186cf36e70329ab65be79f3b`,
  matching the peeled remote tag and workflow checkout. The tag object is
  `19654a2ec1df1a25a49beede1f2d3f701e062da2`.
- The workflow succeeded (API run 254, job 275) and published six binaries
  and SHA256SUMS. [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/73)
- Release 187 is published with the tagged notes.
  [Forgejo release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.32.0)

All seven assets were downloaded. All six binaries match their checksums,
target metadata, clean tagged revision, Go 1.27.2, CGO-free build settings,
and dependency checksums in the tagged module. The Linux amd64 binary
passed version, evaluation, API search and the partial file read example,
and stdlib checks covering the Worker, live Headers, persisted UTF-16,
FileHandle, and SQLite.

Direct stdlib and agent consumers selected v2.32.0 without a local
replacement or synthetic proxy. All eleven checks passed, including
stdlib API search and portable and GoHost agent execution. The 81 changed
paths in each downloaded module were checked against the tag.

The verified Linux amd64 asset was atomically installed at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
noe v2.32.0 and match SHA256
`3dbeafff02062b88d808731435031d687db196179f0d52fbf50c872b181baf5d`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.31.1 binaries
are retained in `/var/tmp/noe-v2.32.0-install-660ta3xl`. Installed
verification reuses the identical published asset's runtime checks.

## v2.32.1 preparation — 2026-11-23

The release includes managed Responses WebSocket connection-limit recovery
from `3fd2a12`. The regression test returns the provider's HTTP 400 event
after a tool call and verifies a new WebSocket, replay of the current history,
one tool execution, and task completion. It reproduced the original failure
before the fix. The implementation passed
`go test ./agent/... ./internal/agent/... ./internal/cli`.

The release updates the CLI version and documentation. The version-command
test passed. A CGO-free Linux amd64 candidate reports `noe v2.32.1` and
evaluates `6 * 7` to `42`. Dependencies and distribution settings match
v2.32.0. Release verification evidence is retained at `/var/tmp/noe-v2.32.1-release-PVCz4XBM`.

## v2.32.1 publication and installation — 2026-11-23

- The annotated tag points to `349fa1d8335d41e096e629c6c5fb089a8be2fd3d`, matching the
  peeled remote tag and workflow checkout. The tag object is
  `1df2cc326c5bc14bb431b277bcec23c0b669a536`.
- The workflow succeeded (API run 263, job 284) and published six
  binaries and SHA256SUMS. [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/74)
- Release 195 is published with the tagged notes.
  [Forgejo release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.32.1)

All seven assets were downloaded. All six binaries matched their checksums,
target metadata, clean tagged revision, Go 1.27.2, CGO-free build settings,
and dependency checksums in the tagged module. The published Linux amd64
binary reported `noe v2.32.1` and evaluated `6 * 7` to `42`. A direct Go
consumer resolved the published module and passed its GoHost checks. The
changed Go files and dependency manifests matched the tag.

The verified native asset was installed atomically at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
`noe v2.32.1` and match SHA256
`492aed62a8ad6c23c4e5ed4d0a82341ab533f31836c53c44837de8135bb02adf`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.32.0 binaries
are retained in `/var/tmp/noe-v2.32.1-install-mzquax7x`. Installed verification
reuses the published asset's runtime checks.

## v2.32.2 preparation — 2026-11-24

This release includes API contract corrections from `9e28f96` and the
dependency update from `71e8acd`. The release notes summarize the runtime
and provider changes. [Release notes](v2.32.2.md)

The combined source and dependencies passed the default E2E suite, external
Go consumer tests, targeted race checks, and six CGO-free builds. Standard
builds select the engine's JIT-disabled implementation. The optional MCP
SDK E2E passed in a temporary copy with the fixture server's namespace
corrected to `noe:process`. Implementation evidence is under
`/var/tmp/noe-deps-update.knXPmQ`.

Release preparation updates the CLI version and documentation. The version
test and native candidate smoke checks passed. Verification evidence is
under `/var/tmp/noe-v2.32.2-release-cI99bZQK`.

## v2.32.2 publication and installation — 2026-11-24

- The annotated tag points to `cd66dccbbe8b27e5a862d1ea5f0ca370b711626e`.
  The tag object is `c0f28ba65ac4c9a55c7bdd9d872e666fc80049fa`.
- API run 264 and job 285 succeeded.
  [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/75)
- Release 196 published six binaries and `SHA256SUMS`
  with the tagged notes. [Forgejo release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.32.2)

All six binaries matched their checksums, target metadata, tagged revision,
build settings, and dependency checksums. The published Linux amd64 asset
reported `noe v2.32.2` and evaluated the JavaScript parameter-scope smoke to
`42`. The directly resolved Go module matched the tag across
63 changed files. The stdlib portable consumer and both agent consumer
modes passed against that module.

The verified Linux amd64 asset was installed atomically at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
`noe v2.32.2` and match SHA256
`6963ae37ba9ca4c5e49fe0982f9de775ac550460f880addd361b8f300e3be619`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.32.1 binaries are
retained in `/var/tmp/noe-v2.32.2-install-2z8kd8ql`. Installed verification
reuses the published asset's runtime checks.

## v2.33.0 preparation — 2026-11-24

The release includes the named live instruction APIs from `6f985e2`.
The implementation tests checked changes between model steps, ownership,
survival across context trimming, and removal before a queued task.
Targeted race and TypeScript checks passed. The runtime suite was rerun
after synchronizing the public export inventory. The other package and E2E
results were reused. Implementation evidence is under
`/var/tmp/noe-session-instructions.nl5ybI`.

Release preparation updates the version and documentation. The version
test and a native CLI smoke using a loopback provider passed. Release
verification evidence is under `/var/tmp/noe-v2.33.0-release-SwhON7t7`.

## v2.33.0 publication and installation — 2026-11-24

- The annotated tag points to `0409f7dce4f53065821cbac244fd2ae41761bec7`.
  The tag object is `f25f8bcc91cce1caee4d120ea39edfd4fb44c54c`.
- API run 265 and job 286 succeeded.
  [Forgejo workflow](https://forge.harakara.site/littleisland/noe/actions/runs/76)
- Release 197 published six binaries and `SHA256SUMS`
  with the tagged notes. [Forgejo release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.33.0)

All six binaries matched their checksums, target metadata, tagged revision,
build settings, and dependency checksums. The published Linux amd64 asset
reported `noe v2.33.0` and passed a loopback test with two queued tasks on one
instance. The first received the added instruction and the second received
the system prompt after removal. A direct Go consumer verified the new typed
APIs and existing GoHost use. The published module matched the tag across
28 changed files.

The verified Linux amd64 asset was installed atomically at
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
`noe v2.33.0` and match SHA256
`54355b8882717d9b65d56201c1be1bce172cb65cf0aff1fb43e800c8ec6f7549`.
PATH resolves to `/home/agent/.local/bin/noe`. Previous v2.32.2 binaries are
retained in `/var/tmp/noe-v2.33.0-install-h5daf_sq`. Installed verification reuses the published
asset's runtime checks.

## v2.34.0 preparation — 2026-12-02

The release includes the built-in ACP v2 preview client from `0b97a01`,
the JIT-disabled go-quickjs v0.46.0 upgrade from `81dad94`, and the four
dependency updates from `66fde84`. The combined changes passed the Linux
amd64 unit and CLI E2E suites, external stdlib and agent consumer checks,
and CGO-free builds for all six distribution targets. The SQLite check
read a committed row from another NOE process. Implementation results
are under `/var/tmp/noe-deps-check-yn7TYki8`.

The version-command test passed. A Linux amd64 candidate reported
`noe v2.34.0` and used a local ACP fixture to create and resume a session
in separate processes, answer a permission request, and cancel a prompt.
Release evidence is under `/var/tmp/noe-v2.34.0-release-pKYnUJIX`.

## v2.34.0 publication and installation — 2026-12-02

The annotated tag `3af7c19f758a989b4310cb39bc0666e9833dae6c` points to
`8e39329c81a3c8313e5d7dfcfd6bf1cc5c9d60c7`. Forgejo run 266 (job 287) succeeded and
release 201 published the tagged notes, six binaries and `SHA256SUMS`.
[Workflow](https://forge.harakara.site/littleisland/noe/actions/runs/77) · [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.34.0)

All six downloaded binaries matched the published checksums, target OS
and architecture, clean tagged revision, CGO-free build settings, and
dependency checksums. The Linux amd64 asset reported `noe v2.34.0` and
passed the ACP create, resume and cancellation checks with the local adapter.
The directly resolved Go module matched the tag across 28 changed files.
External stdlib and agent consumers passed, including both agent modes.

The Linux amd64 asset was installed atomically at `/home/agent/.local/bin/noe`
and `/home/agent/projects/noe/noe`. Both report `noe v2.34.0` and match
SHA256 `0712988ce035aff6d47fc66bdfee7716ea331e4fea6d01f5276907406147af04`.
PATH resolves to `/home/agent/.local/bin/noe`. Both previous v2.33.0
executables are retained under `/var/tmp/noe-v2.34.0-install-p9_q3n0o`.

## v2.35.0 preparation — 2026-12-17

The release includes per-model `defaultMaxTokens` from `949a195`.
With Go 1.27.2, workspace mode off and the unchanged module pins, tests
passed for the agent, provider, model binding, API docs and public model
packages. Focused runtime, CLI and public agent tests covered generation,
explicit zero, child inheritance and overrides, context reserves and catalog
access. The queued-start invalidation fixture now pauses at provider
validation because managed starts reuse model limits from spawn. All four
invalidation scenarios passed without changing their assertions.

The portable and Go-host agent consumers passed with the checkout and
an independent module artifact. The TypeScript result was reused. The
version test passed. A CGO-free Linux amd64 candidate reported `noe v2.35.0`.
A loopback provider verified both JavaScript generation paths with a model
default, a positive override, explicit zero and no configured limit.
No built-in model or user configuration was changed.

## v2.35.0 publication and installation — 2026-12-17

The annotated tag `b1c305e63c430b04a93420a75b65957f44feb03f` points to
`43dcbeb0b52f09fc3d6b566a6d5fa2d84ab9fdc7`, matching the remote tag and
workflow commit. Forgejo run 267 (job 288) succeeded. Release 204 was
published as the latest stable release with the tagged notes, six binaries
and `SHA256SUMS`.
[Workflow](https://forge.harakara.site/littleisland/noe/actions/runs/78) · [Release](https://forge.harakara.site/littleisland/noe/releases/tag/v2.35.0)

All six downloads matched the published SHA-256 checksums, target OS and
architecture, Go 1.27.2, CGO-free build settings, clean tagged revision and
pinned dependency checksums. The Linux amd64 asset reported `noe v2.35.0`
and passed the loopback output-limit and reserve checks. The Go module
resolved directly at v2.35.0 with go-quickjs v0.46.0 and matched the tag
across all 30 changed files. The external stdlib consumer and both agent
consumer modes passed without a local replacement.

On vm200 the verified asset was installed atomically at each of
`/home/agent/.local/bin/noe` and `/home/agent/projects/noe/noe`. Both report
`noe v2.35.0` and match SHA256
`5a72f136ee082fd714ac588bb8f59a9c40e4bcd5a3ab81a418626dcc964458cd`.
The login shell resolves `noe` to the first path. Its previous v2.34.0 binary
is retained at `/home/agent/.local/share/noe/backups/v2.35.0-f1214c87/noe-v2.34.0`.
The project path had no previous binary. The separate noebot runtime was
not changed or restarted.
