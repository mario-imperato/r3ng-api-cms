package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api"
	"github.com/mario-imperato/r3ng-store/store/system/user"
	"github.com/rs/zerolog/log"
)

func RequestEnvResolver(requiredApiKey string) httpsrv.H {

	const semLogContext = "api-core-mw::request-api-env-resolver"

	return func(c *gin.Context) {

		env, ok := extractApiEnvFromContext(c, requiredApiKey)
		if !ok {
			c.AbortWithError(http.StatusBadRequest, errors.New("bad request"))
			return
		}

		lks, err := mongolks.GetLinkedService(context.Background(), mongolks.MongoDbDefaultInstanceName)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			systemError(c, err)
			return
		}

		env, ok = validateApiRequestFromStore(lks, env)
		if !ok {
			log.Error().Err(err).Msg(semLogContext)
			c.AbortWithError(http.StatusBadRequest, errors.New("bad request"))
			return
		}

		SetRequestEnvironmentInContext(c, env)
	}
}

func extractApiEnvFromContext(c *gin.Context, requiredApiKey string) (ReqEnv, bool) {

	const semLogContext = "api-core-mw::extract-api-env-from-context"

	env := ReqEnv{
		Domain: c.Param(api.HostDomainUrlParam),
		Site:   c.Param(api.HostSiteUrlParam),
		Lang:   c.Param(api.HostLangUrlParam),
		AuthInfo: AuthInfo{
			ApiKey:   c.Request.Header.Get(api.ApiKeyHeaderName),
			Sid:      c.Request.Header.Get(api.SidHeaderName),
			UserId:   c.Request.Header.Get(api.UserHeaderUserId),
			Nickname: c.Request.Header.Get(api.UserHeaderNickName),
		},
	}

	userObj := c.Request.Header.Get(api.UserHeader)
	if userObj != "" {
		var u user.User
		err := json.Unmarshal([]byte(userObj), &u)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
		} else {
			env.AuthInfo.User = u
		}
	}

	env.ReqType = resolveApiRequestType(env.Domain, env.Site, env.Lang)

	return env, env.IsValid(requiredApiKey)
}

// resolveRequestType syntax level resolution. doesn't check if domain or site do really exist.
func resolveApiRequestType(domain, site, lang string) api.ReqType {

	at := api.ReqTypeDomains
	if domain != api.UnassignedTargetDomain {
		if site != api.UnassignedTargetSite {
			at = api.ReqTypeSite
		} else {
			at = api.ReqTypeDomain
		}
	} else if site != api.UnassignedTargetSite {
		at = api.ReqTypeMalformed
	}

	return at
}

func validateApiRequestFromStore(lks *mongolks.LinkedService, env ReqEnv) (ReqEnv, bool) {
	const semLogContext = "api-core-mw::validate-env-from-store"
	return env, true
}
