package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateJWT generates a new JWT token for a given username.
// The token is signed with the HS256 algorithm and expires in 24 hours.
//
// Parameters:
//   - username: The username to include in the token claims.
//   - secretKey: The secret key used to sign the token.
//
// Returns:
//   - A string containing the signed JWT token.
//   - An error if token generation fails.
func GenerateJWT(username, secretKey string) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["username"] = username
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateJWT validates a JWT token string.
// It checks the signing method and verifies the token's signature.
//
// Parameters:
//   - tokenString: The JWT token string to validate.
//   - secretKey: The secret key used to verify the token's signature.
//
// Returns:
//   - A pointer to the parsed and validated jwt.Token.
//   - An error if the token is invalid or parsing fails.
func ValidateJWT(tokenString, secretKey string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	return token, nil
}
