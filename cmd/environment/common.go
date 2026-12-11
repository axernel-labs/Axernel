package environment

import (
	"fmt"

	"github.com/axernel-labs/axernel/internal/config"
)

const (
	DevelopmentEnvironment = "DEVELOPMENT"
	ProductionEnvironment  = "PRODUCTION"
)

func LoadEnv() (EnvImpl, error) {
	name, _ := config.EnvAxernelEnv.Lookup()
	switch name {
	case DevelopmentEnvironment, ProductionEnvironment:
		return newEnvironment(name), nil
	default:
		return nil, fmt.Errorf("unsupported application environment %q", name)
	}
}
