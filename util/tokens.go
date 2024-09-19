package util

import (
	"os"
	"sync"
	"time"

	"github.com/dgrijalva/jwt-go"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET_KEY"))
var tokenExpirationDuration time.Duration // 1 min in dev, 1 day in prod

type Claims struct {
	UserId  uint `json:"user_id"`
	IsAdmin bool `json:"is_admin"` // Add IsAdmin field
	jwt.StandardClaims
}

// Helper function to generate a valid JWT token
func GenerateToken(userId uint, isAdmin bool) (string, error) {
	expirationTime := time.Now().Add(tokenExpirationDuration)
	claims := &Claims{
		UserId:  userId,
		IsAdmin: isAdmin, // Set IsAdmin field
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

// Helper function to generate a valid JWT token for an admin user
func GenerateAdminToken(userId uint) (string, error) {
	return GenerateToken(userId, true)
}

var tokenCache sync.Map

// CacheToken stores a validated token in the sync map
func CacheToken(tokenString string, claims *Claims) {
	tokenCache.Store(tokenString, claims)
}

// GetCachedToken retrieves a validated token from the sync map if it exists
func GetCachedToken(tokenString string) (*Claims, bool) {
	value, ok := tokenCache.Load(tokenString)
	if !ok {
		return nil, false
	}
	claims, ok := value.(*Claims)
	return claims, ok
}

// VerifyTokenWithCache verifies the JWT token and returns the claims if valid, using a cache for validated tokens
func VerifyToken(tokenString string) (*Claims, error) {
	// Check if the token is in the cache
	if claims, ok := GetCachedToken(tokenString); ok {
		// Check if the token is expired
		if claims.ExpiresAt < time.Now().Unix() {
			// Remove expired token from cache
			tokenCache.Delete(tokenString)
			return nil, jwt.ErrSignatureInvalid
		}
		return claims, nil
	}

	// If not in cache, verify the token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	// Cache the validated token
	CacheToken(tokenString, claims)
	return claims, nil
}

func InitializeTokenExpiration() {
	if os.Getenv("SCREAM_ENVIRONMENT") == "prod" {
		tokenExpirationDuration = 24 * time.Hour // 1 day for prod
	} else {
		tokenExpirationDuration = 5 * time.Minute // 5 minutes for dev (default)
	}
}
func InitializeJWTKey() {
	jwtKey = []byte(os.Getenv("JWT_SECRET_KEY"))
}
