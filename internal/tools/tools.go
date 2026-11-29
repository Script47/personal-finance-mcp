package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Tool interface {
	Definition() (*mcp.Tool, error)
	Register(server *mcp.Server) error
}
