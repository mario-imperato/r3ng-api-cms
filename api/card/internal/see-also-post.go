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

const (
	OpNewItem      = "new"
	OpReplaceItems = "replace"
)

type PostCardSeeAlsoRequest struct {
	Op    string         `json:",omitempty" bson:"op,omitempty"`
	Href  commons.Href   `json:"item" bson:"item"`
	Hrefs []commons.Href `json:"items,omitempty" bson:"items,omitempty"`
}

func (lr PostCardSeeAlsoRequest) Valid() error {

	if lr.Op != OpNewItem && lr.Op != OpReplaceItems {
		return errors.New("invalid operation: " + lr.Op)
	}

	return nil
}

func BinPostCardSeeAlsoRequest2BodyParam(c *gin.Context, op string) (*PostCardSeeAlsoRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-card-see-also-request"
	var err error
	body := PostCardSeeAlsoRequest{Op: op}

	switch op {
	case OpNewItem:
		err = c.ShouldBindJSON(&body.Href)
	case OpReplaceItems:
		err = c.ShouldBindJSON(&body.Hrefs)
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

func PostCardSeeAlso(c *gin.Context, domain, site, bid string, req *PostCardSeeAlsoRequest) (card.SeeAlsoFormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-card-see-also"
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

	switch req.Op {
	case OpNewItem:
		crd.SeeAlso = append(crd.SeeAlso, req.Href)
	case OpReplaceItems:
		crd.SeeAlso = req.Hrefs
	default:
		err = errors.New("invalid operation")
	}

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
