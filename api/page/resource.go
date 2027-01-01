package card

import (
	"fmt"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-api-cms/api/fileupload"
	"github.com/mario-imperato/r3ng-api-cms/api/middleware"
	"github.com/mario-imperato/r3ng-api-cms/api/page/internal"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/rs/zerolog/log"
)

const (
	ApiCorePathGroupDomains = "/cms/:hostDomain/:hostSite/:hostScope/:hostLang/pages"

	BidParam         = "bid"
	PictureRoleParam = "role"
	FileSetIdParam   = "fileSetId"
)

func init() {
	const semLogContext = internal.SemLogPackageContext + "init"
	log.Info().Msg(semLogContext)
	ra := httpsrv.GetApp()
	ra.RegisterGFactory(registerGroups)
}

func registerGroups(srvCtx httpsrv.ServerContext) []httpsrv.G {
	const semLogContext = internal.SemLogPackageContext + "register-groups"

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
		Name:        "Api Pages",
		Path:        ApiCorePathGroupDomains,
		UseSysMw:    true,
		Middlewares: []httpsrv.H{middleware.RequestEnvResolver(apiKey)},
		Resources: []httpsrv.R{
			{
				Name:          "query pages",
				Path:          "",
				Method:        http.MethodGet,
				RouteHandlers: []httpsrv.H{queryPages()},
			},
			{
				Name:          "new page",
				Path:          "",
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postPage()},
			},
			{
				Name:          "get page",
				Path:          fmt.Sprintf(":%s", BidParam),
				Method:        http.MethodGet,
				RouteHandlers: []httpsrv.H{getPage()},
			},
			{
				Name:          "delete page",
				Path:          fmt.Sprintf(":%s", BidParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deletePage()},
			},
			{
				Name:          "put page info-generali",
				Path:          fmt.Sprintf(":%s/info-generali", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putPageInfoGenerali()},
			},
			{
				Name:          "put page text-content",
				Path:          fmt.Sprintf(":%s/text-content", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putPageTextContent()},
			},
			{
				Name:          "post page picture",
				Path:          fmt.Sprintf(":%s/picture", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postPagePicture()},
			},
		},
	})

	return gs
}

func queryPages() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "query-pages"

		qo := page.QueryOptions{}
		err := c.ShouldBindQuery(&qo)
		if err != nil {
			if err != nil {
				apiutil.SystemError(c, err)
				return
			}
		}

		if qo.Mode == "a" {
			qo.Limit = 0
			qo.Offset = 0
			qo.WithCount = false
			qo.Enabled = true
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)
		qr, err := internal.GetPages(reqEnv.Domain, reqEnv.Site, &qo)
		if err != nil {
			apiutil.SystemError(c, err)
			return
		}

		c.JSON(http.StatusOK, qr)
	}
}

func postPage() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "new-page"

		req, err := internal.BindPostPageRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PostPage(c, reqEnv.Domain, reqEnv.Site, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func getPage() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "get-page"

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		crd, err := internal.GetPage(reqEnv.Domain, reqEnv.Site, bid)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, crd)
	}
}

func deletePage() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-page"
		var err error

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		pg, err := internal.DeletePage(c, reqEnv.Domain, reqEnv.Site, bid)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, pg)
	}
}

func putPageInfoGenerali() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-page-info-generali"

		req, err := internal.BindPutPageInfoGeneraliRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PutPageInfoGenerali(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putPageTextContent() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-page-text-content"

		req, err := internal.BindPutPageTextContentRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PutPageTextContent(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func postPagePicture() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-page-picture"

		category := "page-pics"
		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := fileupload.BindPostFileRequest(c, reqEnv, category, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		log.Info().Interface("file-dto", req.Metadata).Msg(semLogContext)
		f, err := internal.PostPagePicture(c, reqEnv.Domain, reqEnv.Site, bid, "primary", req)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, f)
	}
}
