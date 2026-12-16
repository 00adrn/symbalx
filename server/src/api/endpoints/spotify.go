package endpoints

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

func UpdateSpotifyInfo(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s on /spotify/update", r.Method)
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userToken := readUserToken(r)
	userId, err := readIdFromToken(userToken)
	if err != nil {
		http.Error(w, "Error: Missing or invalid user token", http.StatusNotAcceptable)
		return
	}

	var data SpotifyTokens
	err = json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		log.Println("Error reading body")
		return
	}

	_, err = databasePool.Exec(
		context.Background(),
		"INSERT INTO spotify_tokens (user_id, spotify_token, refresh_token) VALUES ($1, $2, $3) ON CONFLICT (user_id) DO UPDATE SET spotify_token = EXCLUDED.spotify_token, refresh_token = EXCLUDED.refresh_token",
		userId, data.AccessToken, data.RefreshToken)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error updating spotify tokens:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	if err != nil {
		log.Println("Error encoding response:", err)
	}
}
