package noestdlib

import (
	_ "embed"

	"forge.harakara.site/littleisland/noe/v2/internal/nativeio"
	quickjs "github.com/go-quickjs/go-quickjs"
)

//go:embed acp.js
var acpSource string

//go:embed acp-rpc.js
var acpRPCSource string

// Register a native module name so importing ACP works with any embedding
// loader. Parse its bundled JS on first use in each runtime.
func installACP(rt *quickjs.Runtime, host *nativeio.Host) error {
	var spawn quickjs.Value
	return rt.SetModule("noe:acp", map[string]any{
		"spawn": func(command, args, options quickjs.Value) (quickjs.Value, error) {
			if !spawn.IsFunction() {
				connection, err := rt.EvalFile("<noe:acp/rpc>", acpRPCSource)
				if err != nil {
					return quickjs.Value{}, err
				}
				factory, err := rt.EvalFile("<noe:acp>", acpSource)
				if err != nil {
					return quickjs.Value{}, err
				}
				spawn, err = factory.Call(host.Spawn(), host.DirectoryOf(), connection)
				if err != nil {
					return quickjs.Value{}, err
				}
			}
			return spawn.Call(command, args, options)
		},
	})
}
