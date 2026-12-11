package planet

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewServer() (*http.Server, error) {
	swagger, err := openapi3.NewLoader().LoadFromFile("docs/openapi.yaml")
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()
	r.Use(requestLogger)
	r.Use(middleware.OapiRequestValidatorWithOptions(swagger, &middleware.Options{
		DoNotValidateServers: true,
		Prefix:               "/api/v1",
	}))
	HandlerWithOptions(Unimplemented{}, ChiServerOptions{
		BaseRouter: r,
		BaseURL:    "/api/v1",
	})

	return &http.Server{Handler: r}, nil
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			slog.Info("HTTP request",
				"method", r.Method,
				"path", r.URL.Path,
				"duration", time.Since(start),
			)
		}()
		next.ServeHTTP(w, r)
	})
}
