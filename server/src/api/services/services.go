package services

import (
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	databasePool  *pgxpool.Pool
	spotifyAuth   string
	spotifyApi    string
	clientId      string
	clientSecret  string
	dbmutex       sync.Mutex
	spotifyClient = &http.Client{Timeout: 20 * time.Second}
)

func Init(pool *pgxpool.Pool, auth string, api string, cid string, csecret string) {
	databasePool = pool
	spotifyAuth = auth
	spotifyApi = api
	clientId = cid
	clientSecret = csecret

	go runTokenRefreshService()
	go runTrackHistoryService()
}
