import {spawn} from "noe:acp";
import {process} from "noe:process";

const [command, cwd, prompt, sessionId, ...extra] = process.argv.slice(2);
if (!command || !cwd || !prompt || extra.length) {
  throw new Error("Usage: noe run examples/acp/chat.js ADAPTER ABSOLUTE_WORKSPACE PROMPT [SESSION_ID]");
}

await using client = await spawn(command, [], {cwd, sessionId});
console.log(client.sessionId);
const result = await client.prompt(prompt);
if (result.text) console.error(result.text);
if (result.stopReason === "error") throw new Error(result.error?.message ?? "The adapter reported an error");
if (result.stopReason && result.stopReason !== "end_turn") console.error(result.stopReason);
