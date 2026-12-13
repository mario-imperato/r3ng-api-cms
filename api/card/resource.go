package card

import (
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-api-cms/api/card/internal"
	"github.com/mario-imperato/r3ng-api-core/api/middleware"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
)

const (
	ApiCorePathGroupDomains = "/cms/:hostDomain/:hostSite/:hostScope/:hostLang/cards"
)

func init() {
	const semLogContext = "api-core-site::site-init"
	log.Info().Msg(semLogContext)
	ra := httpsrv.GetApp()
	ra.RegisterGFactory(registerGroups)
}

func registerGroups(srvCtx httpsrv.ServerContext) []httpsrv.G {
	const semLogContext = "api-core-domains::register-groups"

	var apiKey string
	if v, ok := srvCtx.GetConfig("api-key"); !ok {
		log.Error().Msg(semLogContext + " - api-key is missing")
	} else {
		if apiKey, ok = v.(string); !ok {
			log.Error().Msg(semLogContext + " - api-key is not a string")
		}
	}

	log.Info().Str("api-key", apiKey).Msg(semLogContext)

	gs := make([]httpsrv.G, 0, 2)

	gs = append(gs, httpsrv.G{
		Name:        "Api Domains",
		Path:        ApiCorePathGroupDomains,
		UseSysMw:    true,
		Middlewares: []httpsrv.H{middleware.RequestEnvResolver(apiKey)},
		Resources: []httpsrv.R{
			{
				Name:          "list of cards",
				Path:          "",
				Method:        http.MethodGet,
				RouteHandlers: []httpsrv.H{getCards()},
			},
		},
	})

	return gs
}

func getCards() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "get-cards"

		qo := card.QueryOptions{}
		err := c.ShouldBindQuery(&qo)
		if err != nil {
			if err != nil {
				apiutil.SystemError(c, err)
				return
			}
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)
		qr, err := internal.GetCards(reqEnv.Domain, reqEnv.Site, &qo)
		if err != nil {
			apiutil.SystemError(c, err)
			return
		}

		c.JSON(http.StatusOK, qr)
	}
}
