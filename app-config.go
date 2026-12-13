package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-common/util"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	"github.com/mario-imperato/r3ng-common/linkedservices"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
)

var DefaultCfg = Config{
	Log: LogConfig{
		Level:      -1,
		EnableJSON: false,
	},
	App: AppConfig{
		Http: httpsrv.Config{
			BindAddress:     httpsrv.DefaultBindAddress,
			ListenPort:      httpsrv.DefaultListenPort,
			ShutdownTimeout: httpsrv.DefaultShutdownTimeout,
			ServerMode:      httpsrv.DefaultServerMode,
			ServerCtx: httpsrv.ServerContextCfg{
				Path: httpsrv.DefaultContextPath,
			},
		},
		/*
			MwRegistry: &middleware.MwHandlerRegistryConfig{
				ErrCfg: &middleware.ErrorHandlerConfig{
					DiscloseErrorInfo: middleware.MiddlewareErrorDefaultDiscoleInfo,
				},
				MetricsCfg: &middleware.PromHttpMetricsHandlerConfig{
					Namespace:  "r3ng",
					Subsystem:  "apicore",
					Collectors: nil,
				},
				TraceCfg: &middleware.TracingHandlerConfig{
					Alphabet: middleware.MiddlewareTracingDefaultAlphabet,
					SpanTag:  middleware.MiddlewareTracingDefaultSpanTag,
					Header:   middleware.MiddlewareTracingDefaultHeader,
				},
			},
			Services: nil,
		*/
	},
}

type Config struct {
	Log LogConfig `yaml:"log"`
	App AppConfig `yaml:"config"`
}

type LogConfig struct {
	Level      int  `yaml:"level"`
	EnableJSON bool `yaml:"enablejson"`
}

type AppConfig struct {
	Http       httpsrv.Config         `yaml:"http" mapstructure:"http" json:"http"`
	MwRegistry *MiddlewareConfig      `yaml:"mw-handler-registry" mapstructure:"mw-handler-registry" json:"mw-handler-registry"`
	Services   *linkedservices.Config `yaml:"linked-services" mapstructure:"linked-services" json:"linked-services"`
}

// Default config file.
//
//go:embed config.yml
var projectConfigFile []byte

const ConfigFileEnvVar = "R3NG_API_CMS_CFG_FILE_PATH"
const (
	DateFormat         = "2006-01-02"
	DateTimeFormat     = "2006-01-02 15:04:05"
	DateTimeZoneFormat = "2006-01-02T15:04:05.999Z07:00"
)

func ReadConfig() (*Config, error) {

	configPath := os.Getenv(ConfigFileEnvVar)
	var cfgContent []byte
	var err error
	if configPath != "" {
		if _, err = os.Stat(configPath); err == nil {
			log.Info().Str("cfg-file-name", configPath).Msg("reading config")
			cfgContent, err = util.ReadFileAndResolveEnvVars(configPath)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf("the %s env variable has been set but no file cannot be found at %s", ConfigFileEnvVar, configPath)
		}
	} else {
		log.Warn().Msgf("The config path variable %s has not been set. Reverting to bundled configuration", ConfigFileEnvVar)
		cfgContent = util.ResolveConfigValueToByteArray(projectConfigFile)

		// return nil, fmt.Errorf("the config path variable %s has not been set; please set", ConfigFileEnvVar)
	}

	cfg := DefaultCfg
	err = yaml.Unmarshal(cfgContent, &cfg)
	if err != nil {
		log.Fatal().Err(err).Send()
	}

	if !cfg.Log.EnableJSON {
		zerolog.TimeFieldFormat = DateTimeZoneFormat
		output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: DateTimeZoneFormat}
		output.FormatFieldName = func(i interface{}) string {
			return fmt.Sprintf("%s:", i)
		}
		log.Logger = zerolog.New(output).With().Timestamp().Logger()
	} else {
		zerolog.TimeFieldFormat = DateTimeZoneFormat
	}

	zerolog.SetGlobalLevel(zerolog.Level(cfg.Log.Level))

	return &cfg, nil
}
