import { spawn } from "noe:acp";
import { readFileSync } from "noe:fs";

function equal(actual, expected, label) {
  if (JSON.stringify(actual) !== JSON.stringify(expected)) {
    throw new Error(`${label}: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
  }
}

const agent = process.env.NOE_E2E_ACP_AGENT;
const phase = process.env.NOE_E2E_ACP_PHASE;
const sessionId = "acp-fixture-session";
let newSessionId;
const updates = [];
const started = Promise.withResolvers();
const permission = Promise.withResolvers();
const selection = Promise.withResolvers();
const options = {
  cwd: process.cwd(),
  env: { NOE_ACP_FIXTURE: "active" },
  onUpdate(update, updateSessionId) {
    updates.push({ update, sessionId: updateSessionId });
    if (update.sessionUpdate === "agent_message_chunk" && update.content.text === "Working…") {
      started.resolve();
    }
  },
  onPermission(params, signal) {
    permission.resolve({ params, signal });
    return selection.promise;
  },
};

if (phase === "missing") {
  const error = await spawn(agent, [phase], { ...options, sessionId: "absent-session" }).then(
    async (client) => { await client.close(); throw new Error("unknown session was accepted"); },
    (error) => error,
  );
  equal(error.code, -32002, "resume error code");
  equal(error.message.includes("Unknown session"), true, "resume error message");
  equal(error.data, { sessionId: "absent-session" }, "resume error data");
} else {
  const resuming = phase === "resume" || phase === "resume-busy";
  const client = await spawn(agent, [phase], resuming ? { ...options, sessionId: process.env.NOE_E2E_ACP_ID } : options);
  try {
    equal(client.sessionId, sessionId, "session ID");
    switch (phase) {
      case "new": {
        newSessionId = client.sessionId;
        const prompt = client.prompt("Remember this token: 青い猫🐈");
        const { params, signal } = await Promise.race([
          permission.promise,
          prompt.then((outcome) => { throw new Error(`prompt completed before permission: ${JSON.stringify(outcome)}`); }),
        ]);
        equal(params.sessionId, sessionId, "permission session ID");
        equal(params.subject.toolCall.toolCallId, "save-token", "permission tool call");
        equal(signal instanceof AbortSignal && !signal.aborted, true, "active permission signal");
        equal(updates.some(({ update }) => update.sessionUpdate === "tool_call_update" && update.status === "pending"), true, "progress received before permission response");
        selection.resolve(params.options.find(({ kind }) => kind === "allow_once").optionId);

        assertResult(await prompt, "user-new", "記憶した 🐈", "end_turn");
        equal(updates.filter(({ update }) => update.sessionUpdate === "state_update").map(({ update }) => update.state), ["running", "requires_action", "running", "idle"], "foreground states");
        equal(updates.filter(({ update }) => update.sessionUpdate === "tool_call_update").map(({ update }) => [update.toolCallId, update.status]), [["save-token", "pending"], ["save-token", "in_progress"], ["save-token", "completed"]], "tool call progress");
        equal(updates.filter(({ update }) => update.sessionUpdate === "agent_message_chunk").map(({ update }) => update.content.text), ["記憶した ", "🐈"], "streamed UTF-8 chunks");
        break;
      }
      case "resume":
        equal(updates.map(({ update }) => [update.sessionUpdate, update.state, update.stopReason]), [["state_update", "idle", "end_turn"]], "resume state before accepting a prompt");
        assertResult(await client.prompt("What was the token?"), "user-resume", "The token was 青い猫🐈.", "end_turn");
        equal(updates.filter(({ update }) => update.sessionUpdate === "state_update").map(({ update }) => [update.state, update.stopReason]), [
          ["idle", "end_turn"], ["running", undefined], ["idle", "max_tokens"], ["running", undefined], ["idle", "end_turn"],
        ], "resumed foreground intervals");
        equal(updates.filter(({ update }) => update.sessionUpdate === "agent_message").map(({ update }) => update.messageId), ["unsolicited-work", "recalled-token"], "agent updates across foreground intervals");
        break;
      case "resume-busy": {
        equal(updates[0]?.update.state, "running", "resumed busy state");
        const held = client.prompt("This submission should stay local").then(
          (outcome) => { throw new Error(`held prompt was submitted: ${JSON.stringify(outcome)}`); },
          (error) => error,
        );
        const cancelling = client.cancel();
        const successor = client.prompt("What was the token?");
        const [error, , outcome] = await Promise.all([held, cancelling, successor]);
        equal(error.code, -32800, "locally held prompt cancellation");
        assertResult(outcome, "user-resume-busy", "The token was 青い猫🐈.", "end_turn");
        break;
      }
      case "cancel": {
        const prompt = client.prompt("Wait for cancellation");
        await Promise.race([
          started.promise,
          prompt.then((outcome) => { throw new Error(`prompt completed before cancellation: ${JSON.stringify(outcome)}`); }),
        ]);
        await client.cancel();
        assertResult(await prompt, "user-cancel", "Working…", "cancelled");
        break;
      }
      case "failure": {
        const outcome = await client.prompt("Report a foreground error");
        assertResult(outcome, "user-failure", "", "error");
        equal(outcome.error?.code, -32603, "foreground error code");
        equal(outcome.error?.message, "Fixture foreground failed", "foreground error message");
        equal(outcome.error?.data, { phase }, "foreground error data");
        break;
      }
      case "eof": {
        const error = await client.prompt("Exit with an outstanding turn").then(
          (outcome) => { throw new Error(`prompt completed without a terminal update: ${JSON.stringify(outcome)}`); },
          (error) => error,
        );
        equal(error instanceof Error && Boolean(error.message), true, "EOF rejects outstanding prompt");
        break;
      }
      default:
        throw new Error(`unknown fixture phase ${phase}`);
    }
    equal([...new Set(updates.map(({ sessionId }) => sessionId))], [sessionId], "session ID in progress callbacks");
  } finally {
    await client.close();
  }
  if (phase === "new") {
    equal(readFileSync("new.trace", "utf8").endsWith("session/close\nstdin EOF\n"), true, "graceful shutdown before close resolves");
  }
  await client.close();
}

console.log(`${phase} passed`);
if (newSessionId !== undefined) console.log(newSessionId);

function assertResult(outcome, messageId, text, stopReason) {
  equal({ messageId: outcome.messageId, text: outcome.text, stopReason: outcome.stopReason }, { messageId, text, stopReason }, "prompt result");
}
