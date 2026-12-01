// Command serr-mcp serves read-only SERR role configuration.
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/jeisenman/q2_bench/serrconfig"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func modelServer(workspace string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "serr", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "get_model_config", Description: "Read SERR direction, workhorse, and courier model settings from this checkout's native Codex configuration. This reports configured settings, not the model running the current chat.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, serrconfig.Config, error) {
		config, err := serrconfig.Load(workspace)
		return nil, config, err
	})
	return server
}

func main() {
	workspace := flag.String("workspace", "", "SERR checkout containing .codex/config.toml")
	flag.Parse()
	log.SetFlags(0)
	if *workspace == "" || flag.NArg() != 0 {
		log.Fatal("usage: serr-mcp --workspace <checkout>")
	}
	if _, err := serrconfig.Load(*workspace); err != nil {
		log.Fatal(err)
	}
	// Each launch creates a fresh process and reads the native files on every call.
	if os.Getenv("Q2_MCP_DEBUG") == "1" {
		log.Print("SERR model configuration MCP ready (read-only native configuration)")
	}
	if err := modelServer(*workspace).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal("SERR model configuration MCP stopped")
	}
}
