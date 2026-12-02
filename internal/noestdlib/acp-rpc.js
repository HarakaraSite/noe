(class RpcConnection {
  #child;
  #reader;
  #writer;
  #encoder = new TextEncoder();
  #handlers;
  #nextID = 0;
  #pending = new Map();
  #incoming = new Map();
  #closedError;
  #closing;

  constructor(child, handlers) {
    this.#child = child;
    this.#handlers = handlers;
    this.#reader = child.stdout.getReader();
    this.#writer = child.stdin.getWriter();
    child.exited.catch(error => this.#fail(error));
    this.#read().catch(error => this.#fail(error));
  }

  request(method, params) {
    if (this.#closedError) return Promise.reject(this.#closedError);
    const id = ++this.#nextID;
    return new Promise((resolve, reject) => {
      this.#pending.set(id, { resolve, reject });
      this.#send({ id, method, params }).catch(error => {
        this.#pending.delete(id);
        reject(error);
      });
    });
  }

  notify(method, params) {
    return this.#send({ method, params });
  }

  close() {
    return this.#closing ?? this.#end(new Error("ACP connection closed"));
  }

  async #send(message) {
    if (this.#closedError) throw this.#closedError;
    if (typeof message.id === "bigint") {
      message.id = JSON.rawJSON(message.id.toString());
    }
    const bytes = this.#encoder.encode(JSON.stringify({ jsonrpc: "2.0", ...message }) + "\n");
    try {
      // The writable stream runs these writes in enqueue order.
      await this.#writer.write(bytes);
    } catch (error) {
      this.#fail(error);
      throw this.#closedError;
    }
  }

  async #read() {
    const decoder = new TextDecoder("utf-8", { fatal: true });
    const fragments = [];
    try {
      for (;;) {
        const { done, value } = await this.#reader.read();
        if (done) {
          if (this.#closedError) return;
          decoder.decode();
          throw new Error(fragments.length ? "Incomplete ACP frame at EOF" : "ACP agent closed stdout");
        }
        // Drain stdout during shutdown so a final write cannot hold up exit.
        if (this.#closedError) continue;
        const chunk = decoder.decode(value, { stream: true });
        let start = 0;
        while (!this.#closedError && start < chunk.length) {
          const end = chunk.indexOf("\n", start);
          if (end < 0) {
            fragments.push(chunk.slice(start));
            break;
          }
          fragments.push(chunk.slice(start, end));
          const frame = fragments.join("");
          fragments.length = 0;
          await this.#dispatch(frame);
          start = end + 1;
        }
      }
    } finally {
      this.#reader.releaseLock();
    }
  }

  #dispatch(frame) {
    let message;
    const exactIDs = new WeakMap();
    try {
      message = JSON.parse(frame, function (key, value, context) {
        if ((key === "id" || key === "requestId") && Number.isInteger(value) && !Number.isSafeInteger(value)) {
          // ACP accepts int64 IDs. Preserve their wire value without changing payload fields.
          const ids = exactIDs.get(this) ?? {};
          ids[key] = context.source;
          exactIDs.set(this, ids);
        }
        return value;
      });
    } catch (error) {
      this.#replyError(null, -32700, "Parse error");
      throw new Error("Invalid JSON in ACP frame", { cause: error });
    }

    if (message === null || typeof message !== "object" || Array.isArray(message)) {
      this.#replyError(null, -32600, "Invalid request");
      return;
    }

    const hasID = Object.hasOwn(message, "id");
    const id = RpcConnection.#id(message.id, exactIDs.get(message)?.id);
    const hasMethod = Object.hasOwn(message, "method");
    const hasResult = Object.hasOwn(message, "result");
    const hasError = Object.hasOwn(message, "error");
    if (!hasMethod && (hasResult || hasError || this.#pending.has(id))) {
      this.#receiveResponse(message, id, hasResult, hasError);
      return;
    }

    const { method, params } = message;
    if (message.jsonrpc !== "2.0" || typeof method !== "string" || (hasID && id === undefined) || hasResult || hasError) {
      this.#replyError(id ?? null, -32600, "Invalid request");
      return;
    }
    if (params != null && typeof params !== "object") {
      if (hasID) this.#replyError(id, -32602, "Invalid params");
      return;
    }
    if (hasID) {
      if (this.#incoming.has(id)) throw new Error("Agent reused a pending ACP request ID");
      this.#receiveRequest(id, method, params).catch(error => this.#fail(error));
    } else if (method === "$/cancel_request") {
      const requestID = RpcConnection.#id(params?.requestId, exactIDs.get(params)?.requestId);
      this.#incoming.get(requestID)?.abort();
    } else {
      Promise.resolve(this.#handlers.onNotification(method, params)).catch(error => this.#fail(error));
    }
  }

  static #id(value, source) {
    if (typeof value === "string" || Number.isSafeInteger(value)) return value;
    if (!source || Math.abs(value) > 2 ** 63) return undefined;
    // Normalize alternate JSON spellings of an integer for cancellation lookup.
    const [, whole, fractional = "", exponent = "0"] = /^(-?\d+)(?:\.(\d+))?(?:[eE]([+-]?\d+))?$/.exec(source);
    const digits = whole + fractional;
    const end = whole.length + Number(exponent);
    if (/[1-9]/.test(digits.slice(end))) return undefined;
    const id = BigInt(digits.slice(0, end).padEnd(end, "0"));
    if (id < -(1n << 63n) || id >= (1n << 63n)) return undefined;
    return id;
  }

  async #receiveRequest(id, method, params) {
    const controller = new AbortController();
    this.#incoming.set(id, controller);
    let response;
    try {
      const result = await this.#handlers.onRequest(method, params, controller.signal);
      response = { id, result: result ?? null };
    } catch (error) {
      if (Number.isInteger(error?.code) && typeof error.message === "string") {
        response = { id, error: { code: error.code, message: error.message, data: error.data } };
      } else if (controller.signal.aborted) {
        response = { id, error: { code: -32800, message: "Request cancelled" } };
      } else {
        response = { id, error: { code: -32603, message: "Internal error" } };
      }
    } finally {
      this.#incoming.delete(id);
    }
    if (!this.#closedError) await this.#send(response);
  }

  #receiveResponse(message, id, hasResult, hasError) {
    const { error } = message;
    if (message.jsonrpc !== "2.0" || hasResult === hasError || (id === undefined && !(hasError && message.id === null)) ||
        (hasError && (!Number.isInteger(error?.code) || typeof error.message !== "string"))) {
      throw new Error("Invalid ACP response");
    }
    const pending = this.#pending.get(id);
    if (!pending) return;
    this.#pending.delete(id);
    if (hasError) {
      pending.reject(Object.assign(new Error(error.message), { code: error.code, data: error.data }));
    } else {
      pending.resolve(message.result);
    }
  }

  #replyError(id, code, message) {
    this.#send({ id, error: { code, message } }).catch(error => this.#fail(error));
  }

  #fail(error) {
    if (this.#closedError) return;
    this.#end(error instanceof Error ? error : new Error(String(error))).catch(() => {});
    this.#handlers.onFailure(this.#closedError);
  }

  #end(error) {
    this.#closedError = error;
    this.#closing = this.#reap();
    for (const { reject } of this.#pending.values()) reject(error);
    this.#pending.clear();
    for (const controller of this.#incoming.values()) controller.abort(error);
    this.#incoming.clear();
    return this.#closing;
  }

  async #reap() {
    try {
      // Closing stdin queues behind any blocked write. Never wait for it before escalating.
      this.#writer.close().catch(() => {});
      if (!await this.#waitForExit(250)) {
        this.#child.kill("SIGTERM").catch(() => {});
        await this.#waitForExit(250);
      }
    } finally {
      try {
        await this.#child.close();
      } finally {
        this.#writer.releaseLock();
      }
    }
  }

  async #waitForExit(grace) {
    let timer;
    const deadline = new Promise(resolve => { timer = setTimeout(() => resolve(false), grace); });
    try {
      const exited = this.#child.exited.then(() => true, () => true);
      return await Promise.race([exited, deadline]);
    } finally {
      clearTimeout(timer);
    }
  }
})
