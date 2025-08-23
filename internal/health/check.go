package health

import (
	"log"
	"net/http"
)

func LivenessHandler(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("ok")); err != nil {
		// You can log the error, or ignore it explicitly
		log.Printf("failed to write response: %v", err)
	}
}

func ReadinessHandler(readyChecks ...func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for _, check := range readyChecks {
			if err := check(); err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("ready")); err != nil {
			// Optionally log the error
			log.Printf("failed to write readiness response: %v", err)
		}
	}
}
