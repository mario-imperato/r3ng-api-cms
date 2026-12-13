package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/system/user"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	SemLogPackageContext = "card::"
)

func GetCards(domain, siteId string, qo *card.QueryOptions) (card.QueryResult, error) {
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.QueryResult{}, err
	}

	opts := options.Find()

	f := card.Filter{}
	f.Or().AndEtEqTo(card.EntityType).AndSiteEqTo(siteId).AndDomainEqTo(domain).
		AndEnabled(qo.Enabled).
		AndProfileEqTo(qo.Profile).
		AndTextSearch(qo.SearchTerm)

	if qo.Limit > 0 {
		opts.SetLimit(qo.Limit)
	}

	if qo.Offset > 0 {
		opts.SetSkip(qo.Offset)
	}

	if qo.SortBy != "" {
		if qo.SortDirection == "desc" {
			opts.SetSort(user.NewSortOptions(user.WithSortByFieldDesc(qo.SortBy)).Build())
		} else {
			opts.SetSort(user.NewSortOptions(user.WithSortByFieldAsc(qo.SortBy)).Build())
		}
	}

	return card.Find(c, &f, false, opts)
}
