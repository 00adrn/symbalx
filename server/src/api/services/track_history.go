package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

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
