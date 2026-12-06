package endpoints

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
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

type LoginData struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type RegisterData struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ProfileData struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	AccessToken string `json:"access_token"`
}

type SpotifyTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type spotifyTrackUri struct {
	Uri string `json:"uri"`
}

type spotifyTrackItem struct {
	Track spotifyTrackUri `json:"track"`
}

type SpotifyTrackHistory struct {
	Items []spotifyTrackItem `json:"items"`
}

type uriByCount struct {
	Uri   string `json:"uri"`
	Count uint64 `json:"count"`
}

func prepareResponse(w http.ResponseWriter, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(statusCode)
}

func checkAuthorization(w http.ResponseWriter, r *http.Request) bool {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing authorization header", http.StatusUnauthorized)
		return false
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == authHeader {
		http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
		return false
	}

	if token != backendKey {
		http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
		return false
	}

	return true
}

func generateToken(userId string, expirationTime time.Time) (string, error) {
	claims := &Claims{
		UserID: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func readIdFromToken(tokenString string) (string, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return "", err
	}

	return claims.UserID, nil
}

func readUserToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == authHeader {
		return ""
	}

	return token
}

func AccountLogin(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s on /auth/login", r.Method)
	if r.Method != http.MethodPost {
		prepareResponse(w, http.StatusMethodNotAllowed)
		return
	}

	if !checkAuthorization(w, r) {
		return
	}

	var loginData LoginData
	err := json.NewDecoder(r.Body).Decode(&loginData)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	var storedPassword string
	var userID string
	err = databasePool.QueryRow(
		context.Background(),
		"SELECT user_id, password_hash FROM users WHERE email = $1",
		loginData.Email).Scan(&userID, &storedPassword)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			log.Println("Error fetching user:", err)
		}
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(loginData.Password))
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	tokenString, err := generateToken(userID, expirationTime)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error signing token:", err)
		return
	}

	prepareResponse(w, http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
	log.Println("User logged in successfully")
}

func AccountRegister(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s on /auth/register", r.Method)
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if !checkAuthorization(w, r) {
		return
	}

	var data RegisterData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	log.Println("Attempting to create user with email and username: ", data.Email, data.Username)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Error hashing password:", err)
		return
	}

	var newUserID string
	err = databasePool.QueryRow(
		context.Background(),
		"INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING user_id",
		data.Username, data.Email, string(hashedPassword)).Scan(&newUserID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "Username or email already exists", http.StatusConflict)
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			log.Println("User insertion error:", err)
		}
		return
	}

	log.Println("User created successfully with ID:", newUserID)

	expirationTime := time.Now().Add(24 * time.Hour)
	tokenString, err := generateToken(newUserID, expirationTime)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		log.Println("Token signage error:", err)
		return
	}

	prepareResponse(w, http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString, "expires": expirationTime.Format(time.RFC3339)})
	log.Println("User successfully registered")
}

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
