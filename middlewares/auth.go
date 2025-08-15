package middlewares

import (
	"fmt"
	"log"
	"net/http"
	"servidor-proyecto/models"
	"servidor-proyecto/server"
	"strings"

	"github.com/golang-jwt/jwt"
)

var (
	NO_AUTH_NEEDED = []string{
		"login",
		"signup",
	}
)

func shouldCheckToken(rutas string) bool {
	for _, p := range NO_AUTH_NEEDED {
		if strings.Contains(rutas, p) {
			return false
		}
	}
	return true
}

func CheckAuthMiddleware(s server.Server) func(h http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !shouldCheckToken(r.URL.Path) {
				log.Println("Ruta no requiere autenticación:", r.URL.Path)
				next.ServeHTTP(w, r)
				return
			}

			// Obtener y loguear el encabezado Authorization
			authHeader := r.Header.Get("Authorization")
			log.Printf("Encabezado Authorization recibido: %q\n", authHeader)
			if authHeader == "" {
				http.Error(w, "authorization header is missing", http.StatusUnauthorized)
				return
			}

			// Verificar el prefijo Bearer
			const bearerPrefix = "Bearer "
			if !strings.HasPrefix(authHeader, bearerPrefix) {
				http.Error(w, "Formato de token de autorización inválido", http.StatusUnauthorized)
				return
			}

			// Extraer y limpiar el token
			tokenString := strings.TrimPrefix(authHeader, bearerPrefix)
			tokenString = strings.TrimSpace(tokenString)
			log.Printf("Token después de limpiar: %q\n", tokenString)

			// Verificar la cantidad de segmentos
			segments := strings.Split(tokenString, ".")
			log.Printf("Segmentos del token: %v (total: %d)\n", segments, len(segments))
			if len(segments) != 3 {
				http.Error(w, fmt.Sprintf("Token tiene %d segmentos, se esperan 3", len(segments)), http.StatusUnauthorized)
				return
			}

			// Loguear el secreto JWT (ofuscado por seguridad)
			log.Printf("Secreto JWT usado (primeros 4 caracteres): %q\n", string(s.Config().JWTSecret)[:4])

			// Parsear el token
			token, err := jwt.ParseWithClaims(tokenString, &models.AppClaims{}, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("Método de firma inesperado: %v", token.Header["alg"])
				}
				return []byte(s.Config().JWTSecret), nil
			})

			if err != nil {
				fmt.Printf("Error al parsear el token: %v\n", err)
				http.Error(w, fmt.Sprintf("Error al parsear el token: %v", err), http.StatusUnauthorized)
				return
			}

			if !token.Valid {
				fmt.Println("Token no válido")
				http.Error(w, "Token inválido", http.StatusUnauthorized)
				return
			}

			// Loguear los claims (para depuración)
			if claims, ok := token.Claims.(*models.AppClaims); ok {
				fmt.Printf("Claims extraídos: UserID=%d, Exp=%d\n", claims.UserId, claims.ExpiresAt)
			}

			next.ServeHTTP(w, r)
		})
	}
}
