package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeleteAllCardGalleryPictures(c *gin.Context, domain, site, bid string) error {
	const semLogContext = SemLogPackageContext + "delete-all-card-gallery-pictures"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return err
	}

	log.Trace().Str("bid", bid).Int("num-pics", len(crd.Gallery)).Msg(semLogContext)
	if len(crd.Gallery) == 0 {
		return nil
	}

	for _, pic := range crd.Gallery {
		if pic.Role == "primary" {
			oid, err := bson.ObjectIDFromHex(pic.FileSetId)
			if err == nil {
				err = fileset.MarkSysinfoStatus(fileColl, oid, fileset.StatusToBeDeleted)
				if err != nil {
					log.Error().Err(err).Msg(semLogContext)
					return err
				}
			} else {
				log.Error().Err(err).Msg(semLogContext)
			}
		}
	}

	uopts := options.UpdateOne()
	ud := card.GetUpdateDocumentFromOptions(card.UpdateWithGallery(nil))
	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.UpdateOne(context.Background(), flt.Build(), ud.Build(), uopts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return err
	}
	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)

	return nil
}
