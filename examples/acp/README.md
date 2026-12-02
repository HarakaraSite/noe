# Resume an ACP conversation

Build NOE from the repository root. Install a release of your adapter that supports the ACP v2 preview and put its executable on `PATH`. Configure authentication on the adapter host. [Codex adapter setup](https://github.com/agentclientprotocol/codex-acp#installation) · [Claude adapter setup](https://github.com/agentclientprotocol/claude-agent-acp#standalone-executables)

```sh
noe_bin="$(mktemp -d)/noe"
CGO_ENABLED=0 go build -o "$noe_bin" ./cmd/noe
workspace="$PWD"  # Or use another existing absolute workspace path.
```

`chat.js` sends one prompt and closes the adapter. It prints the reply on stderr and the session ID on stdout, so a shell or a bot host can capture the ID.

## Codex

```sh
session_id=$("$noe_bin" run examples/acp/chat.js codex-acp "$workspace" \
  'Remember the word alder for my next message. Reply OK.')
"$noe_bin" run examples/acp/chat.js codex-acp "$workspace" \
  'What word did I ask you to remember?' "$session_id"
```

## Claude Code

```sh
session_id=$("$noe_bin" run examples/acp/chat.js claude-agent-acp "$workspace" \
  'Remember the word alder for my next message. Reply OK.')
"$noe_bin" run examples/acp/chat.js claude-agent-acp "$workspace" \
  'What word did I ask you to remember?' "$session_id"
```

A bot can save the adapter command, workspace, and ACP session ID with each conversation and supply them again after a restart. Keep the adapter's persistent history on its host under the same account and storage configuration. A bot that needs permission prompts can pass an `onPermission` callback to present the adapter's options to the user. The example leaves the callback unset, which declines those requests.

Switching between the native CLI and ACP depends on the adapter. Anthropic documents `claude --resume <session-id>` for SDK-created sessions. A report against an earlier Claude adapter describes a CLI-created session reopening with the same ID but missing earlier conversation context. Cross-CLI history continuity was not tested here. [Claude session management](https://code.claude.com/docs/en/sessions) · [Claude adapter issue #1019](https://github.com/agentclientprotocol/claude-agent-acp/issues/1019)

NOE's local test fixture covers the ACP session lifecycle without provider credentials. The official TypeScript SDK v2.12.0 dual-version example also completed a prompt over stdio with NOE. The commands above show upstream adapter entry points. Live authenticated Codex and Claude runs are unverified here. [SDK example](https://github.com/agentclientprotocol/typescript-sdk/blob/v2.12.0/src/examples/dual-version-agent.ts)

See `"$noe_bin" docs noe:acp` for the module reference.
