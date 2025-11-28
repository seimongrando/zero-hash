package config

// Conf holds environment configuration values.
type Conf struct {
	Env           string `mapstructure:"ENV"`
	DBDriver      string `mapstructure:"DB_DRIVER"`
	DBDsn         string `mapstructure:"DB_DSN"`
	WebServerPort string `mapstructure:"WEB_SERVER_PORT"`
}
