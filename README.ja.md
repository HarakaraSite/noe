# NOE — No Ordinary Engine

あなたとagentのためのJavaScript。

NOEは、自律型AI agentを組み込んだ純Go製のJavaScriptランタイムです。
自分でスクリプトを書くことも、agentにタスクを渡し、作業に必要な
JavaScriptの作成と実行を任せることもできます。

agentはJavaScriptを使い、ファイルの読込み・編集、HTTP APIの呼出し、
コマンドの実行、他のagentへのタスク委譲を行います。自分のスクリプトからも
同じagent APIを使い、作業の調整、結果の確認、次の処理の判断ができます。

NOEはコマンドラインから実行できるほか、ランタイムとagentをGoアプリケーションへ
直接組み込めます。go-quickjsを通じてQuickJSを利用しています。
Cのツールチェーンは不要です。

## できること

- **JavaScriptで自動化する。** ES modulesとasync/awaitを使い、ファイル、HTTP、
  ストリーム、プロセスを扱えます。
- **agentに実行可能なツールを渡す。** agentはランタイムAPI、自作モジュール、
  既存のコマンドラインツールを組み合わせたJavaScriptを書いて実行します。
- **agentのワークフローを作る。** 異なるモデルのagentを連携させ、結果を組み合わせ、
  分岐や繰返しをコードで表現できます。
- **agentの動作を制御する。** 実行中のタスクを観察し、追加指示や取消しを行えます。
  JavaScriptのhookでモデル呼出しやツール実行をカスタマイズできます。
- **Goに組み込む。** 公開Go APIを使い、スクリプト実行と管理されたagentを
  アプリケーションへ追加できます。

