package config

import (
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Env      string `required:"true" envconfig:"TASKS_ENV"`
	Server   Server
	Database Database
	Redis    Redis
	Graylog  Graylog
	Sentry   Sentry
}

type Database struct {
	HOST     string `required:"false" envconfig:"TASKS_DATABASE_HOST"`
	User     string `required:"false" envconfig:"TASKS_DATABASE_USER"`
	PASSWORD string `required:"false" envconfig:"TASKS_DATABASE_PASSWORD"`
	NAME     string `required:"false" envconfig:"TASKS_DATABASE_NAME"`
	PORT     string `required:"false" envconfig:"TASKS_DATABASE_PORT"`
}

type Redis struct {
	Addr     string `required:"true" envconfig:"TASKS_REDIS_ADDR"`
	Password string `required:"true" envconfig:"TASKS_REDIS_PASSWORD"`
}

type Sentry struct {
	DSN         string `required:"false" envconfig:"TASKS_SENTRY_DSN"`
	ServiceName string `required:"false" envconfig:"TASKS_SENTRY_SERVICE_NAME"`
	Version     string `required:"false" envconfig:"TASKS_SENTRY_VERSION"`
}

type Graylog struct {
	Format         string `required:"false" envconfig:"TASKS_GRAYLOG_FORMAT"`
	Level          string `required:"false" envconfig:"TASKS_GRAYLOG_LEVEL"`
	NoColor        bool   `required:"false" envconfig:"TASKS_GRAYLOG_NOCOLOR"`
	GraylogAddress string `required:"false" envconfig:"TASKS_GRAYLOG_ADDRESS"`
	ServiceName    string `required:"false" envconfig:"TASKS_GRAYLOG_SERVICE_NAME"`
	Version        string `required:"false" envconfig:"TASKS_GRAYLOG_VERSION"`
	Facility       string `required:"false" envconfig:"TASKS_GRAYLOG_FACILITY"`
}

type Server struct {
	HttpAddress string `required:"true" envconfig:"TASKS_SERVER_HTTP_ADDRESS"`
}

func GetConfig() (Config, error) {
	var c Config
	err := envconfig.Process("TASKS_", &c)
	return c, err
}
