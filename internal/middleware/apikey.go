package middleware

import (
	"crypto/subtle"
	"net/http"

	"hotel-api/config"

	"github.com/gin-gonic/gin"
)

func APIKeyAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Auth.Enabled {
			c.Next()
			return
		}

		key := c.GetHeader(cfg.Auth.Header)
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing API key",
			})
			return
		}

		var matchedName string
		for _, k := range cfg.Auth.Keys {
			if subtle.ConstantTimeCompare([]byte(key), []byte(k.Key)) == 1 {
				matchedName = k.Name
				break
			}
		}

		if matchedName == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
			})
			return
		}

		c.Set("api_key_name", matchedName)
		c.Next()
	}
}
