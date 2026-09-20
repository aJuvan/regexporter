package regexporter

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func ProbeHandler(w http.ResponseWriter, r *http.Request) {
	module := r.URL.Query().Get("module")
	target := r.URL.Query().Get("target")

	fmt.Printf("[INFO] Received probe request for module: %s, target: %s\n", module, target)

	if module != "registry" {
		http.Error(w, "Unsupported module", http.StatusBadRequest)
		return
	}
	if target == "" {
		http.Error(w, "Missing target parameter", http.StatusBadRequest)
		return
	}

	data, err := Probe(target)
	if err != nil {
		fmt.Printf("[ERROR] Probe error: %v\n", err)
		http.Error(w, fmt.Sprintf("Probe error: %v", err), http.StatusInternalServerError)
		return
	}

	registry := prometheus.NewRegistry()
	for _, probe := range data {
		registry.MustRegister(probe.Gauge)
	}

	h := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	h.ServeHTTP(w, r)
}

func MetadataHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("[INFO] Received metadata request")

	registerMetadata, err := FetchMetadata()
	if err != nil {
		fmt.Printf("[ERROR] Metadata fetch error: %v\n", err)
		http.Error(w, fmt.Sprintf("Metadata fetch error: %v", err), http.StatusInternalServerError)
		return
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(registerMetadata.Total)
	registry.MustRegister(registerMetadata.LastMonth)
	registry.MustRegister(registerMetadata.Last24h)
	registry.MustRegister(registerMetadata.Registrars)

	h := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	h.ServeHTTP(w, r)
}
