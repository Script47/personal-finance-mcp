package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Tool interface {
	Definition() (*mcp.Tool, error)
	Handle(ctx context.Context, req *mcp.CallToolRequest, input GetPortfolioInput) (*mcp.CallToolResult, any, error)
}
