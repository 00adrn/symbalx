package endpoints

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

func GetProfile(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s on /user/profile", r.Method)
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

	var userData ProfileData
	err = databasePool.QueryRow(
		context.Background(),
		"SELECT username, email FROM users WHERE user_id = $1",
		userId).Scan(&userData.Username, &userData.Email)
	if err != nil {
		http.Error(w, "ID not found", http.StatusNotFound)
		return
	}

	err = databasePool.QueryRow(
		context.Background(),
		"SELECT spotify_token FROM spotify_tokens WHERE user_id = $1",
		userId).Scan(&userData.AccessToken)
	if err != nil {
		log.Printf("Spotify Access token for %s not found", userData.Username)
	}

	log.Printf("Read user data for %s\n", userData.Username)

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(userData)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
