package database

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/pinpoint-apm/pinpoint-go-agent"
	_ "github.com/pinpoint-apm/pinpoint-go-agent/plugin/mysql"
	"gorm.io/gorm"
)

// Inject injects database to gin context
func Inject(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tracer := pinpoint.FromContext(c.Request.Context())
		ctx := pinpoint.NewContext(context.Background(), tracer)
		ppDB := db.WithContext(ctx)

		c.Set("db", ppDB)
		c.Next()
	}
}
