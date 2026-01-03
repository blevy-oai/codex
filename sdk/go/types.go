package codex

import "encoding/json"

type ApprovalMode string

const (
	ApprovalNever     ApprovalMode = "never"
	ApprovalOnRequest ApprovalMode = "on-request"
	ApprovalOnFailure ApprovalMode = "on-failure"
	ApprovalUntrusted ApprovalMode = "untrusted"
)

type SandboxMode string

const (
	SandboxReadOnly       SandboxMode = "read-only"
	SandboxWorkspaceWrite SandboxMode = "workspace-write"
	SandboxDangerFull     SandboxMode = "danger-full-access"
)

type ModelReasoningEffort string

const (
	ReasoningMinimal ModelReasoningEffort = "minimal"
	ReasoningLow     ModelReasoningEffort = "low"
	ReasoningMedium  ModelReasoningEffort = "medium"
	ReasoningHigh    ModelReasoningEffort = "high"
	ReasoningXHigh   ModelReasoningEffort = "xhigh"
)

type CodexOptions struct {
	CodexPathOverride string
	BaseURL           string
	APIKey            string
	// Environment variables passed to the Codex CLI process. When provided, the SDK will not inherit
	// variables from the current process environment.
	Env map[string]string
}

type ThreadOptions struct {
	Model                 string
	SandboxMode           SandboxMode
	WorkingDirectory      string
	SkipGitRepoCheck      bool
	ModelReasoningEffort  ModelReasoningEffort
	NetworkAccessEnabled  *bool
	WebSearchEnabled      *bool
	ApprovalPolicy        ApprovalMode
	AdditionalDirectories []string
}

type TurnOptions struct {
	// JSON schema describing the expected agent output.
	OutputSchema any
}

type Usage struct {
	InputTokens       int `json:"input_tokens"`
	CachedInputTokens int `json:"cached_input_tokens"`
	OutputTokens      int `json:"output_tokens"`
}

type ThreadError struct {
	Message string `json:"message"`
}

type ThreadEvent struct {
	Type     string          `json:"type"`
	ThreadID string          `json:"thread_id,omitempty"`
	Usage    *Usage          `json:"usage,omitempty"`
	Error    *ThreadError    `json:"error,omitempty"`
	Item     *ThreadItem     `json:"item,omitempty"`
	Message  string          `json:"message,omitempty"`
	Raw      json.RawMessage `json:"-"`
}

type CommandExecutionItem struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	Command          string `json:"command"`
	AggregatedOutput string `json:"aggregated_output"`
	ExitCode         *int   `json:"exit_code,omitempty"`
	Status           string `json:"status"`
}

type FileUpdateChange struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

type FileChangeItem struct {
	ID      string             `json:"id"`
	Type    string             `json:"type"`
	Changes []FileUpdateChange `json:"changes"`
	Status  string             `json:"status"`
}

type McpToolCallError struct {
	Message string `json:"message"`
}

type McpToolCallResult struct {
	Content           []json.RawMessage `json:"content"`
	StructuredContent json.RawMessage   `json:"structured_content"`
}

type McpToolCallItem struct {
	ID        string             `json:"id"`
	Type      string             `json:"type"`
	Server    string             `json:"server"`
	Tool      string             `json:"tool"`
	Arguments json.RawMessage    `json:"arguments"`
	Result    *McpToolCallResult `json:"result,omitempty"`
	Error     *McpToolCallError  `json:"error,omitempty"`
	Status    string             `json:"status"`
}

type WebSearchItem struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Query string `json:"query"`
}

type ErrorItem struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

type TodoItem struct {
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

type TodoListItem struct {
	ID    string     `json:"id"`
	Type  string     `json:"type"`
	Items []TodoItem `json:"items"`
}

type AgentMessageItem struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text"`
}

type ReasoningItem struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text"`
}

// ThreadItem is a tagged union keyed by "type". Only the fields for the specific type are populated.
type ThreadItem struct {
	Type string          `json:"type"`
	Raw  json.RawMessage `json:"-"`

	AgentMessage     *AgentMessageItem
	Reasoning        *ReasoningItem
	CommandExecution *CommandExecutionItem
	FileChange       *FileChangeItem
	McpToolCall      *McpToolCallItem
	WebSearch        *WebSearchItem
	TodoList         *TodoListItem
	Error            *ErrorItem
}

func (i *ThreadItem) UnmarshalJSON(data []byte) error {
	var header struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return err
	}
	i.Type = header.Type
	i.Raw = append(i.Raw[:0], data...)
	i.AgentMessage = nil
	i.Reasoning = nil
	i.CommandExecution = nil
	i.FileChange = nil
	i.McpToolCall = nil
	i.WebSearch = nil
	i.TodoList = nil
	i.Error = nil

	switch header.Type {
	case "agent_message":
		var v AgentMessageItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.AgentMessage = &v
	case "reasoning":
		var v ReasoningItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.Reasoning = &v
	case "command_execution":
		var v CommandExecutionItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.CommandExecution = &v
	case "file_change":
		var v FileChangeItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.FileChange = &v
	case "mcp_tool_call":
		var v McpToolCallItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.McpToolCall = &v
	case "web_search":
		var v WebSearchItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.WebSearch = &v
	case "todo_list":
		var v TodoListItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.TodoList = &v
	case "error":
		var v ErrorItem
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		i.Error = &v
	default:
		// Unknown item type; keep Raw and leave typed fields unset.
	}

	return nil
}
