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

type PutCardTextContentRequest struct {
	Title    string `json:"title,omitempty" bson:"title,omitempty"`
	SubTitle string `json:"sub_title,omitempty" bson:"sub_title,omitempty"`
	Excerpt  string `json:"excerpt,omitempty" bson:"excerpt,omitempty"`
	Text     string `json:"text,omitempty" bson:"text,omitempty"`
}

func (lr PutCardTextContentRequest) Valid() error {
	return nil
}

func BindPutCardTextContentRequest2BodyParam(c *gin.Context) (*PutCardTextContentRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-text-content-request"
	body := PutCardTextContentRequest{}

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

func PutCardTextContent(c *gin.Context, domain, site, bid string, req *PutCardTextContentRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-text-content"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	content := card.Content{}
	content.Lang = "it"
	content.Title = req.Title
	content.SubTitle = req.SubTitle
	content.Text = req.Text
	content.Excerpt = req.Excerpt

	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithContent([]card.Content{content}),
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
