package middleware

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func redirectTo(c *gin.Context, redirectTo string) {
	location := url.URL{Path: redirectTo}
	c.Redirect(http.StatusFound, location.RequestURI())
	c.Abort()
}

func systemError(c *gin.Context, err error) {
	c.String(http.StatusInternalServerError, err.Error())
	c.Abort()
}

func GetRequestEnvironmentFromContext(c *gin.Context) ReqEnv {
	const semLogContext = "api-core-mw::get-request-environment-from-context"

	ctxEnv, _ := c.Get(api.RequestEnvironmentGinContextVarName)

	var zEvt *zerolog.Event
	if ctxEnv == nil {
		ctxEnv = ReqEnv{}
		zEvt = log.Warn()
	} else {
		zEvt = log.Trace()
	}
	zEvt.Interface(api.RequestEnvironmentGinContextVarName, ctxEnv).Msg(semLogContext)
	return ctxEnv.(ReqEnv)
}

func SetRequestEnvironmentInContext(c *gin.Context, env ReqEnv) {
	c.Set(api.RequestEnvironmentGinContextVarName, env)
}

func AddAuthInfo2RequestEnvironment(c *gin.Context, ai AuthInfo) ReqEnv {
	env := GetRequestEnvironmentFromContext(c)
	env.AuthInfo = ai
	c.Set(api.RequestEnvironmentGinContextVarName, env)
	return env
}
