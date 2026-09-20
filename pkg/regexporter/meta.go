package regexporter

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var RegisterMetadataRegex regexp.Regexp = *regexp.MustCompile(`<p class="number">([0-9\.]*)</p>`)

type RegisterMetadata struct {
	Total      prometheus.Gauge
	LastMonth  prometheus.Gauge
	Last24h    prometheus.Gauge
	Registrars prometheus.Gauge
}

func FetchMetadata() (*RegisterMetadata, error) {
	res, err := http.Get("https://www.register.si/")
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	matches := RegisterMetadataRegex.FindAllSubmatch(body, -1)
	if len(matches) < 4 {
		return nil, fmt.Errorf("not enough matches found for metadata")
	}

	total, err := strconv.ParseInt(strings.ReplaceAll(string(matches[0][1]), ".", ""), 10, 64)
	if err != nil {
		return nil, err
	}

	lastMonth, err := strconv.ParseInt(strings.ReplaceAll(string(matches[1][1]), ".", ""), 10, 64)
	if err != nil {
		return nil, err
	}

	last24h, err := strconv.ParseInt(strings.ReplaceAll(string(matches[2][1]), ".", ""), 10, 64)
	if err != nil {
		return nil, err
	}

	registrars, err := strconv.ParseInt(strings.ReplaceAll(string(matches[3][1]), ".", ""), 10, 64)
	if err != nil {
		return nil, err
	}

	meta := &RegisterMetadata{
		Total: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_total_domains",
			Help: "Total number of domains in the register",
		}),
		LastMonth: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domains_last_month",
			Help: "Number of domains registered in the last month",
		}),
		Last24h: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_domains_last_24h",
			Help: "Number of domains registered in the last 24 hours",
		}),
		Registrars: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "regexporter_total_registrars",
			Help: "Total number of registrars in the register",
		}),
	}
	meta.Total.Set(float64(total))
	meta.LastMonth.Set(float64(lastMonth))
	meta.Last24h.Set(float64(last24h))
	meta.Registrars.Set(float64(registrars))

	return meta, nil
}
