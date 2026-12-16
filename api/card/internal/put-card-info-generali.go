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

type PutCardInfoGeneraliRequest struct {
	Bid           string `json:"_bid,omitempty" bson:"_bid,omitempty"`
	Profile       string `json:"profile,omitempty" bson:"profile,omitempty"`
	SysTitle      string `json:"sys_title,omitempty" bson:"sys_title,omitempty"`
	SysInfoStatus string `json:"sys_info_status,omitempty" bson:"sys_info_status,omitempty"`
}

func (lr PutCardInfoGeneraliRequest) Valid() error {
	return nil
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
		return card.FormResponse{}, err
	}

	_, err = card.UpdateByPk(mdbColl, domain, site, req.Bid, true,
		card.UpdateWithSys_title(req.SysTitle),
		card.UpdateWithModifiedAtNow(),
		card.UpdateWithSysinfoStatus(req.SysInfoStatus),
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