[はじめる](#はじめる)
· [agentガイド](docs/agents.md)
· [Goへの組み込み](docs/go-agent-embedding.md)
· [実行例](examples/README.md)
· [English](README.md)

この文書は日本語版です。正本は[英語版README](README.md)です。

[v2.35.0 release notes](docs/releases/v2.35.0.md) · [Download binaries](https://forge.harakara.site/littleisland/noe/releases/tag/v2.35.0)

v2.35.0 lets you set a [per-model output limit](docs/model-catalog.md#per-model-output-limits)
with `catalog.defaultMaxTokens` for `noe:agent` and `noe:model` generation.
An explicit `maxTokens` takes priority, including `0` to use provider settings.

v2.34.0 adds `noe:acp` for calling external agents from JavaScript.
An adapter can exit after each instruction and resume from a saved
session ID. [Codex and Claude Code examples](examples/acp/README.md)

v2.27.0 updates go-quickjs to v0.38.0 with JIT disabled, incorporates compiler
and parser fixes, and makes `os.EOL` return CRLF on Windows and LF elsewhere.
See the release notes for behavior changes and verification.

v2.26.1 makes JavaScript the agent's primary programming language in the built-in
instructions, including when external instructions are disabled. See the release
notes for scope and verification.

v2.26.0 updates the OpenAI and OpenRouter Go SDKs and reduces redundant JSON
encoding when preparing Responses requests. Existing provider and agent APIs
are preserved. See the release notes for measurements and verification.

v2.24.0 corrects Headers/Response, body consumption, tee cleanup, cloned byte
ownership and multipart data handling. See the release notes for behavior changes
and the [Web API examples](examples/web-basics/README.md) for runnable cases.

v2.20.0 corrects existing Web Crypto key usage, extractability, BufferSource,
and error contracts. Private snapshots govern key operations; mutable public
metadata cannot grant authority. See the [jose example](examples/crypto/README.md)
and [supported standard APIs and remaining gaps](docs/development/stdlib-webcrypto.md).
No new algorithm family, host capability, or runtime dependency is added.

v2.21.0 adds User Timing entries and CustomEvent, corrects UTF-8 encoding /
decoding, and implements standard EventTarget listener identity, capture, once,
passive and signal cleanup. See the [Web API basics](docs/development/stdlib-web-basics.md),
[decoder/listener contract](docs/development/stdlib-decoder-events.md), and
[example](examples/web-basics/README.md).

Web Storage remains available from v2.19.0, including runtime-local
`sessionStorage` and explicit-file `localStorage`. See the
[storage example](examples/storage/README.md) and
[Go embedding contract](docs/go-embedding.md#web-storage). Consumers using
unkeyed `Modules` literals must move to named fields. Raw TLS/UDP sockets
and HTTPS/WSS remain available from the preceding releases.

When upgrading from v2.15.0 or earlier, also read the
[v2.16.0 migration guide](docs/releases/v2.16.0-migration.md) for removed
filesystem/process/HTTP imports, standard I/O, and lifecycle changes.

過去の変更と移行方法は、[リリース履歴](docs/releases/README.md)、
[v2移行ガイド](docs/v2-migration.md)、[実行結果ガイド](docs/execution-results.md)を参照してください。

## はじめる

上のリンクからバイナリを取得するか、Go 1.27.2以降でビルドします。Cのツールチェーンは不要です。

```sh
git clone https://forge.harakara.site/littleisland/noe
cd noe
CGO_ENABLED=0 go build -o noe ./cmd/noe
./noe --version
# noe v2.24.0
```

以下の例はリポジトリのルートを作業ディレクトリとします。

## JavaScriptを実行する

```sh
./noe eval 'console.log(1 + 1)'
# 2
./noe run examples/basics/hello.js
# Hello from NOE!
```

短い確認には`eval`、スクリプトの実行には`run`を使います。ES modules・`async/await`・ファイル操作・Fetch・HTTP待受・子プロセスを利用できます。JSON加工、レポート、ダウンロードなどは[実行例](examples/README.md)を参照してください。

`./noe docs`、`./noe docs noe:fs`、`./noe docs noe:sockets connect`で、実行バイナリと同じ版の英文API説明を参照できます。JSとagentからは`import { docs } from "noe:docs"`で同じ本文を取得します（[使い方](docs/reference.md)）。v1.8.0以降で利用できます。

## agentを実行する

この例ではOpenCode GoのAPIキーを`~/.config/noe/credentials/opencode-go-api-key`へ保存します。`XDG_CONFIG_HOME`を設定している場合は`$XDG_CONFIG_HOME/noe/credentials/opencode-go-api-key`です。OpenRouter・ChatGPTサインイン・OpenAI APIキーも利用できます。認証とproviderの選択は[agent起動ガイド](docs/agents.md)を参照してください。

次を`task.js`として保存します。

```js
import { run_agent } from "noe:agent";

const result = await run_agent({
  provider: "opencode-go",
  model: "deepseek-v4.1-flash",
  effort: "auto",
}, "README.mdを読んで、日本語で3点に要約してください。");

if (result.lastResult?.state !== "completed") {
  throw new Error(result.lastResult?.error || result.reason || "Agent failed");
}
console.log(result.lastResult.answer);
```

```sh
./noe run --observe task.js
```

root agentには`provider`・`model`・`effort`の明示指定が必要です。`--observe`で進捗と最終回答を表示します。ログ保存、ファイルからの指示、次の使い方は[agent起動ガイド](docs/agents.md)へ進んでください。

## 目的別ガイド

| やりたいこと | ガイド |
| --- | --- |
| 認証を登録し、agentを起動・観察する | [agent起動ガイド](docs/agents.md) |
| API引数・CLIオプション・実行制御・終了コードを調べる | [APIリファレンス](docs/api.md) |
| 自作JSや検証済みESMを再利用する | [import map](docs/import-map.md) · [URL import](docs/url-import.md) |
| provider設定やモデルを選ぶ | [provider設定](docs/providers.md) · [モデルカタログ](docs/model-catalog.md) |
| 指示・hook・コンテキスト方針を設定する | [インストラクション](docs/instructions.md) · [hookとcontext](docs/hooks.md) |
| 実行中の様子やログを読む | [観察の入口](docs/observe.md) · [JSONLイベント](docs/events.md) |
| 画像を読取・生成する、構造化判断を依頼する | [画像](docs/agent-images.md) · [意思決定](docs/decision.md) |
| 子プロセスの逐次I/OやHTTPを使う | [プロセスとストリーム](docs/process-io.md) · [HTTPの実行例](examples/http/README.md) |
| ファイルの位置指定I/O・TCP/Unix通信・OSシグナルを使う | [ファイル・ソケット・シグナル](docs/low-level-io.md) |
| 外部Goアプリへ汎用APIを組み込む | [stdlib](docs/go-embedding.md) · [agent](docs/go-agent-embedding.md)（英文） |
| 実行例を探す、NOEを開発する | [実行例](examples/README.md) · [ドキュメント一覧](docs/README.md) · [開発ガイド](docs/development/README.md) |

旧スクリプトの移行は[API移行ガイド](docs/api.md#旧apiからの移行)を参照してください。

## 実行権限と互換性

**NOEはsandboxではなく、スクリプトとagentは起動ユーザーのOS権限で動作します。** ファイル・環境変数・コマンド・ネットワークへアクセスできます。

固定したgo-quickjsをJavaScriptエンジンに使い、go-quickjs v0.27.0を原型とするNOE管理の標準ライブラリでWeb API・Node形式APIを提供します。HTTP/HTTPSのESM importをCLIで既定有効、Go組込みで明示選択として提供します（[URL import](docs/url-import.md)）。Node.js/Denoの完全互換、npm・パッケージ管理、QuickJS本来の`std`モジュールは対象外です。対応範囲は[APIリファレンス](docs/api.md#利用できる機能と権限)を参照してください。

## ライセンス

[MIT](LICENSE)。第三者のコード・データには、それぞれのライセンスが適用されます。
