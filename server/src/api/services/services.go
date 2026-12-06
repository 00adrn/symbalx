package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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

func Init(pool *pgxpool.Pool, auth string, api string, cid string, csecret string) {
	databasePool = pool
	spotifyAuth = auth
	spotifyApi = api
	clientId = cid
	clientSecret = csecret

	go runTokenRefreshService()
	go runTrackHistoryService()
}

func runTokenRefreshService() {
	for {
		dbmutex.Lock()
		log.Println("Starting refresh service...")

		rows, err := databasePool.Query(
			context.Background(),
			"SELECT user_id, refresh_token FROM spotify_tokens",
		)
		if err != nil {
			dbmutex.Unlock()
			log.Println("Error querying Spotify tokens:", err)
			time.Sleep(30 * time.Minute)
			continue
		}

		var id, refresh string
		_, err = pgx.ForEachRow(rows, []any{&id, &refresh}, func() error {
			if err := refreshUserToken(context.Background(), id, refresh); err != nil {
				log.Printf("Error refreshing Spotify token for user %s: %v", id, err)
			}
			return nil
		})
		if err != nil {
			log.Println("Error refreshing tokens")
			dbmutex.Unlock()
			time.Sleep(30 * time.Minute)
			continue
		}

		log.Println("Refresh service sleeping...")
		dbmutex.Unlock()
		time.Sleep(30 * 60 * time.Second)
	}
}

func refreshUserToken(ctx context.Context, userID, refreshToken string) error {
	body := url.Values{}
	body.Set("grant_type", "refresh_token")
	body.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, spotifyAuth+"/token", strings.NewReader(body.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(clientId+":"+clientSecret)))

	resp, err := spotifyClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Spotify token endpoint returned status %d", resp.StatusCode)
	}

	var data SpotifyTokens
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return err
	}
	if data.AccessToken == "" {
		return fmt.Errorf("Spotify token response had no access token")
	}

	if data.RefreshToken != "" {
		_, err = databasePool.Exec(ctx,
			"UPDATE spotify_tokens SET spotify_token = $1, refresh_token = $2 WHERE user_id = $3",
			data.AccessToken, data.RefreshToken, userID)
	} else {
		_, err = databasePool.Exec(ctx,
			"UPDATE spotify_tokens SET spotify_token = $1 WHERE user_id = $2",
			data.AccessToken, userID)
	}
	return err
}

func runTrackHistoryService() {
	for {
		dbmutex.Lock()
		err := collectTrackHistory(context.Background())
		dbmutex.Unlock()
		if err != nil {
			log.Println("Error collecting track history:", err)
		}
		time.Sleep(10 * time.Minute)
	}
}

func collectTrackHistory(ctx context.Context) error {
	type userToken struct {
		userID string
		token  string
	}
	var users []userToken
	rows, err := databasePool.Query(ctx, "SELECT user_id, spotify_token FROM spotify_tokens")
	if err != nil {
		return err
	}
	for rows.Next() {
		var user userToken
		if err := rows.Scan(&user.userID, &user.token); err != nil {
			rows.Close()
			return err
		}
		users = append(users, user)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}

	for _, user := range users {
		if err := collectUserTrackHistory(ctx, user.userID, user.token); err != nil {
			log.Printf("Error collecting track history for user %s: %v", user.userID, err)
		}
	}
	return nil
}

func collectUserTrackHistory(ctx context.Context, userID, token string) error {
	var latest pgtype.Timestamptz
	if err := databasePool.QueryRow(ctx,
		"SELECT MAX(played_at) FROM spotify_plays WHERE user_id = $1", userID,
	).Scan(&latest); err != nil {
		return err
	}

	endpoint, err := url.Parse(spotifyApi + "/me/player/recently-played")
	if err != nil {
		return err
	}
	query := endpoint.Query()
	query.Set("limit", "50")
	if latest.Valid {
		// Re-read a small overlap so late Spotify results are not missed.
		query.Set("after", strconv.FormatInt(latest.Time.Add(-time.Minute).UnixMilli(), 10))
	}
	endpoint.RawQuery = query.Encode()

	var items []spotifyTrackItem
	nextURL := endpoint.String()
	visited := make(map[string]bool)
	for nextURL != "" {
		if visited[nextURL] {
			return fmt.Errorf("Spotify pagination repeated %s", nextURL)
		}
		visited[nextURL] = true

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, nextURL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := spotifyClient.Do(req)
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("Spotify recently played returned status %d", resp.StatusCode)
		}
		var page SpotifyTrackHistory
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return err
		}
		items = append(items, page.Items...)

		nextURL = ""
		if page.Next != "" {
			next, err := url.Parse(page.Next)
			if err != nil {
				return err
			}
			next = endpoint.ResolveReference(next)
			if next.Scheme != endpoint.Scheme || next.Host != endpoint.Host {
				return fmt.Errorf("unexpected Spotify pagination URL")
			}
			nextURL = next.String()
		}
	}

	if len(items) == 0 {
		return nil
	}

	tx, err := databasePool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, item := range items {
		if item.Track.Uri == "" || item.PlayedAt.IsZero() {
			return fmt.Errorf("Spotify returned a play without a track URI or played_at")
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO spotify_plays (user_id, track_uri, played_at)
			 VALUES ($1, $2, $3)
			 ON CONFLICT DO NOTHING`,
			userID, item.Track.Uri, item.PlayedAt,
		)
		if err != nil {
			return err
		}
		
		for _, artist := range item.Track.Artists {
			if (artist.Uri == "") {
				continue
			}
			
			_, err = tx.Exec(ctx,
				`INSERT INTO spotify_artist_plays (user_id, artist_uri, played_at)
				 VALUES ($1, $2, $3)
				 ON CONFLICT DO NOTHING`,
				userID, artist.Uri, item.PlayedAt,
			)
			
			if err != nil {
				return err
			}
		}
	}
	
	if err := collectUserAlbumHistory(ctx, tx, userID, items); err != nil {
		return err
	}
	
	return tx.Commit(ctx)
}

func collectUserAlbumHistory(ctx context.Context, tx pgx.Tx, userID string, tracks []spotifyTrackItem) error {
	for _, item := range tracks {
		if item.Track.Album.Uri == "" {
			continue
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO spotify_album_plays (user_id, album_uri, played_at)
			 VALUES ($1, $2, $3)
			 ON CONFLICT DO NOTHING`,
			userID, item.Track.Album.Uri, item.PlayedAt,
		)
		if err != nil {
			return err
		}
	}
	
	return nil
}
