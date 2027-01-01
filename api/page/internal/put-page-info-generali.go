package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
)

type PutPageInfoGeneraliRequest struct {
	Bid           string `json:"_bid,omitempty" bson:"_bid,omitempty"`
	SysTitle      string `json:"sys_title,omitempty" bson:"sys_title,omitempty"`
	SysInfoStatus bool   `json:"sys_info_status,omitempty" bson:"sys_info_status,omitempty"`
	LinkMode      string `json:"link_mode,omitempty" bson:"link_mode,omitempty"`
	LinkRoute     string `json:"link_route,omitempty" bson:"link_route,omitempty"`
	LinkUrl       string `json:"link_url,omitempty" bson:"link_url,omitempty"`
	FilterGroup   string `json:"filter_group,omitempty" bson:"filter_group,omitempty"`
}

func (lr PutPageInfoGeneraliRequest) Valid() error {
	_, err := commons.NewHref("", lr.LinkMode, lr.LinkRoute, lr.LinkUrl, nil)
	return err
}

func BindPutPageInfoGeneraliRequest2BodyParam(c *gin.Context) (*PutPageInfoGeneraliRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-page-info-generali-request"
	body := PutPageInfoGeneraliRequest{}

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

func PutPageInfoGenerali(c *gin.Context, domain, site, bid string, req *PutPageInfoGeneraliRequest) (page.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-page-info-generali"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return page.FormResponse{}, err
	}

	status := "disabled"
	if req.SysInfoStatus {
		status = "enabled"
	}

	link, _ := commons.NewHref("", req.LinkMode, req.LinkRoute, req.LinkUrl,
		[]commons.NameValuePair{{Name: "page", Value: bid}, {Name: "group", Value: req.FilterGroup}})

	_, err = page.UpdateByPk(mdbColl, domain, site, bid, true,
		page.UpdateWithSys_title(req.SysTitle),
		page.UpdateWithModifiedAtNow(),
		page.UpdateWithSysinfoStatus(status),
		page.UpdateWithLink(&link),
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
