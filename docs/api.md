# NOE APIリファレンス

[READMEへ戻る](../README.md) · [agent起動ガイド](agents.md) · [実行例](../examples/README.md)

バイナリと同じ版の英文API契約は`noe docs [topic [member]]`で参照できます。JS・Worker・agentの`run_js`でも`noe:docs`から同じ本文を取得します（[内蔵docsの使い方](reference.md)）。このガイドはCLI・設定・APIの利用手順を説明します。

NOEは固定したgo-quickjs v0.29.0をJavaScriptエンジンに使い、go-quickjs v0.27.0のstdlibを原型とするNOE管理の標準ライブラリを有効にします。通常ビルドでは実験的JITを有効にしません。Web APIとNode形式APIを利用できます。各APIはNOEが管理する実装に従い、Node.js全体との互換性を保証するものではありません。

NOE-specific entry points include CLI commands, NOE modules, and host APIs. `noe:sockets`, `noe:signals`, `noe:http`, and `noe:docs` are available in Workers. `noe:process` exposes independently selected command functions, host standard I/O Web Streams, and the named `process` metadata/control object. Its default is a namespace of the selected named exports; global `process` remains the metadata/control object. Filesystem access is provided by `noe:fs`. Agent, model, decision, image, authentication, and saved-event modules are available only in the main runtime when selected by the host. See [process migration](development/stdlib-noe-process.md), [migration from the old API](#旧apiからの移行), and the [migration implementation record](archive/increment-12.md).

v2.3.0以降のrun_js返却data・診断・明示importへの移行は[実行結果と診断](execution-results.md)を参照してください。

## 利用できる機能と権限

Web APIs include URL, Fetch, Request/Response/Headers, Web Streams, timers, WebSocket, Worker, and crypto. Remaining Node-style modules include `assert`, `buffer`, `dns`, `events`, `os`, `path`, `timers`, `timers/promises`, `url`, `util`, `vm`, `worker_threads`, and `zlib`. Cryptography is available through Web Crypto and `crypto`. Host processes and files use `noe:process` and `noe:fs`; HTTP listeners and WebSocket host helpers use `noe:http`. Consult the bundled docs and NOE-maintained `internal/stdlib` for supported contracts and differences.

NOEは次のホスト機能をスクリプトに渡します。

- ローカルのファイルシステム全体の読み書き
- 起動時のプロセス環境変数、標準入力・標準出力・標準エラー、プロセス終了
- 実OSの情報
- DNS問い合わせと任意の宛先へのHTTP・WebSocket通信
- 任意のコマンド実行
- HTTPサーバーの待受
- Workersとメッセージング

Workers receive the same host-selected standard-library capabilities. NOE modules `noe:sockets`, `noe:signals`, `noe:http`, and `noe:docs` are available in Workers; `noe:agent`, `noe:decision`, `noe:image`, and `noe:auth` are not. When Stdio is selected, `noe:process` exports byte streams and Worker stdin reaches immediate EOF while output uses the host destinations. The command capability exposes the NOE-specific `spawn` export from `noe:process`. File handles are exposed through `noe:fs`. NOE is not a sandbox: scripts run with the operating-system permissions of the process that started NOE.

原型であるgo-quickjs v0.27.0のWorker数は既定で同時64個ですが、NOEは`Workers.Max: -1`を指定し、従来どおりWorker数の上限を設けません。これはJavaScriptのWorkerの設定で、agentの委譲数とは別です。

The standard loader supports explicit local imports and exact or slash-prefix bare import-map names, with referrer scopes. Local and HTTP JSON, text, and bytes imports use `with {type: "json"}` (or type `"text"` / `"bytes"`); dynamic imports use `{with: {type: "json"}}`. Filenames have no suffix restriction, and a plain import still executes JavaScript. Built-in bare names and `node:` aliases retain their meanings. There is no npm/package.json discovery, extension completion, CommonJS loading, TypeScript conversion, or QuickJS `std` module. CLI HTTP/HTTPS loading preserves response-body bytes, accepts arbitrary Content-Type metadata, and delegates interpretation to the engine. Go hosts opt in through a loader provider. Text retains a leading BOM, and BOM-prefixed JSON fails the current engine parser. Relative imports use the importing module's location; virtual eval/run_js entries use cwd. The immutable import map is inherited by Workers and agents. See [modules and import maps](import-map.md), [URL imports](url-import.md), and [Go embedding](go-embedding.md).

## CLI

| コマンド | 動作 |
| --- | --- |
| `noe run [options] <file> [args...]` | ファイルを実行。引数は`process.argv.slice(2)`で取得 |
| `noe eval [options] <code>` | コードを実行。`process.argv.slice(2)`は空配列 |
| `noe observe --follow <log>` | 保存中のagentイベントを人間向けに表示 |
| `noe agents [--full]` | 実行中のagentとcurrent run IDを一覧表示。`--full`で完全ID |
| `noe steer <run-id> <instruction>` | 実行中taskへ追加指示 |
| `noe queue <agent-id> <instruction>` | keepAlive instanceへ次のtaskを予約 |
| `noe interrupt --run <id>` / `--agent <id>` | taskを取消し、またはinstanceを停止 |
| `noe --help` | usageを表示。引数なしでも同じ |
| `noe --version` | versionを表示 |

`run`・`eval`の`--import-map path`、`--observe`、`--events[=path|-]`はソースより前に指定します。`--`でオプション解析を終えます。`.js`・`.mjs`はES modulesとして、Promise・`async/await`・top-level awaitを利用できます。import解決は[import map](import-map.md)、ログの出力先は[イベントガイド](events.md)を参照してください。

### 実行時間の上限

`run`・`eval`は省略時にCLI独自の期限を設けません。必要ならソースより前に`--timeout`を指定します。

```sh
./noe run --timeout 5s examples/basics/hello.js
./noe eval --timeout=500ms 'await new Promise(resolve => setTimeout(resolve, 60000))'
# 終了コード124、stderrへ時間切れの診断
```

`500ms`・`5s`・`1m`など正のGo durationを指定します。空・不正・0・負数・重複指定はusage errorです。時間の計測はentry source読込み後から始まり、runtime初期化、JS評価、非同期I/O、待機、サーバー待受と後続処理を含みます。対応するstdioとcommandは実行contextに従って取消します。local import等の通常OS file操作を途中で強制停止する保証はありません。中断前の出力やファイル変更は残ります。

### 終了コードと診断

| run/evalの終了コード | 意味 |
| --- | --- |
| `0` | 成功 |
| `1` | 実行失敗、未処理のPromise rejection、SIGINTによる中断 |
| `2` | CLI引数の誤り |
| `124` | 実行時間切れ |

`process.exit(code)`で指定したコードでも終了できます。エラーはエンジンが提供する位置とstackを表示します。解決する処理が残っていない未完了のtop-level awaitも実行失敗として診断します。

## 自律agent（OpenRouter）

OpenAIのSol・LunaはResponsesを使います。[OpenAIガイド](openai.md)にChatGPTサインイン・APIキー・認証ヘルパーの手順があります。

`list_models({provider?, kind?})`は、認証や外部API要求なしで内蔵デフォルトと外部上書きを統合した候補一覧を返します。詳細とJevでの選択例は[モデルカタログ](model-catalog.md)を参照してください。

`noe:agent`は`run_agent`・`spawn_agent`・`observe_agent`・`queue_agent`・`wait_task`・`wait_tasks`・`read_task_result`・`steer_agent`・`set_agent_instruction`・`remove_agent_instruction`・`cancel_task`・`stop_agent`・`list_models`を公開します。互換aliasはなく、`createAgent()`と`agent.run()`は利用できません。通常のJavaScriptからは必要な関数をimportします。ルートagentでは`provider`・`model`・`effort`を明示します。組込みproviderは`openrouter`・`opencode-go`・`openai-chatgpt`・`openai-api`で、外部設定で互換providerを追加できます。接続先・パラメータ・モデル別のAPI形式は[provider設定](providers.md)を参照してください。

```js
import { run_agent } from "noe:agent";

const snapshot = await run_agent({
  provider: "openrouter",
  model: "deepseek/deepseek-v4.1-flash",
  effort: "auto",
  name: "summary",
  system: "日本語で簡潔に回答してください。",
  maxTokens: 1024,
  maxSteps: 6,
  cacheKey: "noe-summary-v1",
}, "README.mdを読んで要点を3点にまとめてください。");

if (snapshot.lastResult?.state === "completed") {
  console.log(snapshot.lastResult.answer);
}
```

`run_agent(config, instruction?, options?)`はagent instanceが停止し、後始末を終えてからsnapshotを返します。起動APIに`wait` optionはありません。既定の`keepAlive:false`では1タスクで停止します。通常のタスク失敗はrejectではなく、`state:"stopped"`・`reason:"task_failed"`と`lastResult.state:"failed"`で返ります。入力や起動受付に失敗した場合はPromiseがrejectします。監督基盤の致命的な失敗は`state:"failed"`と理由をsnapshotへ記録します。

`spawn_agent(config, instruction?, options?)`は起動と初期タスクの受領後に`{agentId, commandId?}`を返します。`commandId`は初期タスクを指定した場合に付き、idle起動では省略されます。最初のモデル応答やタスク完了は待ちません。`observe_agent({agentId})`はlive snapshotを直ちに返します。待受instanceへ追加の仕事を渡す場合は、`keepAlive:true`で起動して`queue_agent`を呼びます。

```js
import { spawn_agent, queue_agent, wait_task } from "noe:agent";

const worker = await spawn_agent({
  provider: "openrouter",
  model: "deepseek/deepseek-v4.1-flash",
  effort: "auto",
  name: "worker",
}, "README.mdの要点をまとめてください。", { keepAlive: true });

const queued = await queue_agent({
  agentId: worker.agentId,
  instruction: "README.ja.mdも読み、違いを簡潔にまとめてください。",
});

const result = await wait_task({
  agentId: worker.agentId,
  commandId: queued.commandId,
});
console.log(result);
```

`queue_agent({agentId, instruction, commandId?})`は受領後に`{commandId, status}`を返します。タスクはFIFOで処理され、新しいrun IDを持ちますが、同じkeepAlive instanceに確定済みの会話を引き継ぎます。過去のuser・assistant・tool往復と最終回答のうち、context trimming後も残っている内容が続きます。実行開始時に新しい指示を時系列どおりuser messageとして追加し、元のtask指示・適用済みsteerと同様に以後の切り捨てから保護します。既に切り捨てた履歴は戻りません。trim回数と直近のtrim情報もinstance内で続きます。`starting`・`running`・`idle`の`keepAlive` instanceで受け付けます。終了済みinstanceや`keepAlive:false`のinstanceは受け付けません。同じ`commandId`と同じ指示の再送は再実行せず現在statusを返し、異なる指示での再利用はエラーになります。既定では`commandId`が自動発行されます。

`wait_task({agentId, commandId})`は初期タスクまたはqueueで受領された特定のタスクが終わるまで待ち、`{runId, commandId, state, answer, error?, errorDetails?, hookFailures?}`を返します。`state`は`completed`・`failed`・`cancelled`です。失敗・取消しも結果としてresolveし、不正・不明・所有範囲外のIDはrejectします。開始前に取り消されたタスクでは`runId`と`answer`が空です。steerの`commandId`は指定できません。

`wait_task`とlive `observe_agent`は`includeAnswer`を指定でき、既定は`true`です。`false`なら`answer`（observeでは`lastResult.answer`）を省略し、代わりに`answerBytes`としてUTF-8のbyte数を返します。状態・ID・error・`hookFailures`等は受け取れ、保存された原文は変わりません。

親agentが委譲した子を待つ場合は、`wait_tasks({tasks: [{agentId, commandId}, ...], includeAnswer?})`を推奨します。集合の全完了なら`reason:"completed"`、呼出しscopeのowner runへ未適用steerがあれば`reason:"steer"`で集合全体を返します。`completed:[{agentId,outcome}]`と`pending:[{agentId,commandId}]`は入力順で、ownerがあれば`runId`も返します。task集合は非空・pair重複なしで、全対象に既存の所有確認を行います。owner runのない通常のClientでは全完了だけを待ちます。

`reason:"steer"`では待機RPCだけが終了し、子も親も取り消しません。指示は既存の履歴checkpoint・steer適用を経て親モデルへ届きます。**結果をexport/returnしてrun_jsを終了し、同じtool内で即座に待ち直さないでください。** 次のモデル判断が必要な対処を選びます。完了とsteerを同時に観測した場合はsteer理由を優先し、完了結果も保持します。`includeAnswer:false`は各outcomeのanswerを省略しanswerBytesを返します。request/ownerの取消しはrejectで区別し、旧`wait_task`の完了専用契約は変えません。ポーリングや一定間隔のモデル要求は不要です。他の任意JS/無期限toolの強制中断ではありません。

```js
// Wait for the whole delegated task set, then return control to the parent.
import { wait_tasks } from "noe:agent";
export default await wait_tasks({tasks, includeAnswer: false});
```

`tasks`にはspawn/queueの受領で得たagentId/commandIdの組をまとめます。steerの後に再待機する場合は、次のtoolでpendingのIDを使います。

`read_task_result({agentId, commandId, offset?, maxBytes?})`は完了済みタスクの原文を範囲取得し、`{runId, commandId, state, text, offset, nextOffset, totalBytes, eof}`を返します。`offset`は既定0のUTF-8 byte位置で、文字境界かつ原文末尾までの非負safe integer、`maxBytes`は既定4096の正のsafe integerです。続きは`nextOffset`から取得します。文字の途中で切らず、指定byte数に一文字も収まらない場合だけ、その一文字を返すため最大3bytes超えます。末尾では空文字と`eof:true`です。未完了ならrejectするので先に`wait_task`で待ちます。所有範囲・結果保持期間は`wait_task`と同じで、追加モデル呼出しや自動要約・原文の切り捨ては行いません。

```js
const meta = await wait_task({agentId, commandId, includeAnswer: false});
const part = await read_task_result({agentId, commandId, maxBytes: 4096});
console.log(meta, part.text);
```

子への指示では結論・変更箇所・判断の根拠・未解決事項を短く返し、詳細ログは保存先を示す形にできます。自動要約のためのagentは起動しません。

instanceがidle・停止になるまで待つ必要はなく、後続タスクの実行中でも指定した結果が返ります。結果は所有元の実行scope内でNOEホストの生存中、instance停止後も保持され、複数箇所・後からの待機で同じ結果を受け取れます。所有者の終了後も通常の所有権の規則に従い、NOE終了後の永続化はしません。ポーリング・追加モデル呼出し・待機専用のobserve/JSONLイベントは発生しません。待機だけの取消しは対象タスクを取り消しません。所有者の終了・取消しによる通常の回収は継続します。

### 設定

各instanceの最初の実行開始時に、共通設定とworkspaceの`instructions/*.md`をファイル名順で読み込みます。
Instructions are appended in this order: built-in JavaScript guidance and runtime/API facts, common files, workspace files, then explicit `system`. JavaScript is the agent's primary programming language; other behavioral preferences are external. Queued tasks reuse their instance's snapshot; new instances, including children, load independently.
探索場所・読込み失敗・子やqueueの扱いは[インストラクションガイド](instructions.md)を参照してください。

### hook失敗の保持結果

登録済み4handlerの通常例外・返却値エラーは各hookに局所化し、後続hookと本体を直前の有効値で続行します。特に`beforeTool`のthrowは実行見送りにはなりません。以前の「throwでtaskを止める」契約とは異なります。設定・module読込み等の準備失敗、取消し・既存上限・scope/Host継続不能は別の終了経路です。

`TaskOutcome`の任意`hookFailures`配列は回復した失敗を表し、失敗がなければ省略します。`completed`と両立し、回答や本体エラーを上書きしません。各要素は`{invocationId, hookIndex, module, phase, modelStepId, requestId?, toolCallId?, toolName?, error, notifiedRequestId?}`です。発生元`requestId`と通知先`notifiedRequestId`は別で、通知先の未設定は未送付を意味します。fieldの意味は[hook失敗の通知と保持](hooks.md#モデルへの同送と保持結果)を参照してください。

失敗は次の通常モデル要求の`NOE_CONTEXT_STATUS`へ同送します。モデル前hookの失敗はその要求へ載せますが、最終応答後は通知だけの追加要求を出さず、モデルが読む保証はありません。未送付分もoutcomeに残し、次queue taskへ自動移送しません。`run_agent` / `observe_agent`の`lastResult`、`wait_task`、`wait_tasks`で同じ情報を取得でき、`includeAnswer:false`でも残ります。`read_task_result`は警告を混ぜない回答原文の範囲取得です。JSONL保存は不要です。エラー説明がモデル・保持結果・診断ログに含まれることを踏まえて機密情報を扱ってください。

`hooks`・`contextBudget`・`contextPolicy`・`executionLimits`の契約、4種のhandlerとhook用操作API、
context snapshotは[hook・実行groupガイド](hooks.md)を参照してください。
`hooks:[]`と`contextBudget:null`は子の継承を解除します。`contextPolicy:null`は自動切り捨てを無効化し、子にも継承されます。
`contextBudget.inputTokens`は固定入力込みの総入力目安（正のsafe integer）で、超過だけで停止しません。自動policyが有効なら古い完了blockを切り捨てる発動目安にも使います。`contextPolicy`は省略または`{}`で有効、`retainRatio`は0より大きく1未満（既定0.1）、任意の`responseReserveTokens`は正のsafe integerです。window不明・明示予算なしでは総入力目安を100万tokensとし、モデル容量とは区別します。
`executionLimits`はrootのみ指定でき、省略項目は無制限、0は受付枠0です。
runのsnapshotに`groupId`・`execution`・`context`が加わります。

`config`は`{provider, model, effort, name?, system?, maxTokens?, maxSteps?, cacheKey?, hooks?, contextBudget?, contextPolicy?, executionLimits?}`です。rootで`provider`・`model`・`effort`を省略すると入力エラーです。子agentではprovider・model・effort・hooks・contextBudget・contextPolicyを省略時に起動元から継承します。executionLimitsはrootのみ指定でき、子は同じgroupの残量を共有します。`provider`には組込みまたは外部設定で定義したIDを指定します。`model`と`name`は空でない文字列、`system`と`cacheKey`は文字列、`maxTokens`と`maxSteps`は0以上の整数です。`name`の既定値は`agent`、`system`は空文字、`maxSteps`は0です。`system`と自動読込みinstructionはinstanceの最初のtaskで構成して固定し、同じinstanceのqueue taskではinstruction fileを再読込みしません。新しいinstanceは独自のsystemと会話を持ちます。`instruction`は空でない文字列で、`keepAlive:true`なら省略できます。`options`は独立した第三引数で、受け取る項目は`keepAlive`と`allowDelegation`です。`keepAlive`を`config`へ入れないでください。instructionを省略してoptionsを渡す場合は、第二引数に`undefined`を置きます。たとえば`spawn_agent({name:"worker"}, undefined, {keepAlive:true})`はidleで起動し、queueにtaskが届くまでモデルを呼びません。

`effort`で指定できる値は`"auto"`・`"none"`・`"minimal"`・`"low"`・`"medium"`・`"high"`・`"xhigh"`・`"max"`です。明示的な`"auto"`は推論設定を送らず、provider/modelの既定動作に任せます。他の値はprovider設定の`effortField`（OpenRouterは`reasoning.effort`、OpenCode GoのChatは`reasoning_effort`）へ送り、各タスクで固定します。実際に利用できるエフォートと効果はmodel/providerに従います。NOEはモデル別の対応表による事前拒否や値の自動変更を行わず、APIからエラーが返ればprovider errorとして扱います。[OpenRouterのreasoning仕様](https://openrouter.ai/docs/guides/best-practices/reasoning-tokens)を参照してください。

`maxSteps`はタスクごとのモデル要求回数を制限します。0はNOE側の上限なしです。`maxTokens`はモデル要求ごとの出力上限で、会話全体の累計ではありません。

An explicit `maxTokens` takes priority. A child that omits it inherits an
explicit parent setting, including `0`. When no explicit value applies,
`noe:agent` and the `generate` function in `noe:model` use the selected
model's [`defaultMaxTokens`](model-catalog.md#per-model-output-limits).
An explicit `0` or no configured limit leaves the provider settings in effect.
`maxOutputTokens` describes capacity and can supply a fallback context reserve.

`cacheKey`はOpenRouterの`session_id`として送られ、routingやprompt cacheで使われる値です。未指定（`undefined`を含む）の場合はinstanceの`agentId`を使い、同じinstanceの起動中はqueue taskをまたいでも全モデル要求へ同じセッションIDを送ります。別instance・子・孫はそれぞれ別IDです。taskごとの`runId`は引き続き個別に発行します。明示した`cacheKey`は各taskで再利用されます。`cacheKey: ""`は`session_id`を送らない指定です。queue会話の保持はNOE instanceが行い、cacheKeyは会話を保存・再開せず、キャッシュヒットも保証しません。[OpenRouter session_id仕様](https://openrouter.ai/docs/guides/best-practices/prompt-caching#using-session_id-for-sticky-sessions)を参照してください。

### 戻り値・状態・寿命

`options.allowDelegation`は、そのinstanceがさらに子を起動できるかを所有元が決めるbooleanです。省略時はrootで`true`、子で`false`です。子へ再委譲を許可する場合、親が起動時の第三引数へ`{allowDelegation:true}`を指定します。許可は子へ自動継承せず、次の階層でも個別の明示指定が必要です。Go側の起動受付で起動元の権限を検査するため、許可のない子が自分の起動要求へ`allowDelegation:true`を書いても起動できません。`spawn_agent`・`run_agent`とhookからの起動へ共通に適用し、拒否はその要求をrejectします。group全体は停止せず、拒否したinstanceの起動枠も消費しません。

run snapshotは`{agentId, parentRunId, name, state, reason, keepAlive, currentRunId, queueLength, lastResult}`です。instance stateは`starting`・`idle`・`running`・`stopping`・`stopped`・`failed`です。起動直後やidleでは`currentRunId`が空です。`lastResult`は最後のtaskの`{runId, commandId, state, answer, error?, errorDetails?, hookFailures?}`で、まだtaskを実行していなければ`null`です。

`keepAlive`の既定値は`false`です。`false`なら一つのtaskの後に停止し、instructionは必須です。`true`ならtask完了・失敗後も待受を続け、通常のtask失敗後も次のqueue taskを受け付けます。instructionを省略するとidleから開始します。idle中にモデルは呼び出しません。同じinstanceのqueue taskは確定済み会話とtrim状態を続けますが、各taskのrun ID・`maxSteps`・task単位interrupt scopeは独立し、実行runtimeとhook moduleの状態は新しくなります。`run_agent(config, instruction, {keepAlive:true})`はinstance停止まで戻りません。

rootのrun/evalではJS本文が終わってもnative追跡によって待受が続き、現在の終了方法はCtrl+C・timeoutなどです。親run_jsから起動した子はtool本文の終了後も親runに所有されます。

待受instanceは、その所有者のNOE runに結び付いています。親runの終了・取消し、timeout、Ctrl+Cなどで回収され、NOE終了後も独立して続くdaemonにはなりません。

### Session instructions

`set_agent_instruction({agentId, name, instruction})` adds or replaces a
named system instruction. `remove_agent_instruction({agentId, name})`
removes it. Both return whether the set changed. Use these operations from
the caller that spawned the instance. Each model step uses the current set
at its start. The entries survive trimming and queued tasks for the life of
the instance. See [Agent instructions](instructions.md#updating-a-live-instance).

### 実行中taskへの指示と停止

`steer_agent({runId, instruction, commandId?})`は実行中taskへ追加指示を受領します。同じrunの履歴へ次のモデル判断前にuser messageとして加わります。進行中のモデル要求や`run_js`を中断・書換えしません。runが終了していれば受け付けません。

```js
import { steer_agent } from "noe:agent";

async function addInstructionToActiveTask(runId) {
  const receipt = await steer_agent({
    runId,
    instruction: "結果を箇条書きにまとめてください。",
  });
  console.log(receipt.commandId);
}
```

steerの受領は適用完了を意味しません。`commandId`を省略すると自動発行し、返されたIDでJSONLの`command.accepted`・`command.applied`・`command.cancelled`を追跡します。イベントの`operation`は`steer`です。同じrunで同じ`commandId`・指示を再送すると重複適用せず現在の状態を返し、異なる指示でIDを再利用するとエラーです。モデルが最終回答候補を確定する直前にも受領済みsteerを確認します。確定より先に受け付けた指示は最終回答の前に適用し、確定後の指示は終了済みとして拒否します。別runとして後の仕事を始める`queue_agent`とは使い分けてください。

`cancel_task`と`stop_agent`は停止要求の受付後に戻ります。後始末の完了は`wait_task`やlive snapshotで確認します。

```js
import { cancel_task, stop_agent } from "noe:agent";

await cancel_task({ agentId, commandId }); // spawn/queueで受け取ったtask ID
await stop_agent({ agentId });
```

`cancel_task({agentId, commandId})`は実行中または未開始のtaskを取消します。実行中なら生成JSと所有する子workも回収します。`keepAlive:true`のinstanceと他の予約は残り、次の予約またはidleへ進みます。`stop_agent({agentId})`はidle中も受け付け、instance・実行中task・未実行queue・子instanceを停止します。idle時の最後のtask結果は保持します。JSONLの受付eventは`interrupt.accepted`、`target`は`task`または`agent`です。task取消し後の単発instanceの`reason`は`task_interrupted`、instance停止後は`interrupted`です。

JavaScriptの操作は呼出元の所有scopeで認可されます。別terminalのCLIはNOEが所有する人間用control接続からHost管理APIを呼びます。JSのscopeはGo内に保持し、内部接続tokenは渡しません。

### 別ターミナルからの操作

人間は同じユーザー環境の別ターミナルから稼働中のNOEへ接続できます。

```sh
noe agents
noe steer <run-id> '結果を表形式にしてください'
noe queue <agent-id> '続けてテストしてください'
noe interrupt --run <run-id>
noe interrupt --agent <agent-id>
```

`noe agents`は到達可能なhostのactive instanceとagent ID・current run ID・state・queue件数・nameを表示します。IDはobserveと同じ先頭8文字で、`noe agents --full`ではhost IDを含め完全IDを表示します。終了済みinstanceは一覧に含めません。各操作は受付結果を返し、task完了や回収を待ちません。`steer`には実行中のrun ID、`queue`とinstance停止にはagent IDを使います。IDは完全なIDか、候補が一つに絞れるprefixを使えます。一覧やobserveに表示された短縮IDもそのまま指定できます。曖昧な場合は完全IDと名前の候補を返すので、長いprefixか完全IDで指定し直します。要求後の進行確認には`noe observe`・`--observe`・JSONLを使ってください。

Control接続はローカルで稼働中のNOEに限られ、daemonや再起動後のagent管理には使えません。接続先を共有する必要がある場合は、agentを実行するNOEとCLIで同じ`NOE_AGENT_RUNTIME_DIR`または`XDG_RUNTIME_DIR`を使ってください。新規作成するruntime directoryはmode `0700`、既存directoryのmodeは変更しません。接続情報fileとsecret fileは常にmode `0600`で保護します。`NOE_AGENT_RUNTIME_DIR`に既存directoryを指定してもchmodは行いません。接続探索はcontrol要求に限り2秒で打ち切り、モデル要求のtimeoutは変更しません。

### run_jsからの利用

モデル向けの`run_js`でも必要なagent操作を`noe:agent`から明示importします。暗黙の事前束縛はありません。親が委譲先を待つ際は`wait_tasks`で集合全体を待ち、steer理由ならtoolを終了して親へ判断を返します。`run_js`呼出しごとに同じGoプロセス内で新しいstdlib runtimeが動き、通常のJavaScript変数は呼出し間で保持されません。

Children inherit omitted provider, model, effort and explicit `maxTokens` settings. Each child resolves catalog defaults for its own model. Children do not inherit name, system, maxSteps, cacheKey or history.

捕捉するstdout・stderrは、それぞれ元の出力の先頭32KiBと末尾32KiB、合計64KiBまでを保持します。上限以内の出力は変更しません。超過した場合は途中に`[NOE: output truncated; N bytes omitted]`を挿入し、結果に`stdoutOmittedBytes`・`stderrOmittedBytes`を該当streamについて追加します。UTF-8の切断位置は文字境界へ寄せるため、保持量が数バイト減る場合があります。超過分も読み捨て続けるため、上限到達で子プロセスを停止したり出力pipeを詰まらせたりしません。省略だけで`exitCode`や`reason`は変更しません。managed task runtimeの捕捉出力も同じ制限に従います。

省略分は自動保存しません。完全なログが必要な処理は、実行するJSやコマンド側で既知のファイルへ書き出し、必要な部分だけを読み戻してください。afterToolが受け取る元の結果とJSONLも、この制限後の出力です。hookが独自に生成した置換結果、子プロセス内部のメモリ、通常のトップレベル`run`・`eval`の出力を制限する機能ではありません。

`observe_agent({agentId, includeAnswer?})`はlive状態を返します。保存ログは呼出側が読み、`noe:agent-log.analyze_log`へstring/Uint8Arrayを渡します。戻り値・cursorは[観察ガイド](observe.md)を参照してください。

### 認証と設定

OpenRouter APIキーをテキストファイルへ保存し、`NOE_OPENROUTER_API_KEY_FILE`でパスを指定します。

```sh
NOE_OPENROUTER_API_KEY_FILE=/path/to/openrouter-api-key ./noe run examples/agent/agent-summary.js README.md
```

この変数が空または未設定なら、`$XDG_CONFIG_HOME/noe/credentials/openrouter-api-key`を探します。`XDG_CONFIG_HOME`が未設定なら`~/.config/noe/credentials/openrouter-api-key`を使います。ファイル内容の前後の空白は取り除きます。Go側が最初のモデル要求時にファイルを読みます。moduleのimportや初期taskなしのidle起動では読みません。task付きのrun/spawnは受領後にモデル要求を開始します。キー値はモデル履歴・子接続情報・traceへ含めません。NOEはsandboxではなく、実行するJSは同一ユーザーのOS権限でファイルや環境変数へアクセスできます。

`NOE_OPENROUTER_BASE_URL`はOpenRouter APIのbase URLを上書きし、既定値は`https://openrouter.ai/api/v1`です。`NOE_AGENT_TRACE=1`を指定すると、実行メタデータをJSON Linesで標準エラーへ出力します。

```sh
NOE_AGENT_TRACE=1 NOE_OPENROUTER_API_KEY_FILE=/path/to/openrouter-api-key \
  ./noe run examples/agent/agent-summary.js README.md 2>agent-trace.log
```

traceにはrun ID、親run ID、agent名、model、status、duration（nanoseconds）、返された場合はprompt/completion/total/cached token数とcostを記録します。`js_result`にはtoolの終了コードと理由も含みます。prompt、生成code、toolのstdout/stderr、APIキーは記録しません。標準エラーには通常の診断も含まれる場合があります。

通常の`run`・`eval`では`--timeout`が評価全体を制限できます。省略時はCLI独自の期限はありません。

生成JSは仮想entryとしてメモリから実行します。相対importは実行cwdから解決し、生成ソースのための一時fileやcwdへの書込み権限は不要です。

## 子プロセスと標準I/Oストリーム

The NOE-specific `spawn` export from `noe:process` supports live child-process I/O, exit observation, termination, and cleanup. `noe:process` exposes host stdin/stdout/stderr as Web Streams when Stdio is selected; use the standard `pipeTo` method to connect streams. Both APIs are available to ordinary JavaScript, `run_js`, and Workers when the host selects their capabilities. See the [process and standard I/O guide](process-io.md) for the public contract and examples. `spawn` does not add Node.js EventEmitter or Node streams APIs.

`noe:fs.open` provides `FileHandle.read()`/`write()` for sequential I/O and `readAt()`/`writeAt()` for positional I/O. `noe:sockets` provides TCP/Unix connections and listeners, and `noe:signals` provides an AsyncIterator subscription. See [file handles, sockets, and signals](low-level-io.md) for the current contracts and resource lifecycles.

## 意思決定モデル：`noe:decision`

`import { decide } from "noe:decision"`で、`await decide({provider:"openrouter",model,state,questions})`を呼べます。`state`は文字列・JSON object/array、`questions`は名前付き質問objectです。provider/modelは毎回明示し、結果はproviderの応答JSON全体です。通常JSとagentの`run_js`から利用でき、agent loopは作りません。認証は既存OpenRouter設定を共用し、要求は現在の評価・所有scopeの取消しに従います。使用例、検証・エラー、画像part、観察は[意思決定APIガイド](decision.md)を参照してください。

## 画像の読み込みと生成：`noe:image`

`noe:image`は`read_image(path, {detail?})`と`generate_image({provider, model, prompt, output, parameters?})`を公開します。`read_image`はagentの`run_js` tool call内だけで画像を添付し、通常のトップレベル`run`・`eval`やWorkerでは画像入力できません。`generate_image`は通常JSとagentの`run_js`で利用できます。JavaScriptへ返るのはmetadataで、画像bytesやBase64ではありません。provider/model、対応形式、hook、履歴、エラーの契約は[画像ガイド](agent-images.md)を参照してください。

## 構造化イベントの出力

`run`・`eval`で`--observe`を付けると、stdoutへ人間向けの整形表示を直接出せます。`--events=path`との併用でJSONL保存も行えます。`--events=-`は機械処理用のstdout JSONLとして維持し、同じstdoutを使う`--observe`とは同時指定しません。

人間用CLIの`noe observe`はfileの表示・follow・waitを行います。JSの`observe_agent({agentId})`はlive snapshot、独立した`noe:agent-log.analyze_log`は渡されたJSONLデータの解析を行います。使い方は[観察の入口](observe.md)を参照してください。

`run`・`eval`の`--events`で通常出力とagentの詳細イベントをJSONLへ記録できます。`--events=-`はstdout、`--events=path`はファイルへの追記、`--events`単独は起動時のcwdの`.noe/events/`に`noe-events-日時-ID.jsonl`を新規作成します。自動保存先のディレクトリはなければ作成します。通常出力、thinking・summary、途中の発言、最終回答、`run_js`の先頭コメントと成功・失敗をrun ID付きで読めます。オプションはソースより前へ置きます。形式と逐次出力の範囲は[観察ガイド](events.md)を参照してください。

## 実行環境とファイル

`process.argv`は実行ファイル名、スクリプト名、スクリプト引数の順です。スクリプト引数は`process.argv.slice(2)`で取得できます。`process.env`は起動時の環境変数、`process.cwd()`はカレントディレクトリです。`process.exit(code)`で現在のJavaScript実行を終了し、終了コードを指定できます。task/toolではそのVMを終了します。

When Stdio is selected, `noe:process` exports `stdin` as a byte `ReadableStream`. Read all input as text with `await new Response(stdin).text()`, or use a stream reader for incremental processing. The former synchronous `process.stdin.read()` facade is removed; see the [process and standard I/O guide](process-io.md).

ファイルのPromise APIは`noe:fs`からimportできます。

| API | 動作 |
| --- | --- |
| `readFile(path, "utf8")` | UTF-8テキストを文字列として読む |
| `readFile(path)` | 全バイトをUint8Arrayとして読む |
| `writeFile(path, data)` | 文字列またはバイト列を書き込む |
| `readdir(path, options?)` | Returns names by default, or Dirent objects with `{withFileTypes: true}`. |
| `stat(path)`・`lstat(path)` | Return `FileInfo` with canonical POSIX file-type, permission, and special bits in `mode`, plus `mtime` as a `Date` and `mtimeMs` as epoch milliseconds. Extract permissions with `mode & 0o777`. `stat` follows links; `lstat` describes the link itself. |
| `mkdir(path, options)` | `{ recursive: true }`などの標準オプションを受け付ける |
| `rename(from, to)` | 名前を変更または移動する |
| `rm(path, options)` | `{ recursive: true, force: true }`などの標準オプションを受け付ける |

Filesystem errors across synchronous calls, promises, FileHandles, and Web Streams use symbolic string `code` values such as `ENOENT` and `EEXIST`; `errno`, when present, is the positive platform OS number and varies by platform. Custom codes include `ERR_INVALID_ARG`, `ERR_READ_ONLY`, `ERR_FILE_CLOSED`, and `ERR_IO`.

`readdir(path)` returns names; `readdir(path, {withFileTypes: true})` returns Dirent objects. `stat`はシンボリックリンクの参照先、`lstat`はリンク自身を調べます。パスの解決はファイル操作時のカレントディレクトリが基準です。

```js
import { readFile, writeFile } from "noe:fs";

const inputPath = process.argv[2];
const outputPath = process.argv[3];
const value = JSON.parse(await readFile(inputPath, "utf8"));
value.processed = true;
await writeFile(outputPath, JSON.stringify(value, null, 2) + "\n");
```

## 非同期処理

Promise、`async/await`、top-level awaitを利用できます。タイマーPromiseは次のように使います。

```js
import { setTimeout as sleep } from "timers/promises";

await sleep(1000);
console.log("done");
```

通常の完了では、開始した非同期処理と後続のJavaScriptを待ちます。解決する処理が残っていない未完了のtop-level awaitは、`run`・`eval`で実行失敗になります。実行期限は`--timeout`で設定できます。

## Fetch

Use the standard global `fetch()` for outbound HTTP. `Request`, `Response`, `Headers`, and Web Streams use the shared Web API implementation. Consume each response body once with `text()`, `json()`, `arrayBuffer()`, `bytes()`, or its ReadableStream. HTTP 4xx/5xx responses still resolve; inspect `response.ok`. Host-only listener and WebSocket helpers are explicit imports from `noe:http`, which has no default or `fetch` export.

```js


const response = await fetch("https://example.com/api/data");
if (!response.ok) throw new Error(`HTTP ${response.status}`);
const value = await response.json();
console.log(value);
```

JSONを送信する例です。

```js


const response = await fetch("https://example.com/api/items", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ value: 42 }),
});
console.log(response.status, await response.text());
```

`ReadableStream`を要求bodyに渡すと、`Uint8Array`チャンクを全量収集せず逐次送信できます。bodyは一度だけ使え、途中で応答headersが届くと未完了の送信を止めてResponseを返します。`serve`はheaders受信後、本文EOFを待たずにhandlerへRequestを渡します。GET・HEAD以外では、bodyが既知の空なら`request.body`はnull、本文ありまたは長さ不明ならReadableStreamです。body readerはJavaScriptのpullに応じてbounded readを行い、readがなければNOE bridgeは先読みしません。未知長の空bodyは空のstreamとしてEOFになります。

Incoming request bodies are one-shot; body methods collect the consumed bytes. `ServeOptions.MaxBodyBytes` defaults to 32 MiB (`0`), negative disables the bound, and positive sets a finite cap. Reading beyond the cap rejects with `RangeError` and code `ERR_HTTP_BODY_TOO_LARGE`; exactly the cap succeeds once EOF is established. Uncaught overflow produces 413 before response headers are sent, and `onError` may provide a different Response. Once a response stream has started, a body-read failure aborts that transfer. No Content-Length is rewritten. A caller that deliberately stops reading a prefix does not trigger an implicit drain. Cancel stops input reads while response production may continue, and a Response stream can read the Request until response sending ends. Existing `Expect: 100-continue` and demand-driven stream ordering remain. See `noe docs noe:http serve` for the full receive contract.

Fetch response reads now reject when actual body bytes exceed the configured `FetchOptions.MaxBodyBytes` cap, instead of reporting a successful truncated prefix. Exactly the cap is allowed when the peer reaches EOF; zero selects 32 MiB and negative values disable the cap. A streaming reader may receive the permitted prefix before a later read rejects. Serve applies a separate request-body limit with overflow errors as described below. See the [limit fix](development/stdlib-fetch-body-limit.md).

## HTTPサーバー

`noe:http`の`serve(options, handler)`はWeb Requestを受け取り、Web Responseを返すHTTPサーバーを起動します。`options`では`hostname`と`port`を指定できます。ポートの既定値は0で、OSが空きポートを選びます。返されるサーバーハンドルには`url`、`port`、`hostname`、`close()`があります。サーバーが稼働中は実行を継続します。

```js
import { serve } from "noe:http";

const server = serve({ port: 8080 }, async request => {
  const pathname = new URL(request.url).pathname;
  if (pathname === "/echo" && request.method === "POST") {
    return Response.json(await request.json());
  }
  return new Response("Not Found", { status: 404 });
});
console.log(server.url);
```

Handlers receive Web Requests and return Responses; use `Response.json(value)` for JSON. `serve` and `upgradeWebSocket` are named imports from `noe:http`. Their globals and the old `node:http`/`http` modules have been removed. Standard global `new WebSocket(url, protocols?)` opens a client; use `createWebSocket(url, {protocols, headers})` from `noe:http` for custom handshake headers. It returns the same WebSocket type in CONNECTING state, with the same events and ownership. The standard binary default is now `"blob"`; set `socket.binaryType = "arraybuffer"` explicitly when needed. See the [current HTTP migration](development/stdlib-noe-http.md).

`await server.close()` waits for HTTP listener/handler cleanup without blocking JavaScript. Close stops new handler admission immediately, allows up to five seconds for graceful completion, then forces remaining HTTP connections closed. Repeated calls return the same Promise, resolving to undefined after cleanup. Runtime cancellation and Worker termination retain an independent forced path. A shutdown handler can call `server.close()` and return its response; await completion outside that handler. `await using server = serve(...)` invokes the same close protocol on normal or exceptional scope exit. See the [Serve lifecycle migration](development/stdlib-serve-lifecycle.md).

The global `EventSource` API receives server-sent events over HTTP/HTTPS,
including named events, automatic reconnection, and Last-Event-ID. Close a
subscription with `source.close()`. It is available in Workers and with
`Modules.Fetch` in Go embedding. See the
[EventSource contract](development/stdlib-eventsource.md) and the
[local example](../examples/http/event-source.js).

## SQLite

`noe:sqlite` provides asynchronous open, exec/run/get/all/iterate, prepared statements,
and callback transactions. SQL runs away from the JS event loop; transactions
reserve their connection until commit or rollback. Use `await using` for
database and statement cleanup. Memory databases need no FS capability;
file databases share the selected FS Root, Cwd, and ReadOnly policy.

See the [SQLite API](../internal/apidocs/content/noe-sqlite.md),
[local example](../examples/sqlite/README.md), and
[implementation record](development/stdlib-sqlite.md). This is a NOE-specific
asynchronous API; Node's synchronous `node:sqlite` is not installed.
From v2.28.0, iterate returns a lazy async
iterator directly, fetching bounded row batches for `for await` consumption.
Transaction-local iterators close when the callback ends.

## 旧APIからの移行

v1.16.0からv2.0.0へのGo組み込み・停止・ログ観察の変更は、[v2移行ガイド](v2-migration.md)を参照してください。以下は、さらに以前の`createAgent`や`noe.*`を使うスクリプト向けの移行です。

以前のNOE固有APIは提供しません。`createAgent()`・`agent.run()`にも互換aliasはありません。旧agent APIでは`maxSteps`と`cacheKey`を`run()`側へ渡していましたが、新APIでは`config`へまとめます。`run_agent()`は文字列ではなくsnapshotを返すため、回答は`lastResult.answer`から取得してください。

```js
// 以前
const agent = createAgent({ provider, model, effort, maxTokens });
const previousAnswer = await agent.run(instruction, { maxSteps, cacheKey });

// 現在
import { run_agent } from "noe:agent";
const snapshot = await run_agent({
  provider, model, effort, maxTokens, maxSteps, cacheKey,
}, instruction);
const answer = snapshot.lastResult?.answer;
```

その他の旧NOE固有APIは提供しません。既存スクリプトは次の標準APIへ移行してください。

| 以前のAPI | 移行先 |
| --- | --- |
| `noe.args` | `process.argv.slice(2)` |
| `noe.env.get(name)` | `process.env[name]` |
| `noe.cwd()` | `process.cwd()` |
| `noe.exit(code)` | `process.exit(code)` |
| `noe.readStdin()` | `await new Response(stdin).text()` after importing `stdin` from `noe:process` |
| `noe.readTextFile(path)` | `noe:fs`の`readFile(path, "utf8")` |
| `noe.writeTextFile(path, text)` | `noe:fs`の`writeFile(path, text)` |
| `noe.readFile(path)`・`noe.writeFile(path, data)` | `noe:fs`の`readFile`・`writeFile` |
| `noe.readDir(path)` | `readdir(path)`で名前を取得し、`lstat()`で各項目を判定 |
| `noe.stat(path)` | `stat(path)` |
| `noe.mkdir`・`noe.rename`・`noe.remove` | `noe:fs`の`mkdir`・`rename`・`rm` |
| `noe.sleep(ms)` | `timers/promises`の`setTimeout(ms)` |
| `noe.fetch(url, options)` | グローバルの`fetch(url, options)` |
| `noe.serve(options, handler)` | グローバルの`serve(options, handler)` |

`stdin` is a one-shot Web Stream, so consume it once. `Response.text()` returns a promise and waits for EOF. `readdir` returns names, while `stat` and `lstat` return standard-library file information; use `lstat` or `stat` on each joined path to inspect an entry's type. Update options and return-value handling to match the standard APIs.
