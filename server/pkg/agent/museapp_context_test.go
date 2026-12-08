package agent

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMuseAppTaskPromptRunsCLIWithTaskContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell execution")
	}
	cliPath := filepath.Join(t.TempDir(), "task cli's binary")
	script := "#!/bin/sh\nprintf '%s\\n' \"$ZOPN_DAEMON_PORT\" \"$ZOPN_TASK_ID\" \"$ZOPN_AGENT_NAME\" \"$ZOPN_TASK_CONFIG_ROOT\" \"$ZOPN_SERVER_URL\" \"$ZOPN_WORKSPACE_ID\" \"$ZOPN_TOKEN\" \"$*\"\n"
	writeTestExecutable(t, cliPath, []byte(script))
	env := map[string]string{
		"ZOPN_CLI_PATH": cliPath, "ZOPN_DAEMON_PORT": "12345",
		"ZOPN_TASK_ID": "task-current", "ZOPN_AGENT_NAME": "Muse's agent $(exit 99); literal",
		"ZOPN_TASK_CONFIG_ROOT": filepath.Join(t.TempDir(), "task's config"),
		"ZOPN_MUSEAPP_ENDPOINT": "http://untrusted.invalid", "ZOPN_MUSEAPP_TOKEN": "private-receptionist-token",
		"ZOPN_TOKEN": "private-config-token", "OTHER_SECRET": "private-custom-secret",
	}
	opts := ExecOptions{TaskToken: "private-task-token", ZopnServerURL: "http://127.0.0.1:8080", ZopnWorkspaceID: "ws-current"}
	prompt := museappTaskPrompt("check out the repository", env, opts, "linux")
	for _, secret := range []string{opts.TaskToken, env["ZOPN_TOKEN"], env["ZOPN_MUSEAPP_TOKEN"], env["OTHER_SECRET"], env["ZOPN_MUSEAPP_ENDPOINT"]} {
		if strings.Contains(prompt, secret) {
			t.Fatal("credential or unapproved config leaked into task prompt")
		}
	}
	_, rest, ok := strings.Cut(prompt, "```\n")
	if !ok {
		t.Fatal("missing CLI prefix")
	}
	prefix, _, ok := strings.Cut(rest, "\n```")
	if !ok {
		t.Fatal("unterminated CLI prefix")
	}
	cmd := exec.Command("sh", "-c", prefix+" repo checkout https://example.invalid/repo.git")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "ZOPN_TOKEN=mat_current_task"}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("task CLI: %v: %s", err, output)
	}
	want := strings.Join([]string{env["ZOPN_DAEMON_PORT"], env["ZOPN_TASK_ID"], env["ZOPN_AGENT_NAME"], env["ZOPN_TASK_CONFIG_ROOT"], opts.ZopnServerURL, opts.ZopnWorkspaceID, "mat_current_task", "repo checkout https://example.invalid/repo.git", ""}, "\n")
	if string(output) != want {
		t.Fatalf("task CLI environment = %q, want %q", output, want)
	}
}

func TestMuseAppTaskPromptPowerShellContext(t *testing.T) {
	prompt := museappTaskPrompt("task", map[string]string{"ZOPN_CLI_PATH": `C:\User's Files\zopn.exe`, "ZOPN_DAEMON_PORT": "19514"}, ExecOptions{}, "windows")
	if !strings.Contains(prompt, `$env:ZOPN_DAEMON_PORT = '19514'`) || !strings.Contains(prompt, `& 'C:\User''s Files\zopn.exe' @args }`) {
		t.Fatalf("missing quoted PowerShell context: %s", prompt)
	}
}
