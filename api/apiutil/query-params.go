package apiutil

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
)

func QueryParamAsBool(c *gin.Context, key string, defaultValue bool) (bool, error) {
	if key == "" {
		return false, errors.New("key is required")
	}

	p := c.Query(key)
	if p == "" {
		return defaultValue, nil
	}

	b, err := strconv.ParseBool(p)
	return b, err
}
