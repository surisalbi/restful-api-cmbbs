package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Ambil kunci rahasia dari environment variable
func GetJWTKey() []byte {
    key := os.Getenv("JWT_SECRET")
    if key == "" {
        // Ini seharusnya ditangkap di main.go, tapi sebagai fallback
        return []byte("DEFAULT_FALLBACK_KEY_GANTI_INI_DI_PRODUCTION") 
    }
    return []byte(key)
}

type Claims struct {
    UserID uint   `json:"user_id"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateJWT(userID uint, role string) (string, error) {
    expirationTime := time.Now().Add(24 * time.Hour) 
    claims := &Claims{
        UserID: userID,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expirationTime),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString(GetJWTKey())
    return tokenString, err
}