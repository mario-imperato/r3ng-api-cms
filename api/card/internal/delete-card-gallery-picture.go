package internal

import (
	"context"
	"errors"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeleteCardGalleryPicture(c *gin.Context, domain, site, bid, fileSetId string) error {
	const semLogContext = SemLogPackageContext + "delete-card-gallery-picture"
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

	var numDeletions int
	if len(crd.Gallery) > 0 {
		crd.Gallery.RemoveFileRefsByFilesetId(fileSetId)
		numDeletions, crd.Gallery = crd.Gallery.RemoveFileRefsByFilesetId(fileSetId)
	}

	if numDeletions == 0 {
		err = errors.New("no files to delete")
		log.Error().Err(err).Str("bid", bid).Str("file-set-id", fileSetId).Msg(semLogContext)
		return err
	}

	uopts := options.UpdateOne()
	ud := card.GetUpdateDocumentFromOptions(card.UpdateWithGallery(crd.Gallery))
	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.UpdateOne(context.Background(), flt.Build(), ud.Build(), uopts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return err
	}
	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)

	oid, err := bson.ObjectIDFromHex(fileSetId)
	if err == nil {
		err = fileset.MarkSysinfoStatus(fileColl, oid, fileset.StatusToBeDeleted)
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
			return err
		}
	} else {
		log.Error().Err(err).Msg(semLogContext)
	}

	return nil
}

/*
func UpdateFileEntityReference(c *gin.Context, userId, oldFileId, newFileId string) error {
	const semLogContext = "api-host::update-user-profile-picture-entity-ref"
	cli, err := linkedservices.NewApiCmsClient()
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return err
	}

	reqEnv := middleware.GetRequestEnvironmentFromContext(c)
	reqCtx := clients.NewApiRequestContext(reqEnv.Domain, reqEnv.Site, reqEnv.Lang, "", c.Request.Header, nil, nil)

	refs := []apicms.UpdateEntityRefsReq{
		{
			OpType: apicms.OpAddReference,
			FileId: newFileId,
			Ref: apicms.EntityReference{
				Dom:     "*",
				Ns:      "*",
				EntType: "user",
				EntId:   userId,
			},
		},
	}

	if oldFileId != "" {
		refs = append(refs, apicms.UpdateEntityRefsReq{
			OpType: apicms.OpDelReference,
			FileId: oldFileId,
			Ref: apicms.EntityReference{
				Dom:     "*",
				Ns:      "*",
				EntType: "user",
				EntId:   userId,
			},
		})
	}

	_, err = cli.UpdateFileEntityReferences(reqCtx, refs)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return err
	}

	return nil
}
*/
