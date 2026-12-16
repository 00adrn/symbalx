package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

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
