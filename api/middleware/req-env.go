package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api"
	"github.com/mario-imperato/r3ng-store/store/system/user"
	"github.com/rs/zerolog/log"
)

type AuthInfo struct {
	ApiKey   string    `json:"api-key,omitempty" yaml:"api-key,omitempty"`
	Sid      string    `json:"sid,omitempty" yaml:"sid,omitempty"`
	UserId   string    `json:"user-id,omitempty" yaml:"user-id,omitempty"`
	Nickname string    `json:"nickname,omitempty" yaml:"nickname,omitempty"`
	User     user.User `json:"user,omitempty" yaml:"user,omitempty"`
}

type ReqEnv struct {
	ReqType  api.ReqType
	Domain   string
	Site     string
	Lang     string
	AuthInfo AuthInfo
}

func (re ReqEnv) IsMalformed() bool {
	return re.ReqType == api.ReqTypeMalformed
}

func (re ReqEnv) IsInvalid() bool {
	return re.ReqType == api.ReqTypeInvalid
}

func (re ReqEnv) IsValid(requiredApiKey string) bool {

	const semLogContext = "req-env::isValid"
	if re.AuthInfo.ApiKey == "" || re.AuthInfo.Sid == "" || re.AuthInfo.UserId == "" {
		log.Error().Str("api-key", re.AuthInfo.ApiKey).Str("sid", re.AuthInfo.Sid).Str("user", re.AuthInfo.UserId).Msg(semLogContext + " - missing mandatory headers")
		return false
	}

	if re.AuthInfo.ApiKey != requiredApiKey {
		log.Error().Str("actual", re.AuthInfo.ApiKey).Str("wanted", requiredApiKey).Str("sid", re.AuthInfo.Sid).Str("user", re.AuthInfo.UserId).Msg(semLogContext + " - mismatch headers")
		return false
	}

	return re.ReqType != api.ReqTypeInvalid && re.ReqType != api.ReqTypeMalformed
}

func (re ReqEnv) String() string {
	return fmt.Sprintf("[%s] domain: %s, site: %s, lang: %s, appId: %s, extra-path: %s", re.ReqType, re.Domain, re.Site, re.Lang)
}

func (re ReqEnv) Path() string {
	return RequestPath4(re.Domain, re.Site, re.Lang)
}

func (re ReqEnv) AbortRequest(c *gin.Context, redirectUrl string) {
	c.String(http.StatusBadRequest, "Bad Request")
	c.Abort()
}

func RequestPath4(domain, site, lang string) string {
	return fmt.Sprintf("/%s/%s/%s", domain, site, lang)
}
