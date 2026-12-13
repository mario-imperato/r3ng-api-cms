package apiutil

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type ApiError struct {
	Code           int               `json:"code,omitempty" yaml:"code,omitempty"`
	Msg            string            `json:"msg,omitempty" yaml:"msg,omitempty"`
	Source         string            `json:"-" yaml:"-"`
	AdditionalInfo map[string]string `json:"additional-info,omitempty" yaml:"additional-info,omitempty"`
}

func (resp ApiError) Error() string {
	return fmt.Sprintf("%d - %s", resp.Code, resp.Msg)
}

func OnError(c *gin.Context, err error) {
	var apiError ApiError
	if errors.As(err, &apiError) {
		log.Error().Int("code", apiError.Code).Str("msg", apiError.Msg).Msg(apiError.Source)
		c.JSON(apiError.Code, apiError)
		return
	}

	SystemError(c, err)
}

func SystemError(c *gin.Context, err error) {
	c.String(http.StatusInternalServerError, err.Error())
	c.Abort()
}

func NotFound(c *gin.Context, msg ResponseMessage) {
	c.JSON(http.StatusNotFound, msg)
}

func BadRequest(c *gin.Context, msg ResponseMessage) {
	c.JSON(http.StatusBadRequest, msg)
}
