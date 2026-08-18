package api

import (
	"encoding/json"
	"fmt"
	"go-bash-api/internal/agent"
	"go-bash-api/internal/config"
	"go-bash-api/internal/ssh"
	"go-bash-api/internal/templates"
	"log"
	"net/http"
)

type CreateRequest struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
	Template string `json:"template"`
}

func CreateHandler(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req CreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		script, ok := templates.Scripts[req.Template]
		if !ok {
			http.Error(w, "Template not found", http.StatusNotFound)
			return
		}

		scriptPath := "/tmp/script.sh"
		createCmd := fmt.Sprintf("cat > %s << 'EOF'\n%s\nEOF\nchmod +x %s", scriptPath, script, scriptPath)
		if err := ssh.RunCommand(req.Host, req.User, req.Password, createCmd); err != nil {
			log.Printf("SSH error:  %v", err)
			http.Error(w, "Failed to create script", http.StatusInternalServerError)
			return
		}

		log.Printf("Script created on %s as %s", req.Host, scriptPath)

		callBackURL := fmt.Sprintf("http://%s:%s/callback", cfg.CallbackHost, cfg.PortCallback)

		agentScript := agent.GetAgentScript(callBackURL, scriptPath)

		installCmd := agent.InstallCommand(agentScript)

		if err := ssh.RunCommand(req.Host, req.User, req.Password, installCmd); err != nil {
			log.Printf("Agent install error: %v", err)
		} else {
			log.Printf("Agent installed on %s", req.Host)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "script_path": scriptPath})

	}
}
