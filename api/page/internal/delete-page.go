package internal

import (
	"context"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeletePage(c *gin.Context, domain, site, bid string) (page.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "delete-page"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return page.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return page.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	opts := options.FindOne()
	pg, _, err := page.FindByPk(mdbColl, domain, site, bid, true, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return page.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	err = fileset.MarkStatusFilesetIn(fileColl, pg.Pictures, fileset.StatusToBeDeleted)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return page.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	flt := page.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(page.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.DeleteOne(context.Background(), flt.Build(), nil)
	log.Trace().Int64("del-count", res.DeletedCount).Msg(semLogContext)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return page.FormResponse{Status: http.StatusInternalServerError, Message: err.Error()}, err
	}

	return page.FormResponse{Status: http.StatusOK, Message: http.StatusText(http.StatusOK), Document: pg}, nil

}
