package regexporter

import (
	"regexp"

	"github.com/prometheus/client_golang/prometheus"
)

type ProbeResult struct {
	Regex *regexp.Regexp
	Gauge prometheus.Gauge
}

func NewProbeResult() map[string]ProbeResult {
	var probes = make(map[string]ProbeResult)
	probes["success"] = ProbeResult{
		Regex: regexp.MustCompile(`<div\s+id="whois_result_success">`),
		Gauge: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domain_probe_success",
			Help: "Indicates if the domain probe was successful (1 for success, 0 for failure)",
		}),
	}
	probes["created"] = ProbeResult{
		Regex: regexp.MustCompile(`<span\s+id="ustvarjeno_[a-f0-9]+">([^<]+)</span>`),
		Gauge: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domain_created_timestamp",
			Help: "Creation timestamp of the domain",
		}),
	}
	probes["expires"] = ProbeResult{
		Regex: regexp.MustCompile(`<span\s+id="potece_cez_[a-f0-9]+">([^<]+)</span>`),
		Gauge: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domain_expires_timestamp",
			Help: "Expiration time of the domain in days",
		}),
	}
	probes["deletion"] = ProbeResult{
		Regex: regexp.MustCompile(`<span\s+id="cas_do_izbrisa_[a-f0-9]+">([^<]+)</span>`),
		Gauge: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domain_deletion_timestamp",
			Help: "Deletion time of the domain in days",
		}),
	}

	probes["success"].Gauge.Set(0)
	probes["created"].Gauge.Set(0)
	probes["expires"].Gauge.Set(0)
	probes["deletion"].Gauge.Set(0)

	return probes
}
