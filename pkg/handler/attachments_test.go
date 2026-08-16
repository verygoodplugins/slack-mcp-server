package handler

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseParamsToolFilesGet(t *testing.T) {
	handler := &ConversationsHandler{}

	t.Run("accepts a file ID without attachment opt-in configuration", func(t *testing.T) {
		request := mcp.CallToolRequest{}
		request.Params.Arguments = map[string]any{"file_id": "F0123456789"}

		params, err := handler.parseParamsToolFilesGet(request)

		require.NoError(t, err)
		assert.Equal(t, "F0123456789", params.fileID)
	})

	t.Run("requires a file ID", func(t *testing.T) {
		params, err := handler.parseParamsToolFilesGet(mcp.CallToolRequest{})

		assert.Nil(t, params)
		assert.EqualError(t, err, "file_id is required")
	})
}
