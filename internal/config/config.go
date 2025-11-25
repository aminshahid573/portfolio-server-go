package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const defaultConfigPath = "./config/local.yaml"

var configFlag = flag.String("config", "", "path to the configuration file")

type Config struct {
	Database   DatabaseConfig   `yaml:"database"   env-prefix:"DB_"`
	Migrations MigrationsConfig `yaml:"migrations"`
	Server     ServerConfig     `yaml:"server"     env-prefix:"SERVER_"`
	Admin      AdminConfig      `yaml:"admin"`
}

type DatabaseConfig struct {
	Driver            string        `yaml:"driver"              env:"DRIVER"                 env-default:"sqlite3"`
	DSN               string        `yaml:"dsn"                 env:"DSN"                    env-required:"true"`
	MaxOpenConns      int           `yaml:"max_open_conns"      env:"MAX_OPEN_CONNS"         env-default:"25"`
	MaxIdleConns      int           `yaml:"max_idle_conns"      env:"MAX_IDLE_CONNS"         env-default:"5"`
	ConnMaxLifetime   time.Duration `yaml:"conn_max_lifetime"   env:"CONN_MAX_LIFETIME"      env-default:"5m"`
	EnableForeignKeys bool          `yaml:"enable_foreign_keys" env:"ENABLE_FOREIGN_KEYS"    env-default:"true"`
	JournalMode       string        `yaml:"journal_mode"        env:"JOURNAL_MODE"           env-default:"WAL"`
	Synchronous       string        `yaml:"synchronous"         env:"SYNCHRONOUS"            env-default:"NORMAL"`
	CacheSize         int           `yaml:"cache_size"          env:"CACHE_SIZE"             env-default:"2000"`
}

type MigrationsConfig struct {
	Path string `yaml:"path" env:"MIGRATIONS_PATH" env-default:"./migrations"`
}

type ServerConfig struct {
	Host              string        `yaml:"host"                env:"HOST"                 env-default:"0.0.0.0"`
	Port              int           `yaml:"port"                env:"PORT"                 env-default:"8080"`
	ReadTimeout       time.Duration `yaml:"read_timeout"        env:"READ_TIMEOUT"         env-default:"5s"`
	WriteTimeout      time.Duration `yaml:"write_timeout"       env:"WRITE_TIMEOUT"        env-default:"5s"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout" env:"READ_HEADER_TIMEOUT"  env-default:"2s"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"        env:"IDLE_TIMEOUT"         env-default:"60s"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"    env:"SHUTDOWN_TIMEOUT"     env-default:"15s"`
}

type AdminConfig struct {
	Username string `yaml:"username" env:"ADMIN_USERNAME"`
	Password string `yaml:"password" env:"ADMIN_PASSWORD"`
}

func Load() (*Config, error) {
	if !flag.Parsed() {
		flag.Parse()
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = *configFlag
	}
	if configPath == "" {
		configPath = defaultConfigPath
	}

	if _, err := os.Stat(configPath); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file does not exist: %s", configPath)
		}
		return nil, fmt.Errorf("failed to access config file %s: %w", configPath, err)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("cannot read config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func (d *DatabaseConfig) GetDSNWithPragmas() string {
	dsn := d.DSN

	pragmas := "?"
	if d.EnableForeignKeys {
		pragmas += "_foreign_keys=1&"
	}

	if d.JournalMode != "" {
		pragmas += "_journal_mode=" + d.JournalMode + "&"
	}
	if d.Synchronous != "" {
		pragmas += "_synchronous=" + d.Synchronous + "&"
	}
	if d.CacheSize > 0 {
		pragmas += fmt.Sprintf("cache_size=%d&", d.CacheSize)
	}

	// Remove trailing '&' or '?'
	if pragmas[len(pragmas)-1] == '&' {
		pragmas = pragmas[:len(pragmas)-1]
	}
	if pragmas == "?" {
		return dsn
	}

	return dsn + pragmas
}

func (c *Config) Validate() error {
	if c.Database.DSN == "" {
		return fmt.Errorf("database.dsn must be provided")
	}
	if c.Server.Port <= 0 {
		return fmt.Errorf("server.port must be greater than zero")
	}
	if c.Server.Host == "" {
		return fmt.Errorf("server.host must be provided")
	}
	if c.Server.ReadTimeout <= 0 {
		return fmt.Errorf("server.read_timeout must be greater than zero")
	}
	if c.Server.WriteTimeout <= 0 {
		return fmt.Errorf("server.write_timeout must be greater than zero")
	}
	if c.Server.ReadHeaderTimeout <= 0 {
		return fmt.Errorf("server.read_header_timeout must be greater than zero")
	}
	if c.Server.IdleTimeout <= 0 {
		return fmt.Errorf("server.idle_timeout must be greater than zero")
	}
	if c.Server.ShutdownTimeout <= 0 {
		return fmt.Errorf("server.shutdown_timeout must be greater than zero")
	}
	if c.Admin.Username == "" || c.Admin.Password == "" {
		return fmt.Errorf("admin credentials must be provided")
	}
	return nil
}
