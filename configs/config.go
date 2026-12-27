package configs

import (
	"time"

	"github.com/dangngochoainam/gopkg/confighelper"
)

// yaml format. Tuning values only: the database address and credentials have no
// default, so a missing one stops the service instead of pointing it elsewhere.
var defaultConfig = []byte(`
log_level: info
grpc_port: 50060
admin_port: 50061
shutdown_drain_delay: 5s
shutdown_timeout: 25s
database_postgres:
  schema: public
  logging_enabled: true
http_client:
  timeout: 30s
  max_idle_conns: 100
  max_idle_conns_per_host: 10
  max_conns_per_host: 100
  max_retries: 3
  retry_initial_delay: 100ms
  retry_max_delay: 10s
  retry_multiplier: 2.0
  max_response_body_size: 10485760

`)

type (
	Config struct {
		LogLevel string `mapstructure:"log_level" validate:"oneof=debug info warn error"`
		GrpcPort uint32 `mapstructure:"grpc_port" validate:"port"`
		// AdminPort carries probes and metrics only. It is never an ingress
		// target: business traffic reaches this service over gRPC, through
		// gm-gateway. See docs/service-ports.md.
		AdminPort uint32 `mapstructure:"admin_port" validate:"port,nefield=GrpcPort"`
		// ShutdownDrainDelay is how long the process keeps serving after
		// readiness fails, so Kubernetes can drop it from the endpoint list
		// before the listener closes.
		ShutdownDrainDelay time.Duration     `mapstructure:"shutdown_drain_delay" validate:"gte=0"`
		ShutdownTimeout    time.Duration     `mapstructure:"shutdown_timeout" validate:"gt=0"`
		DatabasePostgres   SqlDatabaseConfig `mapstructure:"database_postgres"`
		HttpClientConfig   HttpClientConfig  `mapstructure:"http_client"`
	}

	SqlDatabaseConfig struct {
		Host           string              `mapstructure:"host" validate:"required"`
		Port           uint32              `mapstructure:"port" validate:"required,port"`
		Database       string              `mapstructure:"database" validate:"required"`
		Schema         string              `mapstructure:"schema" validate:"required"`
		Username       string              `mapstructure:"username" validate:"required"`
		Password       confighelper.Secret `mapstructure:"password" validate:"required"`
		LoggingEnabled bool                `mapstructure:"logging_enabled"`
		AutoMigration  bool                `mapstructure:"auto_migration"`
	}

	HttpClientConfig struct {
		Timeout             time.Duration `mapstructure:"timeout" validate:"gt=0"`
		MaxIdleConns        int           `mapstructure:"max_idle_conns"`
		MaxIdleConnsPerHost int           `mapstructure:"max_idle_conns_per_host"`
		MaxConnsPerHost     int           `mapstructure:"max_conns_per_host"`
		MaxRetries          int           `mapstructure:"max_retries" validate:"gte=0"`
		RetryInitialDelay   time.Duration `mapstructure:"retry_initial_delay"`
		RetryMaxDelay       time.Duration `mapstructure:"retry_max_delay"`
		RetryMultiplier     float64       `mapstructure:"retry_multiplier"`
		MaxResponseBodySize int64         `mapstructure:"max_response_body_size" validate:"gt=0"`
	}
)

func LoadConfig() (*Config, error) {
	configMap := &Config{}

	err := confighelper.Load(configMap, defaultConfig)
	if err != nil {
		return nil, err
	}

	return configMap, nil
}
