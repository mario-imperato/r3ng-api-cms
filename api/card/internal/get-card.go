package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type CardOptions struct {
	WithExtendedDomainLookup bool
	WithSourceSite           string
	// CreateIfMissing         bool
	// DefaultProfileOnMissing string
}

func GetCard(domain, siteId, bid string, opts CardOptions) (*card.Card, error) {
	const semLogContext = SemLogPackageContext + "get-card"
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	if opts.WithSourceSite != "" {
		siteId = opts.WithSourceSite
		opts.WithExtendedDomainLookup = false
	}

	crd, _, err := card.FindByPk(c, domain, siteId, bid, true, opts.WithExtendedDomainLookup, options.FindOne())
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	/*	if crd == nil {
		if opts.CreateIfMissing {
			crd = card.NewCard(domain, siteId, bid, opts.DefaultProfileOnMissing, "Titolo Non Assgnato")
			res, err := c.InsertOne(context.Background(), crd)
			if err != nil {
				log.Error().Err(err).Msg(semLogContext)
				return nil, err
			}

			crd.OId = res.InsertedID.(bson.ObjectID)
		} else {
			err = errors.New("card not found")
		}
	}*/

	return crd, nil
}
