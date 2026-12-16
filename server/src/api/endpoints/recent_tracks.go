package endpoints

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func GetRecentTracks(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s on /user/recent-tracks", r.Method)
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userToken := readUserToken(r)
	userId, err := readIdFromToken(userToken)
	if err != nil {
		http.Error(w, "Invalid JWT Token", http.StatusNotAcceptable)
		return
	}

	rows, err := databasePool.Query(
		context.Background(),
		"SELECT track_uri FROM spotify_plays WHERE user_id = $1 ORDER BY played_at DESC LIMIT 6",
		userId)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error fetching recent tracks:", err)
		return
	}
	defer rows.Close()

	tracks := make([]spotifyTrackUri, 0, 6)
	var currentTrack string

	_, err = pgx.ForEachRow(rows, []any{&currentTrack}, func() error {
		tracks = append(tracks, spotifyTrackUri{Uri: currentTrack})

		return nil
	})
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error iterating over recent tracks:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string][]spotifyTrackUri{"tracks": tracks})
	if err != nil {
		log.Println("Error encoding response:", err)
	}
}
