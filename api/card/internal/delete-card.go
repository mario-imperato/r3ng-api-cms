package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeleteCard(c *gin.Context, domain, site, bid string) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "delete-card"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return card.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	err = fileset.MarkStatusFilesetIn(fileColl, crd.Attachments, fileset.StatusToBeDeleted)
	if err == nil {
		err = fileset.MarkStatusFilesetIn(fileColl, crd.Gallery, fileset.StatusToBeDeleted)
	}

	if err == nil {
		err = fileset.MarkStatusFilesetIn(fileColl, crd.Pictures, fileset.StatusToBeDeleted)
	}

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.DeleteOne(context.Background(), flt.Build(), nil)
	log.Trace().Int64("del-count", res.DeletedCount).Msg(semLogContext)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	return card.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: crd}, nil

}
