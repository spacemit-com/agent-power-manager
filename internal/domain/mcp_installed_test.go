package domain_test

import (
	"strings"
	"testing"

	"apm/internal/domain"
)

// installedMCPExample 取自设备上真实的 <root>/mcps/mcp.nws/mcp.json。
const installedMCPExample = `{
  "display_name": "nws",
  "transport": "streamable-http",
  "timeout_seconds": 30.0,
  "startup_timeout_seconds": 120.0,
  "url": "https://nws.caseyjhand.com/mcp"
}`

func TestDecodeInstalledMCPConfigAcceptsRuntimeDocument(t *testing.T) {
	config, err := domain.DecodeInstalledMCPConfigJSON([]byte(installedMCPExample))
	if err != nil {
		t.Fatalf("DecodeInstalledMCPConfigJSON() error = %v", err)
	}
	if config.DisplayName != "nws" {
		t.Fatalf("DisplayName = %q, want nws", config.DisplayName)
	}
	if config.Transport != domain.MCPInstalledTransportStreamableHTTP {
		t.Fatalf("Transport = %q, want streamable-http", config.Transport)
	}
	if config.URL != "https://nws.caseyjhand.com/mcp" {
		t.Fatalf("URL = %q", config.URL)
	}
	if config.TimeoutSeconds == nil || *config.TimeoutSeconds != 30 {
		t.Fatalf("TimeoutSeconds = %v, want 30", config.TimeoutSeconds)
	}
}

func TestDecodeInstalledMCPConfigAcceptsSchemaVersionOne(t *testing.T) {
	body := `{"schema_version":1,"display_name":"x","transport":"sse","url":"https://example.com/mcp"}`
	if _, err := domain.DecodeInstalledMCPConfigJSON([]byte(body)); err != nil {
		t.Fatalf("schema_version 1 must be accepted: %v", err)
	}
}

func TestDecodeInstalledMCPConfigRejectsSubmissionShape(t *testing.T) {
	cases := map[string]string{
		"schema_version 2": `{"schema_version":2,"display_name":"x","transport":"streamable-http","url":"https://example.com/mcp"}`,
		"http transport":   `{"display_name":"x","transport":"http","url":"https://example.com/mcp"}`,
		"definition":       `{"display_name":"x","transport":"streamable-http","url":"https://example.com/mcp","definition":{}}`,
		"name identity":    `{"name":"x","transport":"streamable-http","url":"https://example.com/mcp"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := domain.DecodeInstalledMCPConfigJSON([]byte(body)); err == nil {
				t.Fatalf("want %s rejected, got nil error", name)
			}
		})
	}
}

func TestDecodeInstalledMCPConfigRejectsMissingFields(t *testing.T) {
	cases := map[string]string{
		"no transport":     `{"display_name":"x","url":"https://example.com/mcp"}`,
		"stdio no command": `{"display_name":"x","transport":"stdio"}`,
		"http no url":      `{"display_name":"x","transport":"streamable-http"}`,
		"stdio with url":   `{"transport":"stdio","command":"srv","url":"https://example.com/mcp"}`,
		"zero timeout":     `{"transport":"streamable-http","url":"https://example.com/mcp","timeout_seconds":0}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := domain.DecodeInstalledMCPConfigJSON([]byte(body))
			if err == nil {
				t.Fatalf("want %s rejected, got nil error", name)
			}
			if !strings.Contains(err.Error(), "invalid installed MCP config") {
				t.Fatalf("error = %v, want ErrInvalidInstalledMCP", err)
			}
		})
	}
}
