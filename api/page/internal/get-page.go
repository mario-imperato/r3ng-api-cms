package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func GetPage(domain, siteId, bid string) (*page.Page, error) {
	const semLogContext = SemLogPackageContext + "get-card"
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	f := page.Filter{}
	f.Or().AndEtEqTo(page.EntityType).
		AndSiteEqTo(siteId).AndDomainEqTo(domain).
		AndBidEqTo(bid)

	crd, _, err := page.FindByPk(c, domain, siteId, bid, true, options.FindOne())
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	return crd, nil
}
