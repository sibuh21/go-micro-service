package config

import (
	"log/slog"

	"github.com/casbin/casbin/v2"
)

type Enforcer struct {
	*casbin.Enforcer
	logger *slog.Logger
}

// NewEnforcer creates a new Casbin enforcer using a policy file (CSV)
func NewEnforcer(log *slog.Logger, policyPath string) (*Enforcer, error) {
	modelPath := "config/model.conf"

	// Create enforcer with local file - casbin handles reading CSV naturally
	enforcer, err := casbin.NewEnforcer(modelPath, policyPath)
	if err != nil {
		log.Error("failed to initialize Casbin enforcer", "error", err)
		return nil, err
	}

	return &Enforcer{
		Enforcer: enforcer,
		logger:   log,
	}, nil
}
