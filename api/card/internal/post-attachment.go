package internal

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/fileupload"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func PostCardAttachment(c *gin.Context, domain, site, bid string, req *fileupload.PostFileRequest) (commons.FileRef, error) {
	const semLogContext = SemLogPackageContext + "post-card-attachment"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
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

	for _, variant := range fset.Variants {
		fref := commons.FileRef{
			Caption:     fset.Caption,
			Info:        "",
			Ct:          variant.Ct,
			Wd:          variant.Wd,
			Ht:          variant.Ht,
			Url:         variant.Url,
			Role:        variant.Role,
			FileSetId:   fset.OId.Hex(),
			NumVariants: int32(len(fset.Variants)),
		}

		crd.Attachments = append(crd.Attachments, fref)
	}

	uopts := options.UpdateOne()
	ud := card.GetUpdateDocumentFromOptions(card.UpdateWithAttachments(crd.Attachments))
	flt := card.Filter{}
	flt.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(card.EntityType).AndBidEqTo(bid)
	res, err := mdbColl.UpdateOne(context.Background(), flt.Build(), ud.Build(), uopts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return commons.FileRef{}, err
	}

	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)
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
