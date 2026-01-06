package config

import (
	"fmt"
	"strings"
)

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	var msgs []string
	for _, err := range e {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// Validate performs comprehensive configuration validation
func (c *Config) Validate() error {
	var errors ValidationErrors

	// Validate Server configuration
	errors = append(errors, c.validateServer()...)

	// Validate Logging configuration
	errors = append(errors, c.validateLogging()...)

	// Validate Ceph configuration
	errors = append(errors, c.validateCeph()...)

	// Validate Shutdown configuration
	errors = append(errors, c.validateShutdown()...)

	if len(errors) > 0 {
		return errors
	}
	return nil
}

// validateServer validates server-specific configuration
func (c *Config) validateServer() []ValidationError {
	var errors []ValidationError

	if c.Server.Name == "" {
		errors = append(errors, ValidationError{
			Field:   "server.name",
			Message: "server name is required",
		})
	}

	if c.Server.Version == "" {
		errors = append(errors, ValidationError{
			Field:   "server.version",
			Message: "server version is required",
		})
	}

	return errors
}

// validateLogging validates logging configuration
func (c *Config) validateLogging() []ValidationError {
	var errors []ValidationError

	// Validate log level
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[c.Logging.Level] {
		errors = append(errors, ValidationError{
			Field:   "logging.level",
			Message: "must be one of: debug, info, warn, error",
		})
	}

	// Validate log format
	validFormats := map[string]bool{
		"json": true,
		"text": true,
	}
	if !validFormats[c.Logging.Format] {
		errors = append(errors, ValidationError{
			Field:   "logging.format",
			Message: "must be one of: json, text",
		})
	}

	return errors
}

// validateCeph validates Ceph-specific configuration
func (c *Config) validateCeph() []ValidationError {
	var errors []ValidationError

	// Validate monitors
	if len(c.Ceph.Monitors) == 0 {
		errors = append(errors, ValidationError{
			Field:   "ceph.monitors",
			Message: "at least one monitor address is required",
		})
	}

	// Validate monitor address format (should be host:port)
	for i, mon := range c.Ceph.Monitors {
		if !strings.Contains(mon, ":") {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("ceph.monitors[%d]", i),
				Message: fmt.Sprintf("invalid monitor address format: %s (expected host:port)", mon),
			})
		}
	}

	// Validate client ID
	if c.Ceph.ClientID == "" {
		errors = append(errors, ValidationError{
			Field:   "ceph.client_id",
			Message: "client ID is required",
		})
	}

	// ConfigFile and KeyringPath can be empty (will use Ceph defaults)
	// DefaultPool can be empty

	return errors
}

// validateShutdown validates shutdown configuration
func (c *Config) validateShutdown() []ValidationError {
	var errors []ValidationError

	if c.Shutdown.Timeout <= 0 {
		errors = append(errors, ValidationError{
			Field:   "shutdown.timeout",
			Message: "timeout must be greater than 0",
		})
	}

	return errors
}
