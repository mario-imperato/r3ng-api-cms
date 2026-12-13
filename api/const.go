package api

// from r3ds9-apicommon
const (
	HostDomainUrlParam          = "hostDomain"
	HostSiteUrlParam            = "hostSite"
	HostLangUrlParam            = "hostLang"
	HostAppIdUrlParam           = "hostAppId"
	ApiContextUrlParam          = "apiCtx"
	ApiGtwExtraPathInfoUrlParam = "exPathInfo"
)

const (
	ApiKeyHeaderName     = "X-R3NG-Api-Key"
	SidHeaderName        = "X-R3NG-Sid"
	UserHeaderNickName   = "X-User-Nickname"
	UserHeaderUserId     = "X-User-Id"
	UserHeader           = "X-User"
	InvalidateUserHeader = "X-Invalidate-User"
)

type ReqType string

const (
	ReqTypeApi       ReqType = "api"
	ReqTypeDomains   ReqType = "api-root"
	ReqTypeDomain    ReqType = "api-domain"
	ReqTypeSite      ReqType = "api-domain-site"
	ReqTypeMalformed ReqType = "malformed"
	ReqTypeInvalid   ReqType = "invalid"
)

const (
	UnassignedTargetDomain = "root"
	UnassignedTargetSite   = "star"

	ReqTypeUiSiteAppHome        = "req-type-ui-site-app-home"
	ReqTypeUiConsoleSiteAppHome = "req-type-ui-admin-site-app-home"

	// DefaultRouteToRoot it's the hard coded re-route in case of an invalid ui or ui-admin url, or the access to the home.
	// can be overridden in config
	DefaultRouteToRoot = "/ui/" + UnassignedTargetDomain + "/" + UnassignedTargetSite + "/it/app-home"

	// AppsRootFolderContextParam the key name of the config param to hold the path of the Angular apps.
	// should be synched with the static route in the config.
	AppsRootFolderContextParam = "apps-root-folder"

	// RequestEnvironmentGinContextVarName the name used to store ReqEnv object extracted from mw-domain-site
	RequestEnvironmentGinContextVarName = "env"
)
