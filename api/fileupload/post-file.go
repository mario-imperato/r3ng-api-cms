package fileupload

import (
	"context"
	"path"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-aws-common/s3/awss3lks"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"

	"github.com/mario-imperato/r3ng-store/store/cms/fileset"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"time"

	"github.com/rs/zerolog/log"
)

func PostFile(req *PostFileRequest) (*fileset.FileSet, error) {

	const semLogContext = "api-cms-file::post-file"
	c, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, fileset.CollectionId)
	if err != nil {
		return nil, err
	}

	f := newFile(req)
	opts := options.InsertOne()
	resp, err := c.InsertOne(context.Background(), &f, opts)
	if err != nil {
		return nil, err
	}
	f.OId = resp.InsertedID.(bson.ObjectID)

	lks, err := awss3lks.GetLinkedService("default")
	if err != nil {
		return nil, err
	}

	cnt, path, err := getBucketAndPathOfFile(lks, req.BucketResolutionMap, req.FileCategory, f.OId.Hex())
	if err != nil {
		return nil, err
	}

	for _, fi := range req.FileData {
		role := "variant"
		if fi.filePartName == "file" {
			role = "primary"
		}

		variant, err := upload(lks, cnt, path, fi, role)
		if err != nil {
			return nil, err
		}
		f.Variants = append(f.Variants, variant)
	}

	fltr := fileset.Filter{}
	fltr.Or().AndOIdEqTo(f.OId)
	ud := fileset.GetUpdateDocumentFromOptions(fileset.UpdateWithVariants(f.Variants))
	uopts := options.UpdateOne()
	ures, err := c.UpdateOne(context.Background(), fltr.Build(), ud.Build(), uopts)
	if err != nil {
		return nil, err
	}

	log.Trace().Interface("update-result", ures).Msg(semLogContext)
	return f, nil
}

func upload(lks *awss3lks.LinkedService, cnt awss3lks.BucketInfo, aPath string, data FileInfo, aRole string) (commons.FileInfo, error) {

	v := commons.FileInfo{
		Ct: data.ContentType,
		Wd: int32(data.Width),
		Ht: int32(data.Height),
		BucketKey: commons.BucketKeyPair{
			Bucket: cnt.Name,
			Key:    "",
			CType:  "",
			AType:  "",
		},
		Url:  "",
		Role: aRole,
		Size: int32(len(data.fileData)),
	}

	fn := data.fn
	blobInfo, err := lks.UploadBuffer(cnt, path.Join(cnt.Path, aPath), fn, data.fileData, v.Ct)
	if err != nil {
		return commons.FileInfo{}, err
	}

	v.BucketKey.Key = blobInfo.Key
	v.Url, err = blobInfo.PublicEndpoint()
	if err != nil {
		return commons.FileInfo{}, err
	}

	return v, nil
}

func newFile(req *PostFileRequest) *fileset.FileSet {

	f := fileset.FileSet{
		Caption:  req.FileData[0].fn,
		Role:     "",
		Metadata: req.Metadata,
		SysInfo: commons.SysInfo{
			Status:     "ready",
			CreatedAt:  bson.NewDateTimeFromTime(time.Now()),
			ModifiedAt: bson.NewDateTimeFromTime(time.Now()),
		},
	}

	return &f
}

func getBucketAndPathOfFile(lks *awss3lks.LinkedService, propertyMap map[string]interface{}, fileCategory, fileId string) (awss3lks.BucketInfo, string, error) {
	cnt, err := lks.GetBucketConfig4Map(fileCategory, propertyMap)
	if err != nil {
		return awss3lks.BucketInfo{}, "", err
	}

	return cnt[0], fileId, nil
}
