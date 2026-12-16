package endpoints

import (
	"github.com/golang-jwt/jwt/v5"
)

type LoginData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type RegisterData struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ProfileData struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	AccessToken string `json:"access_token"`
}

type SpotifyTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type spotifyTrackUri struct {
	Uri string `json:"uri"`
}

type spotifyTrackItem struct {
	Track spotifyTrackUri `json:"track"`
}

type SpotifyTrackHistory struct {
	Items []spotifyTrackItem `json:"items"`
}

type uriByCount struct {
	Uri   string `json:"uri"`
	Count uint64 `json:"count"`
}
