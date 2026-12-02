// The supplied spawn is the same execution-owned function exported by noe:process.
((spawnProcess, directoryOf, RpcConnection) => {
  "use strict";

  const validID = value => typeof value === "string" && value.length > 0;
  const cancelled = () => ({ outcome: { outcome: "cancelled" } });

  function textOf(content) {
    return content.filter(block => block?.type === "text").map(block => block.text).join("");
  }

  class Session {
    #rpc;
    #sessionId;
    #children = new Set();
    #early = [];
    #state = "idle";
    #turn;
    #failure;
    #closing;
    #onPermission;
    #onUpdate;

    constructor(child, options) {
      this.#sessionId = options.sessionId;
      this.#onPermission = options.onPermission;
      this.#onUpdate = options.onUpdate;
      this.#rpc = new RpcConnection(child, {
        onRequest: (method, params, signal) => this.#request(method, params, signal),
        onNotification: (method, params) => {
          if (method !== "session/update") return;
          if (this.#sessionId === undefined) this.#early.push(params);
          else return this.#update(params);
        },
        onFailure: error => {
          this.#failure = error;
          this.#turn?.reject(error);
        },
      });
    }

    static async connect(child, options, cwd) {
      let client;
      try {
        client = new Session(child, options);
        await client.#open(cwd);
        return client;
      } catch (error) {
        if (client) await client.#rpc.close();
        else await child.close();
        throw error;
      }
    }

    async #open(cwd) {
      const peer = await this.#rpc.request("initialize", {
        protocolVersion: 2, capabilities: {}, info: { name: "noe-acp", version: "1" },
      });
      if (peer?.protocolVersion !== 2) {
        throw new Error("Expected ACP v2, received protocol version " + peer?.protocolVersion);
      }
      if (!peer.capabilities?.session || typeof peer.capabilities.session !== "object" ||
          Array.isArray(peer.capabilities.session)) {
        throw new Error("ACP agent did not advertise the session capability");
      }
      if (this.#sessionId !== undefined) {
        await this.#rpc.request("session/resume", { sessionId: this.#sessionId, cwd });
        return;
      }
      const result = await this.#rpc.request("session/new", { cwd });
      if (!validID(result?.sessionId)) throw new Error("ACP session/new returned no session ID");
      this.#sessionId = result.sessionId;
      const deliveries = this.#early.map(params => this.#update(params));
      this.#early = [];
      await Promise.all(deliveries);
    }

    get sessionId() { return this.#sessionId; }

    async #request(method, params, signal) {
      if (method !== "session/request_permission") {
        throw Object.assign(new Error("Method not found"), { code: -32601 });
      }
      if (!this.#onPermission || !validID(params?.sessionId) || this.#closing || signal.aborted ||
          (params?.sessionId !== this.#sessionId && !this.#children.has(params?.sessionId))) {
        return cancelled();
      }
      const options = params?.options;
      if (!Array.isArray(options)) throw Object.assign(new Error("Invalid permission options"), { code: -32602 });
      // A peer may cancel while a UI is still waiting for the user's decision.
      let dismiss;
      const dismissed = new Promise(resolve => { dismiss = () => resolve(null); });
      signal.addEventListener("abort", dismiss, { once: true });
      try {
        const id = await Promise.race([dismissed, this.#onPermission(params, signal)]);
        if (id == null || signal.aborted) return cancelled();
        if (!options.some(option => option.optionId === id)) throw new TypeError("Unknown ACP permission option");
        return { outcome: { outcome: "selected", optionId: id } };
      } finally {
        signal.removeEventListener("abort", dismiss);
      }
    }

    #update({ sessionId, update }) {
      const root = sessionId === this.#sessionId;
      if (!root && !this.#children.has(sessionId)) return;
      if (update.sessionUpdate === "subagent_update" && validID(update.sessionId)) {
        this.#children.add(update.sessionId);
      }
      if (root) this.#updateRoot(update);
      return this.#onUpdate?.(update, sessionId);
    }

    #updateRoot(update) {
      const turn = this.#turn;
      if (update.sessionUpdate === "state_update") {
        const previous = this.#state;
        this.#state = update.state;
        if (this.#state === "idle" && previous !== "idle" && turn) {
          if (turn.sent) {
            turn.interval.end = { stopReason: update.stopReason ?? null };
            if (update.stopReason === "error" && update.error) turn.interval.end.error = update.error;
            this.#finish(turn);
            turn.interval = { messages: new Map() };
          } else {
            this.#sendPrompt(turn);
          }
        }
        return;
      }
      if (!turn?.sent) return;
      const id = update.messageId;
      if (update.sessionUpdate === "user_message" || update.sessionUpdate === "user_message_chunk") {
        // Background work can start and finish while our submission is held.
        // Only the interval containing the acknowledged user message is ours.
        if (!turn.insertions.has(id)) turn.insertions.set(id, turn.interval);
      } else if (update.sessionUpdate === "agent_message" || update.sessionUpdate === "agent_message_chunk") {
        if (!validID(id)) throw new Error("ACP agent message has no message ID");
        const messages = turn.interval.messages;
        if (!messages.has(id)) messages.set(id, "");
        if (update.sessionUpdate === "agent_message" && update.content !== undefined) {
          messages.set(id, textOf(update.content ?? []));
        } else if (update.sessionUpdate === "agent_message_chunk" && update.content?.type === "text") {
          messages.set(id, messages.get(id) + update.content.text);
        }
      }
    }

    async prompt(text) {
      if (typeof text !== "string") throw new TypeError("ACP prompt requires text");
      if (this.#closing || this.#failure) throw this.#failure ?? new Error("ACP client is closed");
      if (this.#turn) throw new Error("An ACP prompt is already in progress");
      const { promise, resolve, reject } = Promise.withResolvers();
      const turn = { text, resolve, reject, insertions: new Map(), interval: { messages: new Map() } };
      this.#turn = turn;
      // A resumed session can still be working. Its next idle belongs to the
      // existing work, so submit our prompt only after that boundary.
      if (this.#state === "idle") this.#sendPrompt(turn);
      try {
        return await promise;
      } finally {
        if (this.#turn === turn) this.#turn = undefined;
      }
    }

    #sendPrompt(turn) {
      turn.sent = true;
      this.#rpc.request("session/prompt", {
        sessionId: this.#sessionId, prompt: [{ type: "text", text: turn.text }],
      }).then(result => {
        if (!validID(result?.messageId)) throw new Error("ACP session/prompt returned no message ID");
        turn.messageId = result.messageId;
        this.#finish(turn);
      }).catch(turn.reject);
    }

    #finish(turn) {
      const interval = turn.insertions.get(turn.messageId);
      if (interval?.end) {
        const text = [...interval.messages.values()].filter(Boolean).join("\n");
        turn.resolve({ messageId: turn.messageId, text, ...interval.end });
      }
    }

    async cancel() {
      if (this.#closing || this.#failure) throw this.#failure ?? new Error("ACP client is closed");
      if (this.#turn && !this.#turn.sent) {
        this.#turn.reject(Object.assign(new Error("ACP prompt cancelled before submission"), { code: -32800 }));
        this.#turn = undefined;
      }
      await this.#rpc.notify("session/cancel", { sessionId: this.#sessionId });
    }

    close() {
      return this.#closing ??= this.#close();
    }

    async #close() {
      this.#turn?.reject(new Error("ACP client closed"));
      this.#turn = undefined;
      let timer;
      try {
        if (!this.#failure) {
          // A peer that stops reading or answering cannot hold owned children open.
          await Promise.race([
            this.#rpc.request("session/close", { sessionId: this.#sessionId }),
            new Promise((_, reject) => {
              timer = setTimeout(() => reject(new Error("ACP session/close timed out")), 5000);
            }),
          ]);
        }
      } catch (error) {
        // An absent or already closed session meets the requested end state.
        if (error.code !== -32002) throw error;
      } finally {
        if (timer !== undefined) clearTimeout(timer);
        await this.#rpc.close();
      }
    }

    [Symbol.asyncDispose]() { return this.close(); }
  }

  return async function spawn(command, args = [], options = {}) {
    if (!options || typeof options !== "object" || Array.isArray(options)) {
      throw new TypeError("ACP options must be an object");
    }
    const { cwd, env, sessionId, onUpdate, onPermission } = options;
    if (sessionId !== undefined && !validID(sessionId)) throw new TypeError("Expected a nonempty ACP session ID");
    for (const callback of [onUpdate, onPermission]) {
      if (callback !== undefined && typeof callback !== "function") throw new TypeError("Expected an ACP callback");
    }
    const child = await spawnProcess(command, args, { cwd, env, stdin: "pipe", stdout: "pipe", stderr: "inherit" });
    return Session.connect(child, { sessionId, onUpdate, onPermission }, directoryOf(child));
  };
})
