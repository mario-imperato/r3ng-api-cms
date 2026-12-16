package internal

import (
	"context"
	"errors"
	"net/http"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-core/api/apiutil"
	"github.com/mario-imperato/r3ng-store/store/cms/card"
	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PutCardPictureRequest struct {
	FileRef   commons.FileRef `json:"file,omitempty" bson:"file,omitempty"`
	fileSetId bson.ObjectID
}

func (lr PutCardPictureRequest) Valid() error {
	var err error
	if lr.FileRef.FileSetId == "" {
		err = errors.New("fileSetId is required")
	} else {
		_, err = bson.ObjectIDFromHex(lr.FileRef.FileSetId)
	}

	if err != nil {
		log.Error().Err(err).Str("fileSetId", lr.FileRef.FileSetId).Msg(SemLogPackageContext + "bind-put-card-picture-request-is-valid")
	}

	return err
}

func BindPutCardPictureRequest2BodyParam(c *gin.Context) (*PutCardPictureRequest, error) {
	const semLogContext = SemLogPackageContext + "bind-put-card-picture-request"
	body := PutCardPictureRequest{}

	if err := c.ShouldBindJSON(&body.FileRef); err != nil {
		return nil, apiutil.ApiError{
			Source: semLogContext,
			Code:   http.StatusBadRequest,
			Msg:    err.Error(),
		}
	}

	if err := body.Valid(); err != nil {
		return nil, apiutil.ApiError{
			Source: semLogContext,
			Code:   http.StatusBadRequest,
			Msg:    err.Error(),
		}
	}

	return &body, nil
}

func PutCardPicture(c *gin.Context, domain, site, bid, role string, req *PutCardPictureRequest) (card.FormResponse, error) {
	const semLogContext = SemLogPackageContext + "put-card-picture"
	mdbColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, card.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	fileColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return card.FormResponse{}, err
	}

	opts := options.FindOne()
	crd, _, err := card.FindByPk(mdbColl, domain, site, bid, true, opts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
	}

	oid, _ := bson.ObjectIDFromHex(req.FileRef.FileSetId)
	fset, _, err := fileset.FindByPk(fileColl, oid, true, nil)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return card.FormResponse{}, err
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
		return card.FormResponse{}, err
	}

	log.Trace().Int64("mod-count", res.ModifiedCount).Msg(semLogContext)

	if droppedFileSetId != "" {
		oid, err = bson.ObjectIDFromHex(droppedFileSetId)
		if err == nil {
			err = fileset.MarkSysinfoStatus(fileColl, oid, fileset.StatusToBeDeleted)
		}
		if err != nil {
			log.Error().Err(err).Msg(semLogContext)
		}
	}

	return card.FormResponse{Document: crd, Status: card.FormResponseOK}, nil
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
