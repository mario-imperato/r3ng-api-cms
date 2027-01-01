package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PutCardInfoGeneraliRequest struct {
	Profile       string   `json:"profile,omitempty" bson:"profile,omitempty"`
	Tag           string   `json:"tag,omitempty" bson:"tag,omitempty"`
	Groups        []string `json:"groups,omitempty" bson:"groups,omitempty"`
	SysTitle      string   `json:"sys_title,omitempty" bson:"sys_title,omitempty"`
	SysInfoStatus bool     `json:"sys_info_status,omitempty" bson:"sys_info_status,omitempty"`
	WithLinkCard  bool     `json:"with_link_card,omitempty" bson:"with_link_card,omitempty"`
	LinkMode      string   `json:"link_mode,omitempty" bson:"link_mode,omitempty"`
	LinkRoute     string   `json:"link_route,omitempty" bson:"link_route,omitempty"`
	LinkUrl       string   `json:"link_url,omitempty" bson:"link_url,omitempty"`
}

func (lr PutCardInfoGeneraliRequest) Valid() error {
	_, err := commons.NewHref("", lr.LinkMode, lr.LinkRoute, lr.LinkUrl, nil)
	return err
}

func BindPutCardInfoGeneraliRequest2BodyParam(c *gin.Context) (*PutCardInfoGeneraliRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-info-generali-request"
	body := PutCardInfoGeneraliRequest{}

	if err := c.ShouldBindJSON(&body); err != nil {
		return nil, apiutil.ApiError{
			Source: semLogContext,
			Code:   http.StatusBadRequest,
			Msg:    err.Error(),
		}
	}

	if err := body.Valid(); err != nil {
		return nil, apiutil.ApiError{
			Source: semLogContext,
			Code:   http.StatusBadRequest,
			Msg:    err.Error(),
		}
	}

	return &body, nil
}

func PutCardInfoGenerali(c *gin.Context, domain, site, bid string, req *PutCardInfoGeneraliRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-info-generali"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
	}

	status := "disabled"
	if req.SysInfoStatus {
		status = "enabled"
	}

	var link commons.Href
	if req.LinkMode == commons.HrefModeInternal {
		if req.LinkRoute != "" {
			pageColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
			if err != nil {
				log.Error().Err(err).Msg(semLogContext)
				return card.FormResponse{}, err
			}

			pg, _, err := page.FindByPk(pageColl, domain, site, req.LinkRoute, true, nil)
			if err != nil {
				log.Error().Err(err).Msg(semLogContext)
				return card.FormResponse{}, err
			}

			link, _ = commons.NewHref("", req.LinkMode, fmt.Sprintf("%s/%s", pg.Link.Route, bid), "", pg.Link.QueryParams)
		}
	} else {
		link, _ = commons.NewHref("", req.LinkMode, req.LinkRoute, req.LinkUrl, nil)
	}

	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithSys_title(req.SysTitle),
		card.UpdateWithTag(req.Tag),
		card.UpdateWithModifiedAtNow(),
		card.UpdateWithSysinfoStatus(status),
		card.UpdateWithGroups(req.Groups),
		card.UpdateWithLink(&link),
		card.UpdateWithWith_link_card(req.WithLinkCard),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	var crd *card.Card
	if req.WithLinkCard {
		crd, _, err = card.FindByPk(mdbColl, domain, site, bid, true, false, options.FindOne())
		if err == nil {
			_, err = card.RenewLinkCard(context.Background(), mdbColl, crd)
		}
	} else {
		_, err = card.DeleteLinkCard(context.Background(), mdbColl, domain, site, bid)
	}

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: nil}, nil
}
