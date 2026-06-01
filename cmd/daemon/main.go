package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"

	"github.com/Gappylul/PiPulse/internal/system"
)

const listenPort = ":7777"

func main() {
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/action/reboot", handleReboot)

	fmt.Printf("🍰 PiPulse daemon listening on local port %s...\n", listenPort)
	if err := http.ListenAndServe(listenPort, nil); err != nil {
		fmt.Printf("[Fatal] Server failed: %v\n", err)
	}
}

func handleStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	stats, err := system.GetStats()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "could not read hardware metrics"}`))
		return
	}

	_ = json.NewEncoder(w).Encode(stats)
}

func handleReboot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(`{"message": "Reboot command sent successfully..."}`))

	go func() {
		cmd := exec.Command("shutdown", "-r", "now")
		_ = cmd.Run()
	}()
}
