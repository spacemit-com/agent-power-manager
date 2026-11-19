package domain

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"apm/internal/utils/jsonstrict"
)

// ErrInvalidInstalledMCP 表示 Runtime 落盘的 mcp.json 不满足其契约。
var ErrInvalidInstalledMCP = errors.New("invalid installed MCP config")

// MCP 安装态的传输名称由 Runtime 定义，与提交侧不同：提交侧用 http，
// 落盘时用 streamable-http（见 bianbu_agent.mcp.config）。
const (
	MCPInstalledTransportStdio          = "stdio"
	MCPInstalledTransportStreamableHTTP = "streamable-http"
	MCPInstalledTransportSSE            = "sse"

	// MCPInstalledSchemaVersion 是 Runtime 当前唯一接受的落盘格式版本。
	MCPInstalledSchemaVersion = 1
)

// InstalledMCPConfig 表示 Bibit Runtime 在 <root>/mcps/mcp.<name>/mcp.json 落盘的
// MCP 配置。它与提交侧的 MCPResource 不是同一份文档：没有 name/version/description
// 等身份与展示字段，也没有 definition 包裹，展示名是 display_name。
type InstalledMCPConfig struct {
	SchemaVersion         int
	DisplayName           string
	Transport             string
	TimeoutSeconds        *float64
	StartupTimeoutSeconds *float64
	URL                   string
	Headers               map[string]string
	Command               string
	Args                  []string
	Env                   map[string]string
}

// installedMCPWire 用指针区分「字段缺失」与「显式零值」，避免把缺省当成声明。
type installedMCPWire struct {
	SchemaVersion         *int              `json:"schema_version"`
	DisplayName           *string           `json:"display_name"`
	Transport             *string           `json:"transport"`
	TimeoutSeconds        *float64          `json:"timeout_seconds"`
	StartupTimeoutSeconds *float64          `json:"startup_timeout_seconds"`
	URL                   *string           `json:"url"`
	Headers               map[string]string `json:"headers"`
	Command               *string           `json:"command"`
	Args                  []string          `json:"args"`
	Env                   map[string]string `json:"env"`
}

// DecodeInstalledMCPConfigJSON 严格解码 Runtime 落盘形态的 mcp.json。
// 服务端与 APM 都按闭集拒绝未知字段；schema_version 可省略，出现时必须是 1。
func DecodeInstalledMCPConfigJSON(contents []byte) (InstalledMCPConfig, error) {
	var wire installedMCPWire
	if err := jsonstrict.Decode(contents, &wire, true); err != nil {
		return InstalledMCPConfig{}, err
	}
	config := InstalledMCPConfig{}
	if wire.SchemaVersion != nil {
		config.SchemaVersion = *wire.SchemaVersion
	}
	if wire.DisplayName != nil {
		config.DisplayName = strings.TrimSpace(*wire.DisplayName)
	}
	if wire.Transport != nil {
		config.Transport = *wire.Transport
	}
	config.TimeoutSeconds = wire.TimeoutSeconds
	config.StartupTimeoutSeconds = wire.StartupTimeoutSeconds
	if wire.URL != nil {
		config.URL = strings.TrimSpace(*wire.URL)
	}
	config.Headers = wire.Headers
	if wire.Command != nil {
		config.Command = strings.TrimSpace(*wire.Command)
	}
	config.Args = wire.Args
	config.Env = wire.Env
	if err := config.Validate(); err != nil {
		return InstalledMCPConfig{}, err
	}
	return config, nil
}

// Validate 校验落盘配置的判别联合：传输方式决定允许哪些连接字段。
func (config InstalledMCPConfig) Validate() error {
	if config.SchemaVersion != 0 && config.SchemaVersion != MCPInstalledSchemaVersion {
		return fmt.Errorf("schema_version %d: %w", config.SchemaVersion, ErrInvalidInstalledMCP)
	}
	for name, value := range map[string]*float64{
		"timeout_seconds":         config.TimeoutSeconds,
		"startup_timeout_seconds": config.StartupTimeoutSeconds,
	} {
		if value == nil {
			continue
		}
		if math.IsNaN(*value) || math.IsInf(*value, 0) || *value <= 0 {
			return fmt.Errorf("%s must be positive: %w", name, ErrInvalidInstalledMCP)
		}
	}
	switch config.Transport {
	case MCPInstalledTransportStdio:
		if config.Command == "" {
			return fmt.Errorf("stdio requires command: %w", ErrInvalidInstalledMCP)
		}
		if config.URL != "" || len(config.Headers) != 0 {
			return fmt.Errorf("stdio forbids url and headers: %w", ErrInvalidInstalledMCP)
		}
	case MCPInstalledTransportStreamableHTTP, MCPInstalledTransportSSE:
		if config.URL == "" {
			return fmt.Errorf("%s requires url: %w", config.Transport, ErrInvalidInstalledMCP)
		}
		if config.Command != "" || len(config.Args) != 0 || len(config.Env) != 0 {
			return fmt.Errorf("%s forbids command, args and env: %w", config.Transport, ErrInvalidInstalledMCP)
		}
		if !strings.Contains(config.URL, "${") {
			parsed, err := url.Parse(config.URL)
			if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
				return fmt.Errorf("url %q must be http(s): %w", config.URL, ErrInvalidInstalledMCP)
			}
		}
	case "":
		return fmt.Errorf("transport is required: %w", ErrInvalidInstalledMCP)
	default:
		return fmt.Errorf("transport %q must be stdio, streamable-http or sse: %w", config.Transport, ErrInvalidInstalledMCP)
	}
	return nil
}
