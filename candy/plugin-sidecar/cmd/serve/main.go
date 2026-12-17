// Command serve is the OUT-OF-PROCESS entrypoint for the sidecar kind plugin: a thin shim serving
// the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly in-process
// via plugins_generated.go).
package main

import (
	sidecarkind "github.com/opencharly/plugin-sidecar/candy/plugin-sidecar"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(sidecarkind.NewServer(), sidecarkind.CLIMain) }
