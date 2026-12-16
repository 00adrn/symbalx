package endpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func getTopItems(userId, table, field string) ([]uriByCount, error) {
	items := make([]uriByCount, 5)

	queryStr := fmt.Sprintf(`
		SELECT %s, COUNT(*) AS play_count
		 FROM %s
		 WHERE user_id = $1
		 GROUP BY %s
		 ORDER BY play_count DESC, %s
		 LIMIT 5`, field, table, field, field)
	
	rows, err := databasePool.Query(
		context.Background(),
		queryStr,
		userId,
	)
	if err != nil {
		return items, err
	}
	defer rows.Close()
	
	var uri string
	var playCount uint64
	_, err = pgx.ForEachRow(rows, []any{&uri, &playCount}, func() error {
		items = append(items, uriByCount{Uri: uri, Count: playCount})
		return nil
	})
	if err != nil {
		return items, err
	}

	return items, nil
}

func GetTopAlbums(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s /user/top-albums", r.Method)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userToken := readUserToken(r)
	userId, err := readIdFromToken(userToken)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusNotAcceptable)
		return
	}

	albums, err := getTopItems(userId, "spotify_album_plays", "album_uri")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error fetching top albums:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string][]uriByCount{"albums": albums})
	if err != nil {
		log.Println("Error encoding response:", err)
	}
}

func GetTopTracks(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s /user/top-tracks", r.Method)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userToken := readUserToken(r)
	userId, err := readIdFromToken(userToken)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusNotAcceptable)
		return
	}

	tracks, err := getTopItems(userId, "spotify_plays", "track_uri")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error fetching top tracks:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string][]uriByCount{"tracks": tracks})
	if err != nil {
		log.Println("Error encoding response:", err)
	}
}

func GetTopArtists(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s /user/top-artists", r.Method)
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userToken := readUserToken(r)
	userId, err := readIdFromToken(userToken)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusNotAcceptable)
		return
	}

	artists, err := getTopItems(userId, "spotify_artist_plays", "artist_uri")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error fetching top artists:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string][]uriByCount{"artists": artists})
	if err != nil {
		log.Println("Error encoding response:", err)
	}
}
