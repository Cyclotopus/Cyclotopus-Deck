package adapter

// Adapter represents a declarative agent profile loaded from a TOML file.
type Adapter struct {
	SchemaVersion int             `toml:"schema_version"`
	Agent         AgentConfig     `toml:"agent"`
	Transport     TransportConfig `toml:"transport"`
	Session       SessionConfig   `toml:"session"`
	Detection     DetectionConfig `toml:"detection"`
	UI            UIConfig        `toml:"ui"`
}

// AgentConfig defines the agent identity and executable details.
type AgentConfig struct {
	ID       string   `toml:"id"`
	Name     string   `toml:"name"`
	Category string   `toml:"category"`
	Binary   string   `toml:"binary"`
	Args     []string `toml:"args"`
	ChatArgs []string `toml:"chat_args"`
	// AutonomousArgs skip the agent's own permission prompts. They are
	// appended only when the user explicitly enables autonomous mode;
	// never put them in ChatArgs.
	AutonomousArgs []string `toml:"autonomous_args"`
	EnvPassthrough []string `toml:"env_passthrough"`
}

// TransportConfig defines preferred transport and multiplexer settings.
type TransportConfig struct {
	Preferred          string   `toml:"preferred"`
	FallbackChain      []string `toml:"fallback_chain"`
	UDPProbeTimeoutMs  int      `toml:"udp_probe_timeout_ms"`
	MoshPredictiveEcho string   `toml:"mosh_predictive_echo"`
	Multiplexer        string   `toml:"multiplexer"`
}

// SessionConfig defines tmux/zellij session naming and retention settings.
type SessionConfig struct {
	NamingPattern   string `toml:"naming_pattern"`
	AutoResume      bool   `toml:"auto_resume"`
	ScrollbackLines int    `toml:"scrollback_lines"`
}

// DetectionConfig defines prompt and error detection rules.
type DetectionConfig struct {
	Mode           string   `toml:"mode"`
	DebounceMs     int      `toml:"debounce_ms"`
	ApprovalTTLSec int      `toml:"approval_ttl_sec"`
	PromptPatterns []string `toml:"prompt_patterns"`
	ErrorPatterns  []string `toml:"error_patterns"`
}

// UIConfig defines UI presentation preferences for the agent.
type UIConfig struct {
	CompactDiff       bool `toml:"compact_diff"`
	AllowQuickApprove bool `toml:"allow_quick_approve"`
}
