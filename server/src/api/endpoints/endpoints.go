package endpoints

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	databasePool *pgxpool.Pool
	backendKey   string
	jwtSecret    []byte
)

func Init(pool *pgxpool.Pool, bk string, jwtKey []byte) {
	databasePool = pool
	backendKey = bk
	jwtSecret = jwtKey

	http.HandleFunc("/auth/login", AccountLogin)
	http.HandleFunc("/auth/register", AccountRegister)
	http.HandleFunc("/user/profile", GetProfile)
	http.HandleFunc("/user/spotify/update", UpdateSpotifyInfo)
	http.HandleFunc("/user/recent-tracks", GetRecentTracks)
	http.HandleFunc("/user/top-tracks", GetTopTracks)
	http.HandleFunc("/user/top-albums", GetTopAlbums)
	http.HandleFunc("/user/top-artists", GetTopArtists)
}

func prepareResponse(w http.ResponseWriter, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(statusCode)
}
