package internal

import (
	"context"
	"fmt"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PutCardContactRequest struct {
	OrdinalPosition int             `json:"-" bson:"-"`
	Contact         commons.Contact `json:"item,omitempty" bson:"item,omitempty"`
}

func (lr PutCardContactRequest) Valid() error {

	if lr.OrdinalPosition < 0 {
		return fmt.Errorf("invalid ordinal position: %d", lr.OrdinalPosition)
	}

	return nil
}

func BinPutCardContactRequest2BodyParam(c *gin.Context, pos int) (*PutCardContactRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-contact-request"
	var err error
	body := PutCardContactRequest{OrdinalPosition: pos}

	err = c.ShouldBindJSON(&body.Contact)
	if err != nil {
		log.Error().Err(err).Int("position", pos).Msg(semLogContext)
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

func PutCardContact(c *gin.Context, domain, site, bid string, req *PutCardContactRequest) (card.ContactsFormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-contacts"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.ContactsFormResponse{}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.ContactsFormResponse{}, err
	}

	if len(crd.OrgInfo.Contacts) <= req.OrdinalPosition {
		err = fmt.Errorf("invalid ordinal position: %d", req.OrdinalPosition)
		log.Error().Err(err).Msg(semLogContext)
		return card.ContactsFormResponse{}, err
	}

	crd.OrgInfo.Contacts[req.OrdinalPosition] = req.Contact
	_, err = card.UpdateByPk(mdbColl, domain, site, bid, true,
		card.UpdateWithOrgInfoContacts(crd.OrgInfo.Contacts),
		card.UpdateWithModifiedAtNow(),
	)

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.ContactsFormResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}, err
	}

	return card.ContactsFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Contacts: crd.OrgInfo.Contacts}, nil
}
