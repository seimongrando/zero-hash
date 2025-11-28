package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// LoadConfig loads environment configuration using viper.
// It looks for .env.<env> in current or parent directories.
func LoadConfig(path string) (*Conf, error) {
	v := viper.New()
	v.SetConfigType("env")
	v.AutomaticEnv()

	env := os.Getenv("ENV")
	if env == "" {
		env = os.Getenv("GO_ENV")
	}
	if env == "" {
		env = "dev" //fallback do dev env
	}

	envFile := fmt.Sprintf(".env.%s", env)

	dir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	found := false
	for dir != "/" {
		testPath := filepath.Join(dir, envFile)
		if _, err := os.Stat(testPath); err == nil {
			v.SetConfigFile(testPath)
			found = true
			break
		}
		dir = filepath.Dir(dir)
	}

	if !found {
		v.SetConfigFile(".env")
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var cfg Conf
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshalling config: %w", err)
	}

	if cfg.Env == "" {
		cfg.Env = env
	}

	return &cfg, nil
}
