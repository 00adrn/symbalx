package services

import (
	"time"
)

type SpotifyTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type spotifyArtistItem struct {
	Uri	string	`json:"uri"`
}

type spotifyAlbumItem struct {
	Uri string `json:"uri"`
}

type spotifyTrack struct {
	Uri   string           `json:"uri"`
	Album spotifyAlbumItem `json:"album"`
	Artists	[]spotifyArtistItem `json:"artists"`
}

type spotifyTrackItem struct {
	Track    spotifyTrack `json:"track"`
	PlayedAt time.Time    `json:"played_at"`
}

type SpotifyTrackHistory struct {
	Items []spotifyTrackItem `json:"items"`
	Next  string             `json:"next"`
}
