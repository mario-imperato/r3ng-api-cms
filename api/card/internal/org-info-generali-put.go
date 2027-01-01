package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
)

type PutCardOrgInfoGeneraliRequest struct {
	Name      string `json:"name,omitempty" bson:"name,omitempty"`
	Info      string `json:"info,omitempty" bson:"info,omitempty"`
	Copyright string `json:"copyright,omitempty" bson:"copyright,omitempty"`
	Pennant   string `json:"pennant,omitempty" bson:"pennant,omitempty"`
}

func (lr PutCardOrgInfoGeneraliRequest) Valid() error {
	return nil
}

func BindPutCardOrgInfoGeneraliRequest2BodyParam(c *gin.Context) (*PutCardOrgInfoGeneraliRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-org-info-generali-request"
	body := PutCardOrgInfoGeneraliRequest{}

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

func PutCardOrgInfoGenerali(c *gin.Context, domain, site, bid string, req *PutCardOrgInfoGeneraliRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-org-info-generali"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithOrgInfoName(req.Name),
		card.UpdateWithOrgInfoInfo(req.Info),
		card.UpdateWithOrgInfoCopyright(req.Copyright),
		card.UpdateWithOrgInfoPennant(req.Pennant),
		card.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: nil}, nil
}
