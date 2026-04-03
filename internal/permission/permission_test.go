package permission

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPermissionService_YoloAutoApproves(t *testing.T) {
	svc := NewPermissionService(true)

	// With yolo=true, any request should be auto-approved without blocking
	result := svc.Request(CreatePermissionRequest{
		SessionID:   "test-session",
		ToolName:    "bash",
		Description: "run a command",
		Action:      "execute",
		Path:        "/tmp/test",
	})
	assert.True(t, result, "yolo mode should auto-approve all requests")
}

func TestNewPermissionService_YoloAutoApprovesMultipleTools(t *testing.T) {
	svc := NewPermissionService(true)

	tools := []string{"bash", "write", "edit", "dangerous_tool"}
	for _, tool := range tools {
		result := svc.Request(CreatePermissionRequest{
			SessionID:   "test-session",
			ToolName:    tool,
			Description: "test " + tool,
			Action:      "execute",
			Path:        "/tmp/test",
		})
		assert.True(t, result, "yolo mode should auto-approve %s", tool)
	}
}

func TestNewPermissionService_NoYoloDoesNotAutoApprove(t *testing.T) {
	svc := NewPermissionService(false)

	// With yolo=false and no session auto-approve, Request() will block
	// waiting for a Grant/Deny. We verify this by checking the service
	// was constructed with yolo=false via the concrete type.
	ps, ok := svc.(*permissionService)
	assert.True(t, ok)
	assert.False(t, ps.yolo, "yolo should be false when constructed with false")
}

func TestAutoApproveSession(t *testing.T) {
	svc := NewPermissionService(false)

	// Auto-approve a specific session
	svc.AutoApproveSession("session-1")

	// Requests for that session should be auto-approved
	result := svc.Request(CreatePermissionRequest{
		SessionID: "session-1",
		ToolName:  "bash",
		Action:    "execute",
		Path:      "/tmp/test",
	})
	assert.True(t, result, "auto-approved session should return true")
}
