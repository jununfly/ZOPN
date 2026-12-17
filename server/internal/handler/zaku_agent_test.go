package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jununfly/zopn/server/internal/service"
	db "github.com/jununfly/zopn/server/pkg/db/generated"
)

func createZaku(t *testing.T, body any) *httptest.ResponseRecorder {
	t.Helper()
	req := withChatTestWorkspaceCtx(t, newRequest("POST", "/api/agents/zaku", body))
	w := httptest.NewRecorder()
	testHandler.CreateZakuAgent(w, req)
	return w
}

func decodeAgent(t *testing.T, w *httptest.ResponseRecorder) AgentResponse {
	t.Helper()
	var resp AgentResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode agent response: %v (body %s)", err, w.Body.String())
	}
	return resp
}

func cleanupZaku(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		testPool.Exec(context.Background(),
			`DELETE FROM agent WHERE workspace_id = $1 AND system_key = $2`,
			testWorkspaceID, service.ZakuSystemKey)
	})
}

// TestCreateZakuAgent_ServerOwnsTheDefinition is the point of moving creation
// server-side: the caller sends only a runtime and a language, and everything
// that makes Zaku Zaku is decided here.
func TestCreateZakuAgent_ServerOwnsTheDefinition(t *testing.T) {
	cleanupZaku(t)

	w := createZaku(t, map[string]any{
		"runtime_id": handlerTestRuntimeID(t),
		"language":   "en",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resp := decodeAgent(t, w)

	if resp.SystemKey != service.ZakuSystemKey {
		t.Fatalf("system_key = %q, want %q", resp.SystemKey, service.ZakuSystemKey)
	}
	if resp.Name != service.ZakuDefaultName {
		t.Fatalf("name = %q, want %q", resp.Name, service.ZakuDefaultName)
	}
	if resp.PermissionMode != zakuAgentPermissionMode {
		t.Fatalf("permission_mode = %q, want %q", resp.PermissionMode, zakuAgentPermissionMode)
	}
	// The workspace half starts empty — the product half is never written to
	// the row, which is what keeps a release from overwriting workspace notes.
	if resp.Instructions != "" {
		t.Fatalf("instructions must start empty, got %q", resp.Instructions)
	}
	if !strings.Contains(resp.SystemInstructions, "You are Zaku") {
		t.Fatalf("system_instructions should carry the product prompt, got %q", resp.SystemInstructions)
	}

	// kind stays 'user' so Zaku keeps appearing in agent lists and assignment
	// surfaces, and survives runtime teardown.
	var kind string
	if err := testPool.QueryRow(context.Background(),
		`SELECT kind FROM agent WHERE id = $1`, resp.ID).Scan(&kind); err != nil {
		t.Fatalf("load agent kind: %v", err)
	}
	if kind != "user" {
		t.Fatalf("kind = %q, want \"user\" — 'system' hides the row and deletes it with its runtime", kind)
	}
}

func TestCreateZakuAgent_IsIdempotentPerWorkspace(t *testing.T) {
	cleanupZaku(t)
	runtimeID := handlerTestRuntimeID(t)

	first := createZaku(t, map[string]any{"runtime_id": runtimeID, "language": "en"})
	if first.Code != http.StatusCreated {
		t.Fatalf("first call: expected 201, got %d: %s", first.Code, first.Body.String())
	}
	second := createZaku(t, map[string]any{"runtime_id": runtimeID, "language": "zh"})
	if second.Code != http.StatusOK {
		t.Fatalf("second call: expected 200, got %d: %s", second.Code, second.Body.String())
	}
	if a, b := decodeAgent(t, first).ID, decodeAgent(t, second).ID; a != b {
		t.Fatalf("expected the same agent back, got %s then %s", a, b)
	}

	var count int
	if err := testPool.QueryRow(context.Background(),
		`SELECT count(*) FROM agent WHERE workspace_id = $1 AND system_key = $2`,
		testWorkspaceID, service.ZakuSystemKey).Scan(&count); err != nil {
		t.Fatalf("count zaku agents: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 Zaku in the workspace, got %d", count)
	}
}

func TestCreateZakuAgent_RejectsUnsupportedLanguage(t *testing.T) {
	cleanupZaku(t)
	w := createZaku(t, map[string]any{"runtime_id": handlerTestRuntimeID(t), "language": "fr"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// TestComposeZakuInstructions covers the layering contract: the product half
// always leads, workspace notes are labelled with their provenance, and an
// empty second layer adds nothing — including the section heading that
// describes it.
func TestComposeZakuInstructions(t *testing.T) {
	system := service.ZakuSystemInstructions(service.ZakuDefaultName)

	if got := service.ComposeZakuInstructions(service.ZakuDefaultName, ""); got != system {
		t.Fatal("an empty workspace layer must compose to exactly the system layer")
	}
	if got := service.ComposeZakuInstructions(service.ZakuDefaultName, "   \n  "); got != system {
		t.Fatal("a blank workspace layer must compose to exactly the system layer")
	}
	// Without notes the prompt must not end by announcing a section that has
	// nothing under it.
	if strings.Contains(system, "Workspace notes below add") {
		t.Fatalf("the notes rule must not appear when there are no notes:\n%s", system)
	}

	composed := service.ComposeZakuInstructions(service.ZakuDefaultName, "Our main repo is acme/platform.")
	if !strings.HasPrefix(composed, system) {
		t.Fatal("the system layer must lead the composed prompt")
	}
	for _, want := range []string{
		"## Workspace notes",
		"Workspace notes below add",
		"Added by this workspace's admins",
		"Our main repo is acme/platform.",
	} {
		if !strings.Contains(composed, want) {
			t.Fatalf("composed prompt missing %q:\n%s", want, composed)
		}
	}
}

// The runtime brief announces "**You are: <name>**" from the agent row, so a
// hardcoded "You are Zaku" would contradict it the moment an owner renames the
// agent.
func TestZakuSystemInstructionsUsesTheCurrentDisplayName(t *testing.T) {
	renamed := service.ZakuSystemInstructions("Jarvis")
	if !strings.HasPrefix(renamed, "You are Jarvis,") {
		t.Fatalf("prompt should open as the current name:\n%s", renamed[:120])
	}
	if strings.Contains(renamed, "{{AGENT_NAME}}") {
		t.Fatal("the name placeholder must be substituted")
	}
	// The product identity is still stated, just not as the display name.
	if !strings.Contains(renamed, "built-in system agent (Zaku)") {
		t.Fatal("prompt should still identify itself as Zopn's built-in agent")
	}

	if blank := service.ZakuSystemInstructions("   "); !strings.HasPrefix(blank, "You are Zaku,") {
		t.Fatalf("a blank name should fall back to the default:\n%s", blank[:120])
	}
}

// An archived Zaku still holds the workspace's slot and her name, so the
// bootstrap must refuse rather than restore her or insert a second row.
func TestArchivedZakuIsNotReprovisioned(t *testing.T) {
	cleanupZaku(t)
	runtimeID := handlerTestRuntimeID(t)
	w := createZaku(t, map[string]any{"runtime_id": runtimeID, "language": "en"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", w.Code, w.Body.String())
	}
	agentID := decodeAgent(t, w).ID

	lifecycle := func(action string) *httptest.ResponseRecorder {
		req := withChatTestWorkspaceCtx(t, withURLParam(
			newRequest("POST", "/api/agents/"+agentID+"/"+action, nil), "id", agentID,
		))
		rec := httptest.NewRecorder()
		if action == "archive" {
			testHandler.ArchiveAgent(rec, req)
		} else {
			testHandler.RestoreAgent(rec, req)
		}
		return rec
	}

	if rec := lifecycle("archive"); rec.Code != http.StatusOK {
		t.Fatalf("archive Zaku: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	again := createZaku(t, map[string]any{"runtime_id": runtimeID, "language": "en"})
	if again.Code != http.StatusConflict {
		t.Fatalf("bootstrap after archive: expected 409, got %d: %s", again.Code, again.Body.String())
	}
	var count int
	var archived bool
	if err := testPool.QueryRow(context.Background(),
		`SELECT count(*), bool_and(archived_at IS NOT NULL) FROM agent WHERE workspace_id = $1 AND system_key = $2`,
		testWorkspaceID, service.ZakuSystemKey).Scan(&count, &archived); err != nil {
		t.Fatalf("count zaku agents: %v", err)
	}
	if count != 1 || !archived {
		t.Fatalf("expected the one archived Zaku to stay as is, got count=%d archived=%v", count, archived)
	}

	if rec := lifecycle("restore"); rec.Code != http.StatusOK {
		t.Fatalf("restore Zaku: expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	restored := createZaku(t, map[string]any{"runtime_id": runtimeID, "language": "en"})
	if restored.Code != http.StatusOK {
		t.Fatalf("bootstrap after restore: expected 200, got %d: %s", restored.Code, restored.Body.String())
	}
	if got := decodeAgent(t, restored).ID; got != agentID {
		t.Fatalf("expected the restored Zaku %s back, got %s", agentID, got)
	}
}

// TestSystemInstructionsFor_OnlySystemAgents guards the blast radius: an
// ordinary agent's payload must be byte-identical to before this feature.
func TestSystemInstructionsFor_OnlySystemAgents(t *testing.T) {
	zaku := db.Agent{SystemKey: pgtype.Text{String: service.ZakuSystemKey, Valid: true}}
	if systemInstructionsFor(zaku) == "" {
		t.Fatal("Zaku should expose the product prompt")
	}
	for _, ordinary := range []db.Agent{
		{},
		{SystemKey: pgtype.Text{String: "", Valid: true}},
		{SystemKey: pgtype.Text{String: "agent_builder:abc", Valid: true}},
	} {
		if got := systemInstructionsFor(ordinary); got != "" {
			t.Fatalf("non-Zaku agent must expose no system instructions, got %q", got)
		}
	}
}
