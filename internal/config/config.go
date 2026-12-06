// Package config resolves the settings of the complaints-mcp binary from
// command line flags and environment variables.
package config

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"charm.land/log/v2"
	"github.com/adrg/xdg"
	"github.com/cockroachdb/errors"
	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// AppName is the directory name of the application under the XDG data home.
const AppName = "complaints-mcp"

// EnvPrefix starts the name of every environment variable the binary reads.
const EnvPrefix = "COMPLAINTS_MCP_"

// FlagValues holds the command line flag values. An empty string means the
// flag was not set.
type FlagValues struct {
	DataDir  string // --data-dir
	Agent    string // --agent
	LogLevel string // --log-level
}

// Config is every setting of the binary.
type Config struct {
	DataDir  string     // absolute path of the complaint directory
	Agent    string     // label of the agent that files complaints when the caller does not name itself
	LogLevel slog.Level // minimum level of the log output
}

// DefaultDataDir returns the complaint directory under the XDG data home.
func DefaultDataDir() string {
	return filepath.Join(xdg.DataHome, AppName)
}

// Load resolves the configuration. Precedence per setting: flag, then
// environment variable, then the default.
func Load(flags FlagValues) (Config, error) {
	dataDir, err := resolveDataDir(flags.DataDir)
	if err != nil {
		return Config{}, err
	}

	agent, err := resolveAgent(flags.Agent)
	if err != nil {
		return Config{}, err
	}

	logLevel, err := resolveLogLevel(flags.LogLevel)
	if err != nil {
		return Config{}, err
	}

	return Config{DataDir: dataDir, Agent: agent, LogLevel: logLevel}, nil
}

// resolveSetting picks the value of a setting: the flag when it is set, then
// the environment variable, then the fallback. source names the flag or the
// variable that supplied the value, for error messages.
func resolveSetting(flagValue, flagName, envName, fallback string) (raw, source string) {
	if flagValue != "" {
		return flagValue, flagName
	}

	if envValue, ok := os.LookupEnv(EnvPrefix + envName); ok {
		return envValue, EnvPrefix + envName
	}

	return fallback, flagName
}

// resolveDataDir picks the complaint directory from flag, environment or
// default and makes it absolute.
func resolveDataDir(flag string) (string, error) {
	raw, source := resolveSetting(flag, "--data-dir", "DATA_DIR", DefaultDataDir())

	if strings.TrimSpace(raw) == "" {
		return "", errors.Newf("invalid %s %q: must not be empty", source, raw)
	}

	absolute, err := filepath.Abs(raw)
	if err != nil {
		return "", errors.Wrapf(err, "resolve %s %q", source, raw)
	}

	return absolute, nil
}

// resolveAgent picks the agent label from flag, environment or default and
// validates it.
func resolveAgent(flag string) (string, error) {
	raw, source := resolveSetting(flag, "--agent", "AGENT", domain.DefaultAgent)

	agent, err := domain.ParseAgent(raw)
	if err != nil {
		return "", errors.Newf("invalid %s %s", source, strings.TrimPrefix(err.Error(), "invalid agent "))
	}

	return agent.Get(), nil
}

// resolveLogLevel picks the minimum log level from flag, environment or the
// warn default and validates it.
func resolveLogLevel(flag string) (slog.Level, error) {
	raw, source := resolveSetting(flag, "--log-level", "LOG_LEVEL", "")

	trimmed := strings.TrimSpace(raw)
	if raw != "" && trimmed == "" {
		return 0, errors.Newf("invalid %s %q: must not be empty", source, raw)
	}

	switch strings.ToLower(trimmed) {
	case "":
		return slog.LevelWarn, nil
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, errors.Newf("invalid %s %q: must be one of debug, info, warn, error", source, raw)
	}
}

// NewLogger returns a structured logger for w at the configured level. Logs
// go to stderr in the binary because stdout carries the MCP protocol.
func (c Config) NewLogger(w io.Writer) *slog.Logger {
	return slog.New(log.NewWithOptions(w, log.Options{Level: log.Level(c.LogLevel)}))
}
