# `noe:model`

### API information

Public exports: `decide`, `edit_image`, `generate`, `generate_image`, `list_models`.

Reference: `noe:model`. Owner: noeagentlib.

Type declarations: `agent/types/noeagentlib.d.ts` in the matching NOE source distribution. Signatures describe supported APIs, not which bindings this runtime has installed. Detailed member headings below are documentation entries, not an export inventory.

Availability: Requires agent/model.Bind or the model binding installed by an agent client/operation. Model bindings reject Worker installation.

Public-definition source: internal/modelbinding/binding.go. Reading this reference evaluates no target module and makes no provider request.

`noe:model` exposes a model catalog and one-shot chat generation through the
configured model service. It does not start an agent loop. The module is
available only when the host installs a model binding; the embedded catalog
documents the API even in a profile where it is not installed. The binding
also re-exports `decide`, `generate_image`, and `edit_image`; see the `noe:decision` and
`noe:image` reference topics for those operations.

## generate

```js
import { generate } from "noe:model";
```

`generate({provider, model, messages, tools?, cacheKey?, maxTokens?, effort?})`
returns a provider response object with `message`, `finishReason`, and
optional `usage`. `provider` and `model` must be nonempty strings. `messages`
must be a nonempty array of JSON message objects. `tools` is an optional array
of provider-compatible tool definitions. `effort` and `cacheKey` are forwarded
to the selected provider. The response message and usage retain their
provider-compatible JSON shape. Handle provider-specific fields according to
the selected adapter.

`maxTokens` is a nonnegative integer limit for this request. If omitted,
`generate` uses the selected provider and model's `catalog.defaultMaxTokens`.
An explicit `0` bypasses that default. With `0` or no configured limit, the
provider settings apply. `maxOutputTokens` describes model capacity and never
sets the generation limit.

The configured model service receives this request directly. A custom
provider that does not implement the operation returns its unsupported error;
NOE does not silently choose another provider. In a managed agent task, the
call belongs to the task's scope and cancellation and is subject to its shared
group usage limits.

```js
import { generate } from "noe:model";

const response = await generate({
  provider: "openrouter",
  model: "provider/model-id",
  messages: [{role: "user", content: "Say hello in one sentence."}],
  maxTokens: 128,
});
console.log(response.message);
```

## list_models

```js
import { list_models } from "noe:model";
```

`list_models({provider?, kind?} = {}) -> Promise<Model[]>` returns configured
catalog metadata without loading credentials or contacting a provider. `kind`
is `agent`, `decision`, or `image`. Each item contains `provider`, `model`,
`kind`, and any available `description`, `tags`, `capabilities`,
`contextWindow`, `maxOutputTokens`, `defaultMaxTokens`, and `efforts`.
Missing capability data means unknown. The catalog provides selection guidance.
Directly specified models are not limited to listed entries.

```js
import { list_models } from "noe:model";

for (const model of await list_models({kind: "image"})) {
  console.log(model.provider, model.model, model.capabilities);
}
```
