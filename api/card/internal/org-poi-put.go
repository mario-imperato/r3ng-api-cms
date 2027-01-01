package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PutCardPoiRequest struct {
	OrdinalPosition int         `json:"-" bson:"-"`
	Poi             commons.Poi `json:"item,omitempty" bson:"item,omitempty"`
}

func (lr PutCardPoiRequest) Valid() error {

	if lr.OrdinalPosition < 0 {
		return fmt.Errorf("invalid ordinal position: %d", lr.OrdinalPosition)
	}

	return nil
}

func BinPutCardPoiRequest2BodyParam(c *gin.Context, pos int) (*PutCardPoiRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-poi-request"
	var err error
	body := PutCardPoiRequest{OrdinalPosition: pos}

	err = c.ShouldBindJSON(&body.Poi)
	if err != nil {
		log.Error().Err(err).Int("position", pos).Msg(semLogContext)
		return nil, err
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

func PutCardPoi(c *gin.Context, domain, site, bid string, req *PutCardPoiRequest) (card.PointsOfInterestFormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-points-of-interest"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.PointsOfInterestFormResponse{}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.PointsOfInterestFormResponse{}, err
	}

	if len(crd.OrgInfo.PointsOfInterest) <= req.OrdinalPosition {
		err = fmt.Errorf("invalid ordinal position: %d", req.OrdinalPosition)
		log.Error().Err(err).Msg(semLogContext)
		return card.PointsOfInterestFormResponse{}, err
	}

	crd.OrgInfo.PointsOfInterest[req.OrdinalPosition] = req.Poi
	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithOrgInfoPointsOfInterest(crd.OrgInfo.PointsOfInterest),
		card.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.PointsOfInterestFormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.PointsOfInterestFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), PointsOfInterest: crd.OrgInfo.PointsOfInterest}, nil
}
