// Package sidecarkind is the importable form of charly's `sidecar` plugin KIND: the authored
// `sidecar:` entity is decoded into the contract's spec.Sidecar and the host's sidecar de-type
// request is answered through resolve.go. Usable COMPILED-IN (NewServer via plugins_generated.go)
// OR served OUT-OF-PROCESS by the cmd/serve shim.
package sidecarkind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its kind capability
// (Class "kind", word "sidecar", gate def `#SidecarInput`) and the CUE schema that defines it.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "kind", Word: "sidecar", InputDef: "#SidecarInput"}},
		schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the constructor cmd/serve passes to transport.Main and
// the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the `sidecar` word. The node body is either a
// SidecarResolveInput (the host-side de-type: embedded/project/deploy layers + CLI env -> resolved
// sidecars) or an authored sidecar entity decoded into spec.Sidecar.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("%s kind: decode node: %w", word, err)
		}
	}
	body, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal body: %w", word, err)
	}

	var value any
	var reqIn spec.SidecarResolveInput
	if err := json.Unmarshal(body, &reqIn); err == nil && isSidecarResolveRequest(reqIn) {
		reply, rerr := resolveSidecars(reqIn)
		if rerr != nil {
			return nil, rerr
		}
		value = reply
	} else {
		var entity spec.Sidecar
		if len(body) > 0 && string(body) != "null" {
			if err := json.Unmarshal(body, &entity); err != nil {
				return nil, fmt.Errorf("%s kind: decode entity: %w", word, err)
			}
		}
		value = entity
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("%s kind: decode resolved value: %w", word, err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("%s kind: digest resolved value: %w", word, err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal reply: %w", word, err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

func isSidecarResolveRequest(in spec.SidecarResolveInput) bool {
	return len(in.EmbeddedTemplates) > 0 || len(in.ProjectTemplates) > 0 || len(in.DeployOverrides) > 0 ||
		len(in.CliEnv) > 0 || in.Box != "" || in.Instance != ""
}

// servedWord reads the call's registry key from the call header (`<role>:<word>`, D-ROLE-6) and
// refuses anything that is not this plugin's kind word.
func servedWord(headerJSON []byte) (string, error) {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return "", fmt.Errorf("sidecar kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return "", fmt.Errorf("sidecar kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	if word != "sidecar" {
		return "", fmt.Errorf("sidecar kind: the call names no word this plugin serves (header key %q)", h.Key)
	}
	return word, nil
}

// CLIMain is the command-mode entry: a kind serves rows over the method-table service and has no
// command of its own.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-sidecar: no command mode (asked with %v); a kind serves the `resolve` row\n", args)
	return 2
}
