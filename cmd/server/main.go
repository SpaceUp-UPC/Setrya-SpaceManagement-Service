package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	apidocs "github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/api"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/application"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/infrastructure/iam"
	mysqlrepo "github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/infrastructure/mysql"
	"github.com/SpaceUp-UPC/Setrya-SpaceManagement-Service/internal/interfaces/rest"
)

func main() {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "sentrya:sentrya@tcp(localhost:3306)/space_management?parseTime=true"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	repository := mysqlrepo.Repository{DB: db}
	app := application.Service{
		Spaces:        repository,
		DevicesRepo:   repository,
		ReviewsRepo:   repository,
		Installations: repository,
	}
	iamClient := iam.Client{
		BaseURL: os.Getenv("IAM_BASE_URL"),
		HTTP:    &http.Client{Timeout: 5 * time.Second},
	}
	installationHandler := rest.InstallationHandler{App: app, IAM: iamClient}
	mux := http.NewServeMux()
	spaceHandler := rest.Handler{App: app, IAM: iamClient}
	mux.Handle("/api/v1/spaces", spaceHandler)
	mux.Handle("/api/v1/spaces/", spaceHandler)
	mux.Handle("/api/v1/projects/", rest.SpaceLookupHandler{App: app})
	mux.Handle("/api/v1/owners/", rest.OwnerSpacesHandler{App: app, IAM: iamClient})
	mux.Handle("/api/v1/installation-requests", installationHandler)
	mux.Handle("/api/v1/installation-requests/", installationHandler)
	mux.Handle("/api/v1/owners/me/installation-requests", installationHandler)
	mux.Handle("/api/v1/implementers/me/installation-requests", installationHandler)
	mux.Handle("/api/v1/implementers/me/installations", installationHandler)
	mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		data, err := apidocs.Files.ReadFile("openapi.yaml")
		if err != nil {
			http.Error(w, "OpenAPI document unavailable", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>Setrya - Space Management</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.34.1/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.34.1/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.onload = () => {
      SwaggerUIBundle({
        url: "/openapi.yaml",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis],
        layout: "BaseLayout"
      });
    };
  </script>
</body>
</html>`))
	})

	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8081"
		}
		address = ":" + port
	}
	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Space Management listening on %s", address)
	log.Fatal(server.ListenAndServe())
}
