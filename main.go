package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

var tpl = template.Must(template.New("").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).ParseGlob("templates/*.html"))

func main() {
	connectDB()
	defer db.Close()
	go cleanupSessions()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", loginHandler)
	mux.HandleFunc("POST /login", loginHandler)
	mux.HandleFunc("POST /logout", logoutHandler)
	mux.HandleFunc("POST /api/login", apiLoginHandler)

	mux.HandleFunc("GET /{$}", requireLogin(indexHandler))
	mux.HandleFunc("/create", requireLogin(createHandler))
	mux.HandleFunc("/edit", requireLogin(editHandler))
	mux.HandleFunc("GET /api-demo", requireLogin(apiDemoHandler))

	mux.HandleFunc("POST /delete", requireAdmin(deleteHandler))
	mux.HandleFunc("/users", requireAdmin(usersHandler))

	mux.HandleFunc("GET /api/me", apiRequireLogin(apiMeHandler))
	mux.HandleFunc("POST /api/logout", apiRequireLogin(apiLogoutHandler))
	mux.HandleFunc("GET /api/majors", apiRequireLogin(apiListMajors))
	mux.HandleFunc("GET /api/students", apiRequireLogin(apiListStudents))
	mux.HandleFunc("GET /api/students/{id}", apiRequireLogin(apiGetStudent))
	mux.HandleFunc("POST /api/students", apiRequireLogin(apiCreateStudent))
	mux.HandleFunc("PUT /api/students/{id}", apiRequireLogin(apiUpdateStudent))
	mux.HandleFunc("DELETE /api/students/{id}", apiRequireAdmin(apiDeleteStudent))

	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr: addr, Handler: securityHeaders(limitBody(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Server running at http://localhost%s", addr)
	log.Fatal(srv.ListenAndServe())
}
