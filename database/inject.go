package database

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/pinpoint-apm/pinpoint-go-agent"
	_ "github.com/pinpoint-apm/pinpoint-go-agent/plugin/mysql"
)

// Inject injects database to gin context
func Inject(gormManager *GormManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		db := gormManager.GetDB()

		switch gormManager.GetDBType() {
		case DBTypePure:
			// nothing to do

		case DBTypePinpoint:
			// pinpoint db
			tracer := pinpoint.FromContext(c.Request.Context())
			ctx := pinpoint.NewContext(context.Background(), tracer)
			db = db.WithContext(ctx)

		default:
			// error
		}

		c.Set("db", db)
		c.Next()
	}
}
