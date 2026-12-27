package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	SemLogPackageContext = "page::"
)

func GetPages(domain, siteId string, qo *card.QueryOptions) (page.QueryResult, error) {
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return page.QueryResult{}, err
	}

	opts := options.Find()

	f := page.Filter{}
	f.Or().AndEtEqTo(page.EntityType).AndSiteEqTo(siteId).AndDomainEqTo(domain).
		AndEnabled(qo.Enabled).
		AndTextSearch(qo.SearchTerm)

	if qo.Limit > 0 {
		opts.SetLimit(qo.Limit)
	}

	if qo.Offset > 0 {
		opts.SetSkip(qo.Offset)
	}

	if qo.SortBy != "" {
		if qo.SortDirection == "desc" {
			opts.SetSort(page.NewSortOptions(page.WithSortByFieldDesc(qo.SortBy)).Build())
		} else {
			opts.SetSort(page.NewSortOptions(page.WithSortByFieldAsc(qo.SortBy)).Build())
		}
	}

	return page.Find(c, &f, qo.WithCount, opts)
}
