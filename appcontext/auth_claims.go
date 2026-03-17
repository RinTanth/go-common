package appcontext

import (
	"context"

	"github.com/RinTanth/go-common/middleware"
	"github.com/RinTanth/go-common/serror"
	"github.com/RinTanth/go-common/token"
	"github.com/gin-gonic/gin"
)

func GetAuthClaims(c context.Context) (*token.Claims, error) {

	ginContext, ok := c.(*gin.Context)
	if !ok {
		return nil, serror.New("invalid context type")
	}

	claims, ok := ginContext.Get(middleware.CtxAuthClaims)
	if !ok {
		return nil, serror.New("claim not found")
	}

	parseClaim, ok := claims.(*token.Claims)
	if !ok {
		return nil, serror.New("invalid claim")
	}

	return parseClaim, nil
}
