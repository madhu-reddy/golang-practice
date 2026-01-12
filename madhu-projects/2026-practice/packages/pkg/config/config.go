package config

import (
	"errors"
	"fmt"

	confv3 "github.com/ardanlabs/conf/v3"
)

// ServerConfig is the base config all servers share
type ServerConfig struct {
	LogLevel   string `conf:"default:info,env:LOG_LEVEL"`
	LogFile    string `conf:"env:LOG_FILE"`
	LogConsole bool   `conf:"default:true,env:LOG_CONSOLE"`
	Verbose    bool   `conf:"default:false,env:VERBOSE"`
}

// combinedConfig wraps base + extra config
type combinedConfig[T any] struct {
	AppConfig ServerConfig
	Extra     T
}

// LoadServerConfigWith loads base config plus any extra config struct
func LoadServerConfigWith[T any](appName, version string) (ServerConfig, bool, T, error) {
	var zero T
	var cfg combinedConfig[T]

	_, err := confv3.Parse("", &cfg)
	if err != nil {
		if errors.Is(err, confv3.ErrHelpWanted) {
			//fmt.Fprintln(os.Stdout, help)
			return ServerConfig{}, true, zero, nil
		}
		return ServerConfig{}, false, zero, err
	}

	// Log effective config
	fmt.Printf("Config loaded: LogLevel=%s, Verbose=%v\n", cfg.AppConfig.LogLevel, cfg.AppConfig.Verbose)

	return cfg.AppConfig, false, cfg.Extra, nil
}
