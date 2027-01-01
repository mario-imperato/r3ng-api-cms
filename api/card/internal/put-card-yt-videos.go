package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PutCardYtVideosRequest struct {
	VideoIds []string `json:"video_ids,omitempty" bson:"video_ids,omitempty"`
}

func (lr PutCardYtVideosRequest) Valid() error {

	return nil
}

func BindPutCardYtVideosRequest2BodyParam(c *gin.Context) (*PutCardYtVideosRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-yt-videos-request"
	var err error
	body := PutCardYtVideosRequest{}
	err = c.ShouldBindJSON(&body.VideoIds)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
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

func PutCardYtVideos(c *gin.Context, domain, site, bid string, req *PutCardYtVideosRequest) (card.YtVideosFormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-yt-videos"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.YtVideosFormResponse{}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.YtVideosFormResponse{}, err
	}

	crd.YtVideos = req.VideoIds
	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithYt_videos(crd.YtVideos),
		card.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.YtVideosFormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.YtVideosFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), YtVideos: crd.YtVideos}, nil
}
