package card

import (
	"fmt"
	"net/http"
	"strconv"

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

	BidParam             = "bid"
	PictureRoleParam     = "role"
	FileSetIdParam       = "fileSetId"
	SubArrayOrdinalParam = "subArrayOrdinal"

	QueryParamWithExtendedDomainLookup = "wxtndlkp"
	QueryParamWithSourceSite           = "srcs"

	//QueryParamCreateIfMissing         = "cim"
	//QueryParamDefaultProfileOnMissing = "def-prf"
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
				Name:          "delete card",
				Path:          fmt.Sprintf(":%s", BidParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deleteCard()},
			},
			{
				Name:          "duplicate card",
				Path:          fmt.Sprintf(":%s/dup", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{duplicateCard()},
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
			{
				Name:          "post see also",
				Path:          fmt.Sprintf(":%s/see-also", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postCardSeeAlso()},
			},
			{
				Name:          "put see also",
				Path:          fmt.Sprintf(":%s/see-also/:%s", BidParam, SubArrayOrdinalParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardSeeAlso()},
			},
			{
				Name:          "post attachment",
				Path:          fmt.Sprintf(":%s/attachments", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postAttachment()},
			},
			{
				Name:          "delete all attachments",
				Path:          fmt.Sprintf(":%s/attachments", BidParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deleteAllAttachments()},
			},
			{
				Name:          "delete attachment",
				Path:          fmt.Sprintf(":%s/attachments/:%s", BidParam, FileSetIdParam),
				Method:        http.MethodDelete,
				RouteHandlers: []httpsrv.H{deleteAttachment()},
			},
			{
				Name:          "put yt-videos",
				Path:          fmt.Sprintf(":%s/yt-videos", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putYtVideos()},
			},
			{
				Name:          "put org info-generali",
				Path:          fmt.Sprintf(":%s/org/info-generali", BidParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardOrgInfoGenerali()},
			},
			{
				Name:          "post org contact",
				Path:          fmt.Sprintf(":%s/org/contacts", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postCardOrgContact()},
			},
			{
				Name:          "put org contact",
				Path:          fmt.Sprintf(":%s/org/contacts/:%s", BidParam, SubArrayOrdinalParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardOrgContact()},
			},
			{
				Name:          "post org poi",
				Path:          fmt.Sprintf(":%s/org/points-of-interest", BidParam),
				Method:        http.MethodPost,
				RouteHandlers: []httpsrv.H{postCardOrgPoi()},
			},
			{
				Name:          "put org poi",
				Path:          fmt.Sprintf(":%s/org/points-of-interest/:%s", BidParam, SubArrayOrdinalParam),
				Method:        http.MethodPut,
				RouteHandlers: []httpsrv.H{putCardOrgPoi()},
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
			qo.Enabled = true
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
			return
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
		var err error

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		var opts internal.CardOptions
		opts.WithExtendedDomainLookup, err = apiutil.QueryParamAsBool(c, QueryParamWithExtendedDomainLookup, false)
		opts.WithSourceSite = c.Query(QueryParamWithSourceSite)

		// var createIfMissing bool
		//if err == nil {
		//	createIfMissing, err = apiutil.QueryParamAsBool(c, QueryParamCreateIfMissing, false)
		//}
		// defaultProfileOnMissing := c.Query(QueryParamDefaultProfileOnMissing)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		crd, err := internal.GetCard(reqEnv.Domain, reqEnv.Site, bid, opts)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, crd)
	}
}

func deleteCard() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-card"
		var err error

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		crd, err := internal.DeleteCard(c, reqEnv.Domain, reqEnv.Site, bid)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, crd)
	}
}

func duplicateCard() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "duplicate-card"
		var err error

		req, err := internal.BindPostDupCardRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		crd, err := internal.PostDupCard(c, reqEnv.Domain, reqEnv.Site, bid, req)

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
			return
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
			return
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

func postCardSeeAlso() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-see-also"

		bid := c.Param(BidParam)
		op := c.Query("op")
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := internal.BinPostCardSeeAlsoRequest2BodyParam(c, op)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PostCardSeeAlso(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putCardSeeAlso() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-see-also"

		bid := c.Param(BidParam)
		posStr := c.Param(SubArrayOrdinalParam)
		pos, err := strconv.Atoi(posStr)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)
		req, err := internal.BinPutCardSeeAlsoRequest2BodyParam(c, pos)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PutCardSeeAlso(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func postAttachment() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-attachment"

		category := "card-attachment"
		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := fileupload.BindPostFileRequest(c, reqEnv, category, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		log.Info().Interface("file-dto", req.Metadata).Msg(semLogContext)
		f, err := internal.PostCardAttachment(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, f)
	}
}

func deleteAttachment() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-attachment"

		bid := c.Param(BidParam)
		fileSetId := c.Param(FileSetIdParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		ats, err := internal.DeleteCardAttachment(c, reqEnv.Domain, reqEnv.Site, bid, fileSetId)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, ats)
	}
}

func deleteAllAttachments() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "delete-all-attachments"

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		ats, err := internal.DeleteAllCardAttachments(c, reqEnv.Domain, reqEnv.Site, bid)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, ats)
	}
}

func putYtVideos() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-yt-videos"

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := internal.BindPutCardYtVideosRequest2BodyParam(c)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PutCardYtVideos(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putCardOrgInfoGenerali() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-card-org-info-generali"

		req, err := internal.BindPutCardOrgInfoGeneraliRequest2BodyParam(c)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		bid := c.Param(BidParam)
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		u, err := internal.PutCardOrgInfoGenerali(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

// Org_info/contacts

func postCardOrgContact() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-org-contact"

		bid := c.Param(BidParam)
		op := c.Query("op")
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := internal.BinPostCardContactRequest2BodyParam(c, op)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PostCardContact(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putCardOrgContact() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-org-contact"

		bid := c.Param(BidParam)
		posStr := c.Param(SubArrayOrdinalParam)
		pos, err := strconv.Atoi(posStr)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)
		req, err := internal.BinPutCardContactRequest2BodyParam(c, pos)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PutCardContact(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

// Org_info/poi

func postCardOrgPoi() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "post-org-poi"

		bid := c.Param(BidParam)
		op := c.Query("op")
		reqEnv := middleware.GetRequestEnvironmentFromContext(c)

		req, err := internal.BinPostCardPoiRequest2BodyParam(c, op)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PostCardPoi(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func putCardOrgPoi() httpsrv.H {
	return func(c *gin.Context) {
		const semLogContext = internal.SemLogPackageContext + "put-org-poi"

		bid := c.Param(BidParam)
		posStr := c.Param(SubArrayOrdinalParam)
		pos, err := strconv.Atoi(posStr)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			apiutil.OnError(c, err)
			return
		}

		reqEnv := middleware.GetRequestEnvironmentFromContext(c)
		req, err := internal.BinPutCardPoiRequest2BodyParam(c, pos)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		u, err := internal.PutCardPoi(c, reqEnv.Domain, reqEnv.Site, bid, req)
		if err != nil {
			apiutil.OnError(c, err)
			return
		}

		c.JSON(http.StatusOK, u)
	}
}
