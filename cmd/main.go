package main

import (
	"context"
	"go-bash-api/internal/api"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	servers := []*http.Server{
		makeServer(":8080", map[string]http.HandlerFunc{
			"/create": api.CreateHandler,
		}),
		makeServer(":8081", map[string]http.HandlerFunc{
			"/callback": api.CallbackHandler,
		}),
	}

	for _, srv := range servers {
		go runServer(srv)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Graceful shutdown...:")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Shurdown error: %v", err)
		}
	}
}

func makeServer(port string, routes map[string]http.HandlerFunc) *http.Server {
	mux := http.NewServeMux()

	for path, handler := range routes {
		mux.HandleFunc(path, handler)
	}

	return &http.Server{
		Addr:         port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}

func runServer(srv *http.Server) {
	log.Printf("Server started on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server %s failed: %v", srv.Addr, err)
	}
}

// func createHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
// }

// func callbackHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	w.WriteHeader(http.StatusOK)
// }
