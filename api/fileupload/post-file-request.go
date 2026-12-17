package fileupload

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mario-imperato/r3ng-api-cms/api/middleware"

	"mime/multipart"

	"github.com/rs/zerolog/log"
)

type FileInfo struct {
	ContentType  string `yaml:"contentType,omitempty" mapstructure:"contentType,omitempty" json:"contentType,omitempty"`
	Width        int    `yaml:"width,omitempty" mapstructure:"width,omitempty" json:"width,omitempty"`
	Height       int    `yaml:"height,omitempty" mapstructure:"height,omitempty" json:"height,omitempty"`
	fn           string
	size         int64
	fileData     []byte
	filePartName string
}

type PostFileRequest struct {
	FileData            []FileInfo     `json:"file-data"`
	Metadata            map[string]any `json:"metadata,omitempty"`
	FileCategory        string         `json:"file-category,omitempty"`
	BucketResolutionMap map[string]any `json:"bucket-resolution-map,omitempty"`
}

func BindPostFileRequest(c *gin.Context, reqEnv middleware.ReqEnv, category, bid string) (*PostFileRequest, error) {
	const semLogContext = "api-cms-file::bind-post-file-req"

	form, err := c.MultipartForm()
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	req := PostFileRequest{}
	req.FileCategory = category
	req.BucketResolutionMap = map[string]interface{}{
		"category": category,
		"domain":   reqEnv.Domain,
		"userId":   reqEnv.AuthInfo.UserId,
		"bid":      bid,
	}

	if reqEnv.Site == "*" {
		req.BucketResolutionMap["site"] = "domain"
	} else {
		req.BucketResolutionMap["site"] = reqEnv.Site
	}

	fileParts, err := bindFileParts(form)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	fhs, err := bindFileData(form, fileParts)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}
	req.FileData = fhs

	req.Metadata, err = bindMetadata(form, "metadata", false)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	return &req, nil
}

func bindFileParts(form *multipart.Form) ([]string, error) {
	const semLogContext = "api-cms-file::bind-file-parts-info"
	fp, ok := form.Value["file-parts"]
	if !ok {
		return nil, errors.New("no file-parts")
	}

	fp1 := fp[0]
	log.Info().Str("file-parts", fp1).Msg(semLogContext)
	fparts := strings.Split(fp1, ",")

	sortedParts := []string{"file"}
	var filePresent bool
	for _, part := range fparts {
		if part == "file" {
			filePresent = true
		} else {
			sortedParts = append(sortedParts, part)
		}
	}

	if !filePresent {
		return fparts, errors.New("no file part found in file-parts data")
	}

	return fparts, nil
}

func bindMetadata(form *multipart.Form, partName string, wanted bool) (map[string]interface{}, error) {
	const semLogContext = "api-cms-file::bind-metadata"

	var err error

	metadata, ok := form.Value[partName]
	if !ok {
		if wanted {
			err = errors.New("no file-info specified")
			log.Error().Err(err).Msg(semLogContext)
		}
		return nil, err
	}

	m := make(map[string]interface{})
	err = json.Unmarshal([]byte(metadata[0]), &m)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	return m, nil
}

func bindFileData(form *multipart.Form, fileParts []string) ([]FileInfo, error) {
	const semLogContext = "api-cms-file::bind-file-header"

	var err error
	var fhInfos []FileInfo
	var fileNameBase string
	var fileNameBaseExt string
	for partNdx, filePart := range fileParts {
		fileHeaders, ok := form.File[filePart]
		if !ok {
			err = errors.New("no file specified in the request")
			log.Error().Err(err).Str("file-part", filePart).Msg(semLogContext)
			return nil, err
		}

		withInfo := true
		formValues, ok := form.Value[filePart+"-info"]
		if !ok {
			withInfo = false
		}

		if len(fileHeaders) > 1 || (withInfo && len(formValues) != 1) {
			err = fmt.Errorf("file_info (%d) and file (%d) mismatch", len(formValues), len(fileHeaders))
			log.Error().Err(err).Msg(semLogContext)
			return nil, err
		}

		for i, fh := range fileHeaders {
			log.Trace().Int64("file-size", fh.Size).Str("file-name", fh.Filename).Interface("header", fh.Header).Msg(semLogContext)

			fn := fh.Filename
			if partNdx == 0 {
				fileNameBaseExt = filepath.Ext(fh.Filename)
				fileNameBase = strings.TrimSuffix(fn, fileNameBaseExt)
			} else {
				fn = fmt.Sprintf("%s_%s%s", fileNameBase, filePart, fileNameBaseExt)
			}

			fhi := FileInfo{
				fn:           fn,
				size:         fh.Size,
				filePartName: filePart,
			}

			f, err := fh.Open()
			if err != nil {
				return nil, err
			}

			fhi.fileData = make([]byte, fh.Size)
			n, err := f.Read(fhi.fileData)
			_ = f.Close()
			if err != nil {
				return nil, err
			}

			if int64(n) != fh.Size {
				err = fmt.Errorf("read %d bytes but expected %d", n, fh.Size)
			}

			if withInfo {
				err = json.Unmarshal([]byte(formValues[i]), &fhi)
				if err != nil {
					log.Error().Err(err).Msg(semLogContext)
					return nil, err
				}
			}

			fhInfos = append(fhInfos, fhi)
		}
	}

	return fhInfos, nil
}
