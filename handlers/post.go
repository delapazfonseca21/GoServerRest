package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"servidor-proyecto/models"
	"servidor-proyecto/repository"
	"servidor-proyecto/server"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt"
	"github.com/gorilla/mux"
	"github.com/segmentio/ksuid"
)

type UpsertPostRequest struct {
	PostContent string `json:"post_content"`
}
type PostResponse struct {
	Id          string `json:"id"`
	PostContent string `json:"post_content"`
}
type PostUpdateResponse struct {
	Mensaje string `json:"mensaje"`
}

func InsertPostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		fmt.Printf("Encabezado Authorization en MeHandler: %q\n", authHeader)
		if authHeader == "" {
			http.Error(w, "authorization header is missing", http.StatusUnauthorized)
			return
		}

		// Verificar el prefijo Bearer
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			http.Error(w, "invalid authorization token format", http.StatusUnauthorized)
			return
		}

		// Extraer y limpiar el token
		tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
		tokenString = strings.TrimSpace(tokenString)
		fmt.Printf("Token en MeHandler: %q\n", tokenString) // Log para depuración

		// Parsear el token
		token, err := jwt.ParseWithClaims(tokenString, &models.AppClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(s.Config().JWTSecret), nil
		})
		if err != nil {
			fmt.Printf("Error al parsear el token en MeHandler: %v\n", err) // Log para depuración
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if claims, ok := token.Claims.(*models.AppClaims); ok && token.Valid {
			var postRequest = UpsertPostRequest{}
			if err := json.NewDecoder(r.Body).Decode(&postRequest); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			id, err := ksuid.NewRandom()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			post := models.Post{
				PostId:      id.String(),
				UserId:      strconv.FormatInt(claims.UserId, 10),
				PostContend: postRequest.PostContent,
			}
			err = repository.InsertPost(r.Context(), &post)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			var postMessage = models.WebsocketMessage{
				Type:   "Post creado",
				Pyload: post,
			}
			s.Hub().Broadcast(postMessage, nil)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(PostResponse{
				Id:          post.PostId,
				PostContent: post.PostContend,
			})
		} else {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}
	}
}

func GetPostByIdHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := mux.Vars(r)
		post, err := repository.GetPostById(r.Context(), params["id"])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(post)
	}
}

func UpdatePostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		fmt.Printf("Encabezado Authorization en MeHandler: %q\n", authHeader)
		if authHeader == "" {
			http.Error(w, "authorization header is missing", http.StatusUnauthorized)
			return
		}

		// Verificar el prefijo Bearer
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			http.Error(w, "invalid authorization token format", http.StatusUnauthorized)
			return
		}

		// Extraer y limpiar el token
		params := mux.Vars(r)
		tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
		tokenString = strings.TrimSpace(tokenString)
		fmt.Printf("Token en MeHandler: %q\n", tokenString)

		// Parsear el token
		token, err := jwt.ParseWithClaims(tokenString, &models.AppClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(s.Config().JWTSecret), nil
		})
		if err != nil {
			fmt.Printf("Error al parsear el token en MeHandler: %v\n", err) // Log para depuración
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if claims, ok := token.Claims.(*models.AppClaims); ok && token.Valid {
			var postRequest = UpsertPostRequest{}
			if err := json.NewDecoder(r.Body).Decode(&postRequest); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			post := models.Post{
				PostId:      params["id"],
				UserId:      strconv.FormatInt(claims.UserId, 10),
				PostContend: postRequest.PostContent,
			}
			err = repository.UpdatePost(r.Context(), &post)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(PostUpdateResponse{
				Mensaje: "El comentario fue actualizado",
			})
		} else {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}
	}
}

func DeletePost(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		fmt.Printf("Encabezado Authorization en MeHandler: %q\n", authHeader)
		if authHeader == "" {
			http.Error(w, "authorization header is missing", http.StatusUnauthorized)
			return
		}

		// Verificar el prefijo Bearer
		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			http.Error(w, "invalid authorization token format", http.StatusUnauthorized)
			return
		}

		// Extraer y limpiar el token
		params := mux.Vars(r)
		tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
		tokenString = strings.TrimSpace(tokenString)
		fmt.Printf("Token en MeHandler: %q\n", tokenString)

		// Parsear el token
		token, err := jwt.ParseWithClaims(tokenString, &models.AppClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(s.Config().JWTSecret), nil
		})
		if err != nil {
			fmt.Printf("Error al parsear el token en MeHandler: %v\n", err) // Log para depuración
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		if claims, ok := token.Claims.(*models.AppClaims); ok && token.Valid {
			var newUserId = strconv.FormatInt(claims.UserId, 10)
			err = repository.DeletePost(r.Context(), params["id"], newUserId)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(PostUpdateResponse{
				Mensaje: "El comentario fue eliminado con éxito",
			})
		} else {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}
	}
}

func ListPostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		pageStr := r.URL.Query().Get("page")
		var page = uint64(0)
		if pageStr != "" {
			page, err = strconv.ParseUint(pageStr, 10, 64)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
		}
		posts, err := repository.ListPost(r.Context(), page)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(posts)
	}
}
