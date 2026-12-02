# noe:acp

### API information

Reference: `noe:acp`. Owner: noestdlib.

Type declarations: `stdlib/types/noestdlib.d.ts` in the matching NOE source distribution.

Availability: `Profile.Modules.Commands` selects this module. The host's command policy applies to the adapter executable and its working directory.

### Exports

`spawn`

### Type exports

`Client`, `SpawnOptions`, `PromptResult`, `SessionUpdate`, `PermissionRequest`, `PermissionOption`

The client speaks ACP v2 over stdio to an external adapter. Configure authentication on the adapter host according to the adapter's documentation. The adapter owns persistent session history. Keep its storage and use the same adapter configuration and workspace when resuming. [ACP v2 overview](https://agentclientprotocol.com/protocol/v2/overview)

## spawn

`spawn(command, args = [], options = {})` returns a `Promise<Client>` after starting one owned adapter process, initializing ACP v2, and creating or resuming a session. Pass an executable name or path and an optional argument array. The client owns the child's stdin and stdout for ACP and inherits stderr.

| Option | Meaning |
| --- | --- |
| `cwd` | Uses the same working directory resolution as `noe:process.spawn` and defaults to the execution's working directory. The adapter process and ACP session receive the same resolved absolute path. |
| `env` | Uses the same environment rules as `noe:process.spawn`. Omit it to inherit the configured command environment. An object replaces that environment, with `null` entries omitted. |
| `sessionId` | A saved, nonempty ID selects `session/resume`. Omit this option to create a session. Resume restores adapter context without requesting history replay. |
| `onUpdate(update, sessionId)` | Optional synchronous callback for `session/update` notifications from the main session or its announced subagents. Receives the raw update object and its session ID. |
| `onPermission(params, signal)` | Optional permission callback. Return an offered `optionId`, or return `null` or `undefined` to cancel the request. The return value may be a Promise. The signal lets the callback stop waiting when the request is cancelled. Without a callback, the client cancels the request. |

~~~js
import {spawn} from "noe:acp";

await using client = await spawn("codex-acp");
const result = await client.prompt("Reply with OK.");
console.log(result.text);
console.log(client.sessionId);
~~~

## Client.sessionId

The opaque ACP session ID. Save it with the adapter and workspace configuration, then pass it in `options.sessionId` to reopen the conversation on another run.

## Client.prompt

`client.prompt(text)` returns `Promise<PromptResult>`. One local prompt may be in flight per client. If the session is already busy, the client waits for it to become idle before submitting the prompt. Completion waits for both prompt acceptance and the session to return to foreground `idle`. Detached background activity can continue after the promise resolves. [ACP prompt lifecycle](https://agentclientprotocol.com/protocol/v2/prompt-lifecycle)

The result contains `messageId` from prompt acceptance, `text` from the main session's agent messages during the foreground interval, and `stopReason` from the idle update (or `null`). If the adapter reports `stopReason: "error"`, the result also carries the error object when supplied. Text chunks accumulate by agent message ID, and a complete message snapshot replaces that message's earlier content. Messages are joined with newlines.

## Client.cancel

`client.cancel()` returns a `Promise<void>` that resolves after writing a `session/cancel` notification. A local prompt waiting to be submitted rejects. Await the outstanding prompt to observe whether it was rejected or reached foreground `idle` with a stop reason.

## Client.close

`client.close()` returns a `Promise<void>`. It requests `session/close` and waits for cleanup of the owned adapter process and pipes, including when the request fails or times out. Use `close()` or `await using` when the instruction finishes so an idle adapter releases the CLI. The adapter's persistent history is needed to reopen a session later.

## Client[Symbol.asyncDispose]

`client[Symbol.asyncDispose]()` delegates to `client.close()`. Use `await using` to close the client at scope exit.
