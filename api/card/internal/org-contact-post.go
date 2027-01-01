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

type PostCardContactRequest struct {
	Op       string            `json:",omitempty" bson:"op,omitempty"`
	Contact  commons.Contact   `json:"item" bson:"item"`
	Contacts []commons.Contact `json:"items,omitempty" bson:"items,omitempty"`
}

func (lr PostCardContactRequest) Valid() error {

	if lr.Op != OpNewItem && lr.Op != OpReplaceItems {
		return errors.New("invalid operation: " + lr.Op)
	}

	return nil
}

func BinPostCardContactRequest2BodyParam(c *gin.Context, op string) (*PostCardContactRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-post-card-org-contact-request"
	var err error
	body := PostCardContactRequest{Op: op}

	switch op {
	case OpNewItem:
		err = c.ShouldBindJSON(&body.Contact)
	case OpReplaceItems:
		err = c.ShouldBindJSON(&body.Contacts)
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

func PostCardContact(c *gin.Context, domain, site, bid string, req *PostCardContactRequest) (card.ContactsFormResponse, error) {
	const semLogContext = SemLogPackageContext + "post-card-see-also"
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

	switch req.Op {
	case OpNewItem:
		crd.OrgInfo.Contacts = append(crd.OrgInfo.Contacts, req.Contact)
	case OpReplaceItems:
		crd.OrgInfo.Contacts = req.Contacts
	default:
		err = errors.New("invalid operation")
	}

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
