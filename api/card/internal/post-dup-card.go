package internal

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-front-door/rest"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PostDupCardRequest struct {
	DupBid  string `json:"dup_bid,omitempty" bson:"dup_bid,omitempty"`
	SrcSite string `json:"src_site,omitempty" bson:"src_site,omitempty"`
}

func (lr PostDupCardRequest) Valid() error {
	return nil
}

func BindPostDupCardRequest2BodyParam(c *gin.Context) (*PostDupCardRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-dup-card-request"
	body := PostDupCardRequest{}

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

func PostDupCard(c *gin.Context, domain, site, bid string, req *PostDupCardRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-dup-card"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	if site == req.SrcSite {
		req.DupBid = ""
	}

	srcCrd, _, err := card.FindByPk(mdbColl, domain, req.SrcSite, bid, true, false, nil)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
	}

	var dupCrd *card.Card
	if req.DupBid != "" {
		dupCrd, _, err = card.FindByPk(mdbColl, domain, site, req.DupBid, false, false, nil)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return card.FormResponse{}, err
		}

		if dupCrd != nil {
			err = errors.New("target bid already present")
			return card.FormResponse{
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				FieldErrors: []card.FormResponseError{
					{
						Field: "dup_bid",
						Error: "Id. gia' utilizzato",
					},
				},
			}, nil
		}
	} else {
		req.DupBid, err = apiutil.NewSequenceId(domain, rest.UnassignedTargetSite, card.SequenceId, card.SequenceFormat)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return card.FormResponse{}, err
		}
	}

	srcCrd.OId = bson.NilObjectID
	srcCrd.Bid = req.DupBid
	srcCrd.Site = site
	srcCrd.SysInfo.CreatedAt = bson.NewDateTimeFromTime(time.Now())
	srcCrd.SysInfo.ModifiedAt = 0
	insertOpts := options.InsertOne()
	res, err := mdbColl.InsertOne(context.Background(), srcCrd, insertOpts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
	}

	log.Trace().Interface("inserted-id", res.InsertedID).Msg(semLogContext)
	return card.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: srcCrd}, nil
}
