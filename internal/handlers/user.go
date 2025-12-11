package handlers

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/TPizik/gophermart/internal/handlers/render"
	"github.com/TPizik/gophermart/internal/handlers/userctx"
)

func handleUserMe() http.Handler {
	type response struct {
		ID       uuid.UUID `json:"id"`
		Username string    `json:"username"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := userctx.FromContext(r.Context())
		render.JSON(w, response{ID: user.ID, Username: user.Username})
	})
}
