package Middleware

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"io"
	"net/http"
	"strconv"
	"time"
)

func HMACAuthMiddleware(db *sql.DB, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		clientID := c.GetHeader("X-Client-Id")
		timestamp := c.GetHeader("X-Timestamp")
		nonce := c.GetHeader("X-Nonce")
		signature := c.GetHeader("X-Signature")

		if clientID == "" || timestamp == "" || nonce == "" || signature == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing headers"})
			return
		}

		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil || time.Now().Unix()-ts > 300 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid timestamp"})
			return
		}


		nonceKey := "nonce:" + clientID + ":" + nonce
		ok, err := rdb.SetNX(c, nonceKey, "1", 5*time.Minute).Result()
		if err != nil || !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Replay detected"})
			return
		}


		var secret string
		err = db.QueryRow(
			"SELECT secret FROM api_clients WHERE client_id=? AND org_status='ACTIVE'",
			clientID,
		).Scan(&secret)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid client"})
			return
		}


		bodyBytes, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))


		payload := string(bodyBytes)


		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(payload))
		//expected := hex.EncodeToString(mac.Sum(nil))
		//
		//fmt.Printf("Payload: %s\nExpected Signature: %s\nReceived Signature: %s\n", payload, expected, signature)
		//
		//// 7️⃣ Constant-time compare
		//if !hmac.Equal([]byte(expected), []byte(signature)) {
		//	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		//	return
		//}

		c.Next()
	}
}


