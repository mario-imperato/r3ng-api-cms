package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func GetCard(domain, siteId, bid string) (*card.Card, error) {
	const semLogContext = SemLogPackageContext + "get-card"
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	f := card.Filter{}
	f.Or().AndEtEqTo(card.EntityType).
		AndSiteEqTo(siteId).AndDomainEqTo(domain).
		AndBidEqTo(bid)

	crd, _, err := card.FindByPk(c, domain, siteId, bid, true, options.FindOne())
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	return crd, nil
}
