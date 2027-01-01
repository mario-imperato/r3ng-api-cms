package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/fileupload"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func PostCardPicture(c *gin.Context, domain, site, bid, role string, req *fileupload.PostFileRequest) (commons.FileRef, error) {
	const semLogContext = SemLogPackageContext + "post-card-picture"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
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
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, false, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return commons.FileRef{}, err
	}

	var droppedFileSetId string
	droppedFileSetId, crd.Pictures = crd.Pictures.AddVariantsForRoleFromFileset(role, fset.OId.Hex(), fset.Variants)

	uopts := options.UpdateOne()
	ud := card.GetUpdateDocumentFromOptions(card.UpdateWithPictures(crd.Pictures))
	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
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
