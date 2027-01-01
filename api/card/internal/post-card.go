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
	"github.com/mario-imperato/r3ng-store/store/cms_commons"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PostCardRequest struct {
	Bid      string `json:"_bid,omitempty" bson:"_bid,omitempty"`
	Profile  string `json:"profile,omitempty" bson:"profile,omitempty"`
	Tag      string `json:"tag,omitempty" bson:"tag,omitempty"`
	SysTitle string `json:"sys_title,omitempty" bson:"sys_title,omitempty"`
}

func (lr PostCardRequest) Valid() error {
	return nil
}

func BindPostCardRequest2BodyParam(c *gin.Context) (*PostCardRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-card-request"
	body := PostCardRequest{}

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

func PostCard(c *gin.Context, domain, site string, req *PostCardRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-card"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	if req.Bid == "" {
		req.Bid, err = apiutil.NewSequenceId(domain, rest.UnassignedTargetSite, card.SequenceId, card.SequenceFormat)
		//seqColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, sequence.CollectionId)
		//if err != nil {
		//	return card.FormResponse{}, err
		//}
		//req.Bid, err = sequence.SprintfNextVal(seqColl, domain, rest.UnassignedTargetSite, sequence.WithCreateIfMissing(true), sequence.WithSeqId(card.SequenceId), sequence.WithSeqFormat(card.SequenceFormat))
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return card.FormResponse{}, err
		}
	} else {
		opts := options.FindOne()
		crd, _, err := card.FindByPk(mdbColl, domain, site, req.Bid, false, false, opts)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return card.FormResponse{}, err
		}

		if crd != nil {
			err = errors.New("bid already present")
			log.Error().Err(err).Str("_bid", req.Bid).Msg(semLogContext)
			return card.FormResponse{
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				FieldErrors: []card.FormResponseError{
					{
						Field: "_bid",
						Error: "Id. gia' utilizzato",
					},
				},
			}, nil
		}
	}

	now := time.Now()
	insertOpts := options.InsertOne()
	crd := &card.Card{
		Bid:      req.Bid,
		Et:       card.EntityType,
		Domain:   domain,
		Site:     site,
		RefDate:  now.Format("2006-01-02"),
		SysTitle: req.SysTitle,
		Profile:  req.Profile,
		Tag:      req.Tag,
		Content: []cms_commons.Content{
			{
				Lang:  "it",
				Title: req.SysTitle,
			},
		},
		Link: commons.Href{
			Mode: commons.HrefModeNone,
		},
		SysInfo: commons.SysInfo{
			Status:     commons.SysInfoStatusDisabled,
			CreatedAt:  bson.NewDateTimeFromTime(now),
			ModifiedAt: bson.NewDateTimeFromTime(now),
		},
	}
	res, err := mdbColl.InsertOne(context.Background(), crd, insertOpts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
	}

	log.Trace().Interface("inserted-id", res.InsertedID).Msg(semLogContext)
	return card.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: crd}, nil
}
