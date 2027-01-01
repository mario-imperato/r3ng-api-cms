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

type PutCardSeeAlsoRequest struct {
	OrdinalPosition int          `json:"-" bson:"-"`
	Href            commons.Href `json:"item,omitempty" bson:"item,omitempty"`
}

func (lr PutCardSeeAlsoRequest) Valid() error {

	if lr.OrdinalPosition < 0 {
		return fmt.Errorf("invalid ordinal position: %d", lr.OrdinalPosition)
	}

	return nil
}

func BinPutCardSeeAlsoRequest2BodyParam(c *gin.Context, pos int) (*PutCardSeeAlsoRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-see-also-request"
	var err error
	body := PutCardSeeAlsoRequest{OrdinalPosition: pos}

	err = c.ShouldBindJSON(&body.Href)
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

func PutCardSeeAlso(c *gin.Context, domain, site, bid string, req *PutCardSeeAlsoRequest) (card.SeeAlsoFormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-see-also"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.SeeAlsoFormResponse{}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.SeeAlsoFormResponse{}, err
	}

	if len(crd.SeeAlso) <= req.OrdinalPosition {
		err = fmt.Errorf("invalid ordinal position: %d", req.OrdinalPosition)
		log.Error().Err(err).Msg(semLogContext)
		return card.SeeAlsoFormResponse{}, err
	}

	crd.SeeAlso[req.OrdinalPosition] = req.Href
	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithSee_also(crd.SeeAlso),
		card.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.SeeAlsoFormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.SeeAlsoFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), SeeAlso: crd.SeeAlso}, nil
}
