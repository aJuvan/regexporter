package regexporter

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var Nonce string = "regexporter_nonce_12345"
var NonceRefreshedTime time.Time = time.Now().Add(-time.Hour)
var NonceLock = &sync.Mutex{}

var RegexNonce = regexp.MustCompile(`var whois = \{"ajax_url":"https://www\.register\.si/wp-admin/admin-ajax\.php","nonce":"([a-f0-9]+)"\};`)
var RegexDomain = regexp.MustCompile(`<span\s+id="domena_[a-f0-9]+">([^<]+)</span>`)

func Probe(target string) (map[string]ProbeResult, error) {
	probes := NewProbeResult()

	nonce, err := refreshNonce()
	if err != nil {
		return probes, err
	}

	res, err := http.PostForm("https://www.register.si/wp-admin/admin-ajax.php", map[string][]string{
		"_ajax_nonce": {nonce},
		"action":      {"get_whois_data"},
		"domain":      {target},
	})
	if err != nil {
		return probes, err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return probes, err
	}

	// Success
	success := RegexDomain.Match(body)
	if !success {
		return probes, nil
	}
	probes["success"].Gauge.Set(1)

	// Created
	matches := probes["created"].Regex.FindSubmatch(body)
	if len(matches) == 2 {
		data := strings.TrimSpace(string(matches[1]))
		createdTime, err := time.Parse("2006-01-02", data)
		if err != nil {
			return probes, err
		}
		probes["created"].Gauge.Set(float64(createdTime.Unix()))
	}

	// Expires
	matches = probes["expires"].Regex.FindSubmatch(body)
	if len(matches) == 2 {
		data := strings.TrimSpace(string(matches[1]))
		data = strings.Split(data, " ")[0]
		days, err := strconv.Atoi(data)
		if err != nil {
			return probes, err
		}
		probes["expires"].Gauge.Set(float64(days))
	}

	// Deletion
	matches = probes["deletion"].Regex.FindSubmatch(body)
	if len(matches) == 2 {
		data := strings.TrimSpace(string(matches[1]))
		data = strings.Split(data, " ")[0]
		days, err := strconv.Atoi(data)
		if err != nil {
			return probes, err
		}
		probes["deletion"].Gauge.Set(float64(days))
	}

	return probes, nil
}

func refreshNonce() (string, error) {
	NonceLock.Lock()
	defer NonceLock.Unlock()

	if time.Since(NonceRefreshedTime) < 15*time.Minute {
		return Nonce, nil
	}

	fmt.Println("[INFO] Refreshing nonce value")

	res, err := http.Get("https://www.registry.si/")
	if err != nil {
		return "", err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	matches := RegexNonce.FindSubmatch(body)
	if len(matches) != 2 {
		return "", fmt.Errorf("failed to extract nonce")
	}

	Nonce = string(matches[1])
	NonceRefreshedTime = time.Now()
	return Nonce, nil
}
