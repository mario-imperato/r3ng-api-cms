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
	"github.com/mario-imperato/r3ng-store/store/cms/cms_commons"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/mario-imperato/r3ng-store/store/system/sequence"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PostPageRequest struct {
	Bid      string `json:"_bid,omitempty" bson:"_bid,omitempty"`
	Profile  string `json:"profile,omitempty" bson:"profile,omitempty"`
	Tag      string `json:"tag,omitempty" bson:"tag,omitempty"`
	SysTitle string `json:"sys_title,omitempty" bson:"sys_title,omitempty"`
}

func (lr PostPageRequest) Valid() error {
	return nil
}

func BindPostPageRequest2BodyParam(c *gin.Context) (*PostPageRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-page-request"
	body := PostPageRequest{}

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

func PostPage(c *gin.Context, domain, site string, req *PostPageRequest) (page.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-page"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return page.FormResponse{}, err
	}

	if req.Bid == "" {
		seqColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, sequence.CollectionId)
		if err != nil {
			return page.FormResponse{}, err
		}
		req.Bid, err = sequence.SprintfNextVal(seqColl, domain, rest.UnassignedTargetSite, sequence.WithCreateIfMissing(true), sequence.WithSeqId(page.SequenceId), sequence.WithSeqFormat(page.SequenceFormat))
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return page.FormResponse{}, err
		}
	} else {
		opts := options.FindOne()
		crd, _, err := page.FindByPk(mdbColl, domain, site, req.Bid, false, opts)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return page.FormResponse{}, err
		}

		if crd != nil {
			err = errors.New("bid already present")
			log.Error().Err(err).Str("_bid", req.Bid).Msg(semLogContext)
			return page.FormResponse{
				Status:  http.StatusBadRequest,
				Message: err.Error(),
				FieldErrors: []page.FormResponseError{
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
	crd := &page.Page{
		Bid:      req.Bid,
		Et:       page.EntityType,
		Domain:   domain,
		Site:     site,
		SysTitle: req.SysTitle,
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
		return page.FormResponse{}, err
	}

	log.Trace().Interface("inserted-id", res.InsertedID).Msg(semLogContext)
	return page.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: crd}, nil
}
