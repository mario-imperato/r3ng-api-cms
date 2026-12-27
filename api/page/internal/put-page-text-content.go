package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/cms_commons"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/rs/zerolog/log"
)

type PutPageTextContentRequest struct {
	Title    string `json:"title,omitempty" bson:"title,omitempty"`
	SubTitle string `json:"sub_title,omitempty" bson:"sub_title,omitempty"`
	Excerpt  string `json:"excerpt,omitempty" bson:"excerpt,omitempty"`
	Text     string `json:"text,omitempty" bson:"text,omitempty"`
}

func (lr PutPageTextContentRequest) Valid() error {
	return nil
}

func BindPutPageTextContentRequest2BodyParam(c *gin.Context) (*PutPageTextContentRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-page-text-content-request"
	body := PutPageTextContentRequest{}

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

func PutPageTextContent(c *gin.Context, domain, site, bid string, req *PutPageTextContentRequest) (page.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-page-text-content"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return page.FormResponse{}, err
	}

	content := cms_commons.Content{}
	content.Lang = "it"
	content.Title = req.Title
	content.SubTitle = req.SubTitle
	content.Text = req.Text
	content.Excerpt = req.Excerpt

	_, err = page.UpdateByPk(mdbColl, domain, site, bid, true,
		page.UpdateWithContent([]cms_commons.Content{content}),
		page.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return page.FormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return page.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: nil}, nil
}
