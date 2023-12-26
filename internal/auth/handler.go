package auth

import (
	"encoding/json"
	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/validator"
	"movie-go-graph/ent"
	"movie-go-graph/ent/user"
	"net/http"
)

func Handler(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(jwtmiddleware.ContextKey{}).(*validator.ValidatedClaims)
		if !ok {
			// return bad request
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		resp, err := json.Marshal(claims)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		client.User.Create().
			SetEntityId(claims.RegisteredClaims.Subject).
			OnConflictColumns(user.FieldEntityId).
			DoNothing()

		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)

	}
}
