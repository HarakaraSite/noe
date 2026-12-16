package runtime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"forge.harakara.site/littleisland/noe/v2/agent/model"
	"forge.harakara.site/littleisland/noe/v2/internal/agent/provider"
	"forge.harakara.site/littleisland/noe/v2/internal/noeprofile"
)

func TestModelCatalogSnapshotWithoutCredentials(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.json")
	if err := os.WriteFile(config, []byte(`{"providers":{"openrouter":{"keyFile":"/missing-key","models":{"deepseek/deepseek-v4.1-flash":{"catalog":{"description":"local selection policy"}}}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	opts := Options{Agent: &noeprofile.AgentOptions{Models: model.Options{ConfigFile: config}}}
	source := `import {list_models} from "noe:agent";
const all=await list_models();
if(all.length!==22 || all.some(m=>"keyFile" in m || "baseURL" in m))throw Error("catalog shape");
for(const provider of ["openai-chatgpt","openai-api"]){
 const models=await list_models({provider,kind:"agent"});
 if(!models.some(m=>m.model==="gpt-6.1-terra"))throw Error("Terra missing from " + provider);
}
const images=await list_models({kind:"image"});if(images.length!==3)throw Error("image catalog");
const agents=await list_models({provider:"openrouter",kind:"agent"});
if(agents.length!==4 || agents[0].description!=="local selection policy")throw Error("external override");
for(const bad of [null,[],{kind:"other"},{provider:""},{unexpected:true}]){
 let rejected=false;try{await list_models(bad);}catch(e){if(!(e instanceof TypeError))throw e;rejected=true;}
 if(!rejected)throw Error("invalid query accepted");
}`
	source += `
const decisions=await list_models({kind:"decision"});
if(decisions.length!==3)throw Error("decision catalog");
const {writeFileSync}=await import("noe:fs");
writeFileSync(` + jsString(t, config) + `,"invalid");
if((await list_models({kind:"decision"})).length!==3)throw Error("catalog snapshot changed");`
	code, err := Execute(context.Background(), Source{filepath.Join(dir, "snapshot.js"), source}, opts)
	if code != 0 || err != nil {
		t.Fatalf("snapshot code=%d err=%v", code, err)
	}
}

func TestCatalogDefaultMaxTokensGenerationAndInheritance(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.json")
	if err := os.WriteFile(config, []byte(`{"providers":{"openrouter":{"models":{
  "fixture/parent":{"catalog":{"contextWindow":100000,"maxOutputTokens":9000,"defaultMaxTokens":1234}},
  "fixture/child":{"catalog":{"defaultMaxTokens":567}},
  "fixture/unset":{"catalog":{"contextWindow":100000,"maxOutputTokens":8000}}
}}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	// Echo what actually reached the provider. A parent asks run_js to launch
	// children with a different model, then returns their observed limits.
	p := agentProviderFunc(func(_ context.Context, req provider.Request) (provider.Response, error) {
		if interruptUserPrompt(req) == "delegate" {
			for _, raw := range req.Messages {
				var message runtimeProviderMessage
				if err := json.Unmarshal(raw, &message); err != nil {
					return provider.Response{}, err
				}
				if message.Role == "tool" {
					return agentAnswer(message.Content), nil
				}
			}
			return hookToolReply(map[string]string{"children": `// Report the limits used by each child.
import {run_agent} from "noe:agent";
const limits = [];
for (const config of [{model:"fixture/child"}, {model:"fixture/unset"},
                      {model:"fixture/child",maxTokens:41}, {model:"fixture/child",maxTokens:0}]) {
  const child = await run_agent(config, "child");
  limits.push(child.lastResult.answer);
}
console.log("limits=" + limits.join(","));`}, "children"), nil
		}
		return agentAnswer(strconv.Itoa(req.MaxTokens)), nil
	})
	opts := agentTestOptions(p)
	opts.Models.ConfigFile = config
	source := `import {run_agent, list_models} from "noe:agent";
import {generate, list_models as models} from "noe:model";
const provider = "openrouter";
for (const list of [list_models, models]) {
  const entries = await list({provider});
  const parent = entries.find(m => m.model === "fixture/parent");
  if (parent.defaultMaxTokens !== 1234 || parent.maxOutputTokens !== 9000 ||
      "defaultMaxTokens" in entries.find(m => m.model === "fixture/unset")) throw Error("catalog limits");
}
for (const [model, options, want, reserve] of [
  ["fixture/parent", {}, 1234, 1234],
  ["fixture/parent", {maxTokens:10000}, 10000, 10000],
  ["fixture/parent", {maxTokens:0}, 0, 9000],
  ["fixture/unset", {}, 0, 8000],
  ["fixture/unlisted", {}, 0, null],
]) {
  const config = {provider, model, effort:"auto", ...options};
  const result = await generate({...config, messages:[{role:"user",content:"generate"}]});
  if (result.message.content !== String(want)) throw Error("generate " + JSON.stringify({config,result}));
  const agent = await run_agent(config, "agent");
  if (agent.lastResult.answer !== String(want) || agent.context.executionContext.responseReserveTokens !== reserve)
    throw Error("run_agent " + JSON.stringify({config,agent}));
}
for (const [options, want] of [
  [{}, "567,0,41,0"],
  [{maxTokens:1234}, "1234,1234,41,0"], // Same number as the parent default, explicitly set.
  [{maxTokens:0}, "0,0,41,0"],
]) {
  const parent = await run_agent({provider, model:"fixture/parent", effort:"auto", maxSteps:2, ...options}, "delegate");
  if (!parent.lastResult.answer.includes("limits=" + want)) throw Error("inheritance " + JSON.stringify({options,parent}));
}`
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var stderr strings.Builder
	code, err := Execute(ctx, Source{filepath.Join(dir, "main.js"), source}, Options{
		Cwd: dir, Agent: opts, Stderr: &stderr, InstructionDirs: []string{},
	})
	if code != 0 || err != nil {
		t.Fatalf("code=%d err=%v stderr=%s", code, err, &stderr)
	}
}
