package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeleteAllCardAttachments(c *gin.Context, domain, site, bid string) (card.AttachmentsFormResponse, error) {
	const semLogContext = SemLogPackageContext + "delete-all-card-attachments"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.AttachmentsFormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return card.AttachmentsFormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.AttachmentsFormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	log.Trace().Str("bid", bid).Int("num-pics", len(crd.Attachments)).Msg(semLogContext)
	if len(crd.Attachments) == 0 {
		return card.AttachmentsFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK)}, nil
	}

	for _, pic := range crd.Attachments {
		oid, err := bson.ObjectIDFromHex(pic.FileSetId)
		if err == nil {
			err = fileset.MarkSysinfoStatus(fileColl, oid, fileset.StatusToBeDeleted)
			if err != nil {
				log.Error().Err(err).Msg(semLogContext)
				return card.AttachmentsFormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
			}
		} else {
			log.Error().Err(err).Msg(semLogContext)
		}
	}

	uopts := options.UpdateOne()
	ud := card.GetUpdateDocumentFromOptions(card.UpdateWithAttachments(nil))
	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.UpdateOne(context.Background(), flt.Build(), ud.Build(), uopts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.AttachmentsFormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}
	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)

	return card.AttachmentsFormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Attachments: crd.Attachments}, nil
}
