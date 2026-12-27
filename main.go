package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-common/util"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-middleware/mwhartracing"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-middleware/mwregistry"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-middleware/mws/mwerror"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-middleware/mws/mwmetrics"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-middleware/mws/mwtracing"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	_ "github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv/resource/health"
	_ "github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv/resource/metrics"
	_ "github.com/mario-imperato/r3ng-api-cms/api/card"
	_ "github.com/mario-imperato/r3ng-api-cms/api/page"
	"github.com/mario-imperato/r3ng-common/linkedservices"
	r3ngStoreVersion "github.com/mario-imperato/r3ng-store/version"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

/*
 * tpm-morphia -collection-def-scan-path ./model -out-dir ./model
 */

//go:embed sha.txt
var sha string

//go:embed VERSION
var version string

// appLogo contains the ASCII splash screen
//
//go:embed app-logo.txt
var appLogo []byte

type MiddlewareConfig struct {
	MwErrorConfig      *mwerror.ErrorHandlerConfig             `yaml:"mw-error,omitempty" mapstructure:"mw-error,omitempty" json:"mw-error,omitempty"`
	MwTracingConfig    *mwtracing.TracingHandlerConfig         `yaml:"mw-tracing,omitempty" mapstructure:"mw-tracing,omitempty" json:"mw-tracing,omitempty"`
	MwHarTracingConfig *mwhartracing.HarTracingHandlerConfig   `yaml:"mw-har-tracing,omitempty" mapstructure:"mw-har-tracing,omitempty" json:"mw-har-tracing,omitempty"`
	MwMetricsConfig    *mwmetrics.PromHttpMetricsHandlerConfig `yaml:"mw-metrics,omitempty" mapstructure:"mw-metrics,omitempty" json:"mw-metrics,omitempty"`
}

func (mwCfg *MiddlewareConfig) ToHandlerCatalogConfig() mwregistry.HandlerCatalogConfig {

	r := make(mwregistry.HandlerCatalogConfig)
	if mwCfg.MwHarTracingConfig != nil {
		r[mwhartracing.HarTracingHandlerId] = mwCfg.MwHarTracingConfig
	}

	if mwCfg.MwErrorConfig != nil {
		r[mwerror.ErrorHandlerId] = mwCfg.MwErrorConfig
	}

	if mwCfg.MwTracingConfig != nil {
		r[mwtracing.TracingHandlerId] = mwCfg.MwTracingConfig
	}

	if mwCfg.MwMetricsConfig != nil {
		r[mwmetrics.MetricsHandlerId] = mwCfg.MwMetricsConfig
	}

	return r
}

func main() {
	const semLogContext = "r3ds9-api-core::main"

	fmt.Println(string(appLogo))
	fmt.Printf("Version: %s\n", version)
	fmt.Printf("Sha: %s\n", sha)
	util.LogEnvVars(zerolog.InfoLevel, "^AWS")

	appCfg, err := ReadConfig()
	if nil != err {
		log.Fatal().Err(err).Msg(semLogContext)
	}

	log.Info().Interface("config", appCfg).Msg("configuration loaded")
	log.Info().Str("store-version", r3ngStoreVersion.VERSION).Msg("initialize stores")
	/*
		err = r3ngStoreSystem.InitStore(0, 0)
		if nil != err {
			log.Fatal().Err(err).Msg(semLogContext)
		}
	*/

	/*
		jc, err := InitGlobalTracer()
		if nil != err {
			log.Fatal().Err(err).Send()
		}
		defer jc.Close()
	*/

	err = linkedservices.InitRegistry(appCfg.App.Services)
	if nil != err {
		log.Fatal().Err(err).Msg(semLogContext + " linked services initialization error")
	}

	if appCfg.App.MwRegistry != nil {
		if err := mwregistry.InitializeHandlerRegistry(appCfg.App.MwRegistry.ToHandlerCatalogConfig(), appCfg.App.Http.MwUse); err != nil {
			log.Fatal().Err(err).Msg(semLogContext)
		}
	}

	// shutdownChannel := make(chan os.Signal, 1)
	// signal.Notify(shutdownChannel, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Info().Msg("Enabling SIGINT e SIGTERM")
	shutdownChannel := make(chan error)
	go func() {
		c := make(chan os.Signal)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		shutdownChannel <- fmt.Errorf("signal received: %v", <-c)
	}()

	var wg sync.WaitGroup

	s, err := httpsrv.NewServer(appCfg.App.Http /* , httpsrv.WithListenPort(9090), httpsrv.WithDocumentRoot("/www", "/tmp", false) */)
	if err != nil {
		log.Fatal().Err(err).Msg(semLogContext)
	}

	if err := s.Start(); err != nil {
		log.Fatal().Err(err).Msg(semLogContext)
	}
	defer s.Stop()

	for !s.IsReady() {
		time.Sleep(time.Duration(500) * time.Millisecond)
	}

	sig := <-shutdownChannel
	log.Debug().Interface("signal", sig).Msg(semLogContext + " got termination signal")

	wg.Wait()
	log.Info().Msg(semLogContext + " terminated...")
}

/*
func InitGlobalTracer() (*tracing.Tracer, error) {
	tracer, err := tracing.NewTracer()
	if err != nil {
		return nil, err
	}

	return tracer, err
}
*/
