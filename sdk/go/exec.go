package codex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const internalOriginatorEnv = "CODEX_INTERNAL_ORIGINATOR_OVERRIDE"
const goSDKOriginator = "codex_sdk_go"

type codexExecArgs struct {
	Input string

	BaseURL  string
	APIKey   string
	ThreadID string
	Images   []string

	Model                 string
	SandboxMode           SandboxMode
	WorkingDirectory      string
	AdditionalDirectories []string
	SkipGitRepoCheck      bool
	OutputSchemaFile      string
	ModelReasoningEffort  ModelReasoningEffort
	NetworkAccessEnabled  *bool
	WebSearchEnabled      *bool
	ApprovalPolicy        ApprovalMode
}

type CodexExec struct {
	executablePath string
	envOverride    map[string]string
}

func newCodexExec(executablePathOverride string, env map[string]string) (*CodexExec, error) {
	executablePath := executablePathOverride
	if executablePath == "" {
		var err error
		executablePath, err = findCodexPath()
		if err != nil {
			return nil, err
		}
	}
	return &CodexExec{executablePath: executablePath, envOverride: env}, nil
}

func (e *CodexExec) start(ctx context.Context, args codexExecArgs) (*exec.Cmd, io.ReadCloser, *bytes.Buffer, error) {
	commandArgs := []string{"exec", "--experimental-json"}

	if args.Model != "" {
		commandArgs = append(commandArgs, "--model", args.Model)
	}
	if args.SandboxMode != "" {
		commandArgs = append(commandArgs, "--sandbox", string(args.SandboxMode))
	}
	if args.WorkingDirectory != "" {
		commandArgs = append(commandArgs, "--cd", args.WorkingDirectory)
	}
	for _, dir := range args.AdditionalDirectories {
		commandArgs = append(commandArgs, "--add-dir", dir)
	}
	if args.SkipGitRepoCheck {
		commandArgs = append(commandArgs, "--skip-git-repo-check")
	}
	if args.OutputSchemaFile != "" {
		commandArgs = append(commandArgs, "--output-schema", args.OutputSchemaFile)
	}
	if args.ModelReasoningEffort != "" {
		commandArgs = append(commandArgs, "--config", fmt.Sprintf(`model_reasoning_effort="%s"`, args.ModelReasoningEffort))
	}
	if args.NetworkAccessEnabled != nil {
		commandArgs = append(commandArgs, "--config", fmt.Sprintf("sandbox_workspace_write.network_access=%t", *args.NetworkAccessEnabled))
	}
	if args.WebSearchEnabled != nil {
		commandArgs = append(commandArgs, "--config", fmt.Sprintf("features.web_search_request=%t", *args.WebSearchEnabled))
	}
	if args.ApprovalPolicy != "" {
		commandArgs = append(commandArgs, "--config", fmt.Sprintf(`approval_policy="%s"`, args.ApprovalPolicy))
	}
	for _, image := range args.Images {
		commandArgs = append(commandArgs, "--image", image)
	}
	if args.ThreadID != "" {
		commandArgs = append(commandArgs, "resume", args.ThreadID)
	}

	cmd := exec.CommandContext(ctx, e.executablePath, commandArgs...)
	cmd.Stdin = strings.NewReader(args.Input)

	envMap := map[string]string{}
	if e.envOverride != nil {
		for k, v := range e.envOverride {
			envMap[k] = v
		}
	} else {
		for _, kv := range os.Environ() {
			key, value, ok := strings.Cut(kv, "=")
			if ok {
				envMap[key] = value
			}
		}
	}
	if _, ok := envMap[internalOriginatorEnv]; !ok {
		envMap[internalOriginatorEnv] = goSDKOriginator
	}
	if args.BaseURL != "" {
		envMap["OPENAI_BASE_URL"] = args.BaseURL
	}
	if args.APIKey != "" {
		envMap["CODEX_API_KEY"] = args.APIKey
	}

	keys := make([]string, 0, len(envMap))
	for k := range envMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, k := range keys {
		env = append(env, fmt.Sprintf("%s=%s", k, envMap[k]))
	}
	cmd.Env = env

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, nil, err
	}
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return nil, nil, nil, err
	}
	return cmd, stdout, stderr, nil
}

func findCodexPath() (string, error) {
	if path, err := exec.LookPath("codex"); err == nil {
		return path, nil
	}

	_, thisFile, _, ok := runtime.Caller(0)
	if ok {
		triple, err := targetTriple()
		if err != nil {
			return "", err
		}
		binaryName := "codex"
		if runtime.GOOS == "windows" {
			binaryName = "codex.exe"
		}
		vendorRoot := filepath.Join(filepath.Dir(thisFile), "..", "vendor")
		binaryPath := filepath.Join(vendorRoot, triple, "codex", binaryName)
		if _, err := os.Stat(binaryPath); err == nil {
			return binaryPath, nil
		}
	}

	return "", errors.New("could not find the codex executable; set CodexOptions.CodexPathOverride or ensure `codex` is on PATH")
}

func targetTriple() (string, error) {
	switch runtime.GOOS {
	case "linux", "android":
		switch runtime.GOARCH {
		case "amd64":
			return "x86_64-unknown-linux-musl", nil
		case "arm64":
			return "aarch64-unknown-linux-musl", nil
		}
	case "darwin":
		switch runtime.GOARCH {
		case "amd64":
			return "x86_64-apple-darwin", nil
		case "arm64":
			return "aarch64-apple-darwin", nil
		}
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			return "x86_64-pc-windows-msvc", nil
		case "arm64":
			return "aarch64-pc-windows-msvc", nil
		}
	}
	return "", fmt.Errorf("unsupported platform: %s (%s)", runtime.GOOS, runtime.GOARCH)
}
