package card

import (
	"fmt"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-http-srv/httpsrv"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-api-cms/api/card/internal"
	"github.com/mario-imperato/r3ng-api-cms/api/fileupload"
	"github.com/mario-imperato/r3ng-api-cms/api/middleware"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
)

const (
	ApiCorePathGroupDomains = "/cms/:hostDomain/:hostSite/:hostScope/:hostLang/cards"

	BidParam         = "bid"
	PictureRoleParam = "role"
	FileSetIdParam   = "fileSetId"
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
				Name:          "query cards",
				Path:          "",
				Method:        http.MethodGet,
				RouteHandlers: []httpsrv.H{queryCards()},
			},
			{
				Name:          "new card",
				Path:          "",
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postCard()},
			},
			{
				Name:          "get card",
				Path:          fmt.Sprintf(":%s", BidParam),
				Method:        http.MethodGet,
				RouteHandlers: []httpsrv.H{getCard()},
			},
			{
				Name:          "put card info-generali",
				Path:          fmt.Sprintf(":%s/info-generali", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardInfoGenerali()},
			},
			{
				Name:          "put card text-content",
				Path:          fmt.Sprintf(":%s/text-content", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardTextContent()},
			},
			{
				Name:          "post card picture",
				Path:          fmt.Sprintf(":%s/picture", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postCardPicture()},
			},
			{
				Name:          "post gallery file",
				Path:          fmt.Sprintf(":%s/gallery-pictures", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postGalleryPicture()},
			},
			{
				Name:          "delete all gallery",
				Path:          fmt.Sprintf(":%s/gallery-pictures", BidParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deleteAllGalleryPictures()},
			},
			{
				Name:          "delete gallery file",
				Path:          fmt.Sprintf(":%s/gallery-pictures/:%s", BidParam, FileSetIdParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deleteGalleryPicture()},
			},
		},
	})

	return gs
}

func queryCards() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "query-cards"

		qo := card.QueryOptions{}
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

func postCard() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "new-card"

		req, err := internal.BindPostCardRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PostCard(c, reqEnv.Domain, reqEnv.Site, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func getCard() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "get-card"

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		crd, err := internal.GetCard(reqEnv.Domain, reqEnv.Site, bid)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, crd)
	}
}

func putCardInfoGenerali() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-card-info-generali"

		req, err := internal.BindPutCardInfoGeneraliRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PutCardInfoGenerali(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putCardTextContent() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-card-text-content"

		req, err := internal.BindPutCardTextContentRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PutCardTextContent(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func postCardPicture() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-card-picture"

		category := "card-pics"
		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := fileupload.BindPostFileRequest(c, reqEnv, category, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		log.Info().Interface("file-dto", req.Metadata).Msg(semLogContext)
		f, err := internal.PostCardPicture(c, reqEnv.Domain, reqEnv.Site, bid, "primary", req)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, f)
	}
}

func postGalleryPicture() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-gallery-picture"

		category := "card-gallery"
		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := fileupload.BindPostFileRequest(c, reqEnv, category, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		log.Info().Interface("file-dto", req.Metadata).Msg(semLogContext)
		f, err := internal.PostCardGalleryPicture(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, f)
	}
}

func deleteGalleryPicture() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-gallery-picture"

		bid := c.Param(BidParam)
		fileSetId := c.Param(FileSetIdParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		err := internal.DeleteCardGalleryPicture(c, reqEnv.Domain, reqEnv.Site, bid, fileSetId)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, http.StatusText(http.StatusOK))
	}
}

func deleteAllGalleryPictures() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-all-gallery-pictures"

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		err := internal.DeleteAllCardGalleryPictures(c, reqEnv.Domain, reqEnv.Site, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, http.StatusText(http.StatusOK))
	}
}
