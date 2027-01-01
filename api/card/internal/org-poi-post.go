package internal

import (
	"context"
	"errors"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PostCardPoiRequest struct {
	Op               string        `json:",omitempty" bson:"op,omitempty"`
	Poi              commons.Poi   `json:"item" bson:"item"`
	PointsOfInterest []commons.Poi `json:"items,omitempty" bson:"items,omitempty"`
}

func (lr PostCardPoiRequest) Valid() error {

	if lr.Op != OpNewItem && lr.Op != OpReplaceItems {
		return errors.New("invalid operation: " + lr.Op)
	}

	return nil
}

func BinPostCardPoiRequest2BodyParam(c *gin.Context, op string) (*PostCardPoiRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-card-org-poi-request"
	var err error
	body := PostCardPoiRequest{Op: op}

	switch op {
	case OpNewItem:
		err = c.ShouldBindJSON(&body.Poi)
	case OpReplaceItems:
		err = c.ShouldBindJSON(&body.PointsOfInterest)
	default:
		err = errors.New("invalid operation")
	}

	if err != nil {
		log.Error().Err(err).Str("op", op).Msg(semLogContext)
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

func PostCardPoi(c *gin.Context, domain, site, bid string, req *PostCardPoiRequest) (card.PointsOfInterestFormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-card-pois"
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

	switch req.Op {
	case OpNewItem:
		crd.OrgInfo.PointsOfInterest = append(crd.OrgInfo.PointsOfInterest, req.Poi)
	case OpReplaceItems:
		crd.OrgInfo.PointsOfInterest = req.PointsOfInterest
	default:
		err = errors.New("invalid operation")
	}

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
