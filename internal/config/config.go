package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type DatabaseConfig struct {
	DSN            string `mapstructure:"dsn"`
	MaxConnections int    `mapstructure:"max_connections"`
}

type NATSConfig struct {
	URL string `mapstructure:"url"`
}

type RedisConfig struct {
	Addr         string `mapstructure:"addr"`
	StreamPrefix string `mapstructure:"stream_prefix"`
}

type EventBusConfig struct {
	Backend string      `mapstructure:"backend"`
	NATS    NATSConfig  `mapstructure:"nats"`
	Redis   RedisConfig `mapstructure:"redis"`
}

type LiteLLMConfig struct {
	BaseURL           string `mapstructure:"base_url"`
	APIKey            string `mapstructure:"api_key"`
	DefaultChatModel  string `mapstructure:"default_chat_model"`
	DefaultEmbedModel string `mapstructure:"default_embed_model"`
}

type GRPCConfig struct {
	DialTimeout            string `mapstructure:"dial_timeout"`
	MaxConnectionsPerAgent int    `mapstructure:"max_connections_per_agent"`
}

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	EventBus EventBusConfig `mapstructure:"eventbus"`
	LiteLLM  LiteLLMConfig  `mapstructure:"litellm"`
	GRPC     GRPCConfig     `mapstructure:"grpc"`
}

func Load(cfgFile string) (*Config, error) {
	v := viper.New()

	v.SetDefault("server.port", 8080)
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("database.max_connections", 20)
	v.SetDefault("eventbus.backend", "nats")
	v.SetDefault("eventbus.nats.url", "nats://localhost:4222")
	v.SetDefault("eventbus.redis.addr", "localhost:6379")
	v.SetDefault("eventbus.redis.stream_prefix", "ravenpair")
	v.SetDefault("litellm.base_url", "http://localhost:4000")
	v.SetDefault("litellm.default_chat_model", "gpt-4o")
	v.SetDefault("litellm.default_embed_model", "text-embedding-3-small")
	v.SetDefault("grpc.dial_timeout", "10s")
	v.SetDefault("grpc.max_connections_per_agent", 3)

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
		v.AddConfigPath("$HOME/.ravenpair")
	}

	v.SetEnvPrefix("RAVENPAIR")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	return &cfg, nil
}

func DefaultYAML() string {
	return `server:
  port: 8080
  host: "0.0.0.0"

database:
  dsn: "postgres://user:password@localhost:5432/ravenpair?sslmode=disable"
  max_connections: 20

eventbus:
  backend: "nats"
  nats:
    url: "nats://localhost:4222"
  redis:
    addr: "localhost:6379"
    stream_prefix: "ravenpair"

litellm:
  base_url: "http://localhost:4000"
  api_key: "sk-your-key-here"
  default_chat_model: "gpt-4o"
  default_embed_model: "text-embedding-3-small"

grpc:
  dial_timeout: "10s"
  max_connections_per_agent: 3
`
}
