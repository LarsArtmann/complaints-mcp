package config_test

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/config"
	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestLoadFromEnv(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		flags     config.FlagValues
		wantDir   string
		wantAgent string
		wantLevel slog.Level
	}{
		{
			name:      "defaults when nothing is set",
			wantDir:   config.DefaultDataDir(),
			wantAgent: domain.DefaultAgent,
			wantLevel: slog.LevelWarn,
		},
		{
			name: "env beats default",
			env: map[string]string{
				"COMPLAINTS_MCP_DATA_DIR":  "/tmp/env-dir",
				"COMPLAINTS_MCP_AGENT":     "env-agent",
				"COMPLAINTS_MCP_LOG_LEVEL": "info",
			},
			wantDir:   "/tmp/env-dir",
			wantAgent: "env-agent",
			wantLevel: slog.LevelInfo,
		},
		{
			name: "flag beats env",
			env: map[string]string{
				"COMPLAINTS_MCP_DATA_DIR":  "/tmp/env-dir",
				"COMPLAINTS_MCP_AGENT":     "env-agent",
				"COMPLAINTS_MCP_LOG_LEVEL": "info",
			},
			flags: config.FlagValues{
				DataDir:  "/tmp/flag-dir",
				Agent:    "flag-agent",
				LogLevel: "debug",
			},
			wantDir:   "/tmp/flag-dir",
			wantAgent: "flag-agent",
			wantLevel: slog.LevelDebug,
		},
	}

	for _, tt := range tests {
		for key, value := range tt.env {
			t.Setenv(key, value)
		}

		got, err := config.Load(tt.flags)
		if err != nil {
			t.Fatalf("%s: Load() error = %v", tt.name, err)
		}

		if got.DataDir != tt.wantDir {
			t.Errorf("%s: DataDir = %q, want %q", tt.name, got.DataDir, tt.wantDir)
		}

		if got.Agent != tt.wantAgent {
			t.Errorf("%s: Agent = %q, want %q", tt.name, got.Agent, tt.wantAgent)
		}

		if got.LogLevel != tt.wantLevel {
			t.Errorf("%s: LogLevel = %v, want %v", tt.name, got.LogLevel, tt.wantLevel)
		}

		if !filepath.IsAbs(got.DataDir) {
			t.Errorf("%s: DataDir = %q, want absolute", tt.name, got.DataDir)
		}
	}

	t.Setenv("COMPLAINTS_MCP_LOG_LEVEL", "bogus")

	_, err := config.Load(config.FlagValues{})
	if err == nil || !strings.Contains(err.Error(), "COMPLAINTS_MCP_LOG_LEVEL") {
		t.Errorf("Load() error = %v, want containing COMPLAINTS_MCP_LOG_LEVEL", err)
	}

	long := strings.Repeat("a", 101)

	t.Setenv("COMPLAINTS_MCP_AGENT", long)

	_, err = config.Load(config.FlagValues{})
	if err == nil {
		t.Fatal("Load() = nil error, want error")
	}

	if !strings.Contains(err.Error(), "COMPLAINTS_MCP_AGENT") {
		t.Errorf("error = %q, want source COMPLAINTS_MCP_AGENT", err.Error())
	}
}

func TestLoadRelativeDataDirBecomesAbsolute(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	got, err := config.Load(config.FlagValues{DataDir: "relative/dir"})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if want := filepath.Join(dir, "relative/dir"); got.DataDir != want {
		t.Errorf("DataDir = %q, want %q", got.DataDir, want)
	}
}

func TestLoadWhitespaceFlagValueIsError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		flags config.FlagValues
	}{
		{name: "data dir", flags: config.FlagValues{DataDir: "   "}},
		{name: "agent", flags: config.FlagValues{Agent: " \t "}},
		{name: "log level", flags: config.FlagValues{LogLevel: " \n "}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if _, err := config.Load(tt.flags); err == nil {
				t.Errorf("Load(%v) = nil error, want error", tt.flags)
			}
		})
	}
}

func TestLoadAgentValidation(t *testing.T) {
	t.Parallel()

	t.Run("flag source named in error", func(t *testing.T) {
		t.Parallel()

		long := strings.Repeat("a", 101)

		_, err := config.Load(config.FlagValues{Agent: long})
		if err == nil {
			t.Fatal("Load() = nil error, want error")
		}

		if !strings.Contains(err.Error(), "--agent") {
			t.Errorf("error = %q, want source --agent", err.Error())
		}
	})

	t.Run("value is trimmed", func(t *testing.T) {
		t.Parallel()

		got, err := config.Load(config.FlagValues{Agent: "  crush  "})
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if got.Agent != "crush" {
			t.Errorf("Agent = %q, want crush", got.Agent)
		}
	})
}

func TestLoadLogLevelTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input     string
		want      slog.Level
		wantError string
	}{
		{input: "DEBUG", want: slog.LevelDebug},
		{input: " info ", want: slog.LevelInfo},
		{input: "Warn", want: slog.LevelWarn},
		{input: "ERROR", want: slog.LevelError},
		{input: "verbose", wantError: "must be one of debug, info, warn, error"},
		{input: "1", wantError: "must be one of debug, info, warn, error"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := config.Load(config.FlagValues{LogLevel: tt.input})
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Errorf("Load() error = %v, want containing %q", err, tt.wantError)
				}

				return
			}

			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if got.LogLevel != tt.want {
				t.Errorf("LogLevel = %v, want %v", got.LogLevel, tt.want)
			}
		})
	}
}

func TestLoadLogLevelSourceInError(t *testing.T) {
	t.Parallel()

	t.Run("flag source", func(t *testing.T) {
		t.Parallel()

		_, err := config.Load(config.FlagValues{LogLevel: "bogus"})
		if err == nil || !strings.Contains(err.Error(), "--log-level") {
			t.Errorf("Load() error = %v, want containing --log-level", err)
		}
	})
}

func TestDefaultDataDir(t *testing.T) {
	t.Parallel()

	if got := config.DefaultDataDir(); !strings.HasSuffix(got, "complaints-mcp") {
		t.Errorf("DefaultDataDir() = %q, want suffix complaints-mcp", got)
	}
}

func TestNewLogger(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load(config.FlagValues{LogLevel: "warn"})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	var buf bytes.Buffer

	logger := cfg.NewLogger(&buf)

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")

	if !strings.Contains(buf.String(), "warn message") {
		t.Errorf("buffer = %q, want containing warn message", buf.String())
	}

	if strings.Contains(buf.String(), "debug message") {
		t.Errorf("buffer = %q, want debug message dropped", buf.String())
	}

	if strings.Contains(buf.String(), "info message") {
		t.Errorf("buffer = %q, want info message dropped", buf.String())
	}
}
