package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/fileupload"

	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/mario-imperato/r3ng-store/store/cms/page"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func PostPagePicture(c *gin.Context, domain, site, bid, role string, req *fileupload.PostFileRequest) (commons.FileRef, error) {
	const semLogContext = SemLogPackageContext + "post-page-picture"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, page.CollectionId)
	if err != nil {
		return commons.FileRef{}, err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return commons.FileRef{}, err
	}

	fset, err := fileupload.PostFile(req)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return commons.FileRef{}, err
	}

	opts := options.FindOne()
	crd, _, err := page.FindByPk(mdbColl, domain, site, bid, true, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return commons.FileRef{}, err
	}

	var droppedFileSetId string
	droppedFileSetId, crd.Pictures = crd.Pictures.AddVariantsForRoleFromFileset(role, fset.OId.Hex(), fset.Variants)

	uopts := options.UpdateOne()
	ud := page.GetUpdateDocumentFromOptions(page.UpdateWithPictures(crd.Pictures))
	flt := page.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(page.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.UpdateOne(context.Background(), flt.Build(), ud.Build(), uopts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return commons.FileRef{}, err
	}

	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)

	if droppedFileSetId != "" {
		oid, err := bson.ObjectIDFromHex(droppedFileSetId)
		if err == nil {
			err = fileset.MarkSysinfoStatus(fileColl, oid, fileset.StatusToBeDeleted)
		}
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
		}
	}

	return fset.PrimaryVariant()
}
