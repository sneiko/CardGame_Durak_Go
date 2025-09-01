package schema

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"durak-server/internal/infrastructure/graph/mw"
	"durak-server/pkg/tgutils"
)

func Auth() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var inputDataBytes []byte
		if _, err := r.Body.Read(inputDataBytes); err != nil {
			slog.Error("error reading request body", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		result, err := tgutils.ValidateAuthData(string(inputDataBytes), "", time.Hour)
		if err != nil {
			slog.Error("error validating auth data", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		tgid := result.User.ID

		accessToken, err := mw.BuildToken(tgid)
		if err != nil {
			slog.Error("error building token", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		data, err := json.Marshal(struct {
			AccessToken string `json:"access_token"`
		}{
			AccessToken: accessToken,
		})
		if err != nil {
			slog.Error("error marshalling json data", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(data); err != nil {
			slog.Error("error writing response", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		return
	}
}
