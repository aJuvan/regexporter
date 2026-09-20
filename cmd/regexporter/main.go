package main

import (
	"fmt"
	"net/http"

	"github.com/aJuvan/regexporter/pkg/regexporter"
)

func main() {
	http.HandleFunc("/meta", regexporter.MetadataHandler)
	http.HandleFunc("/probe", regexporter.ProbeHandler)
	fmt.Println("[INFO] Starting regexporter on :9116")
	if err := http.ListenAndServe(":9116", nil); err != nil {
		fmt.Printf("[ERROR] Error starting server: %v\n", err)
	}
}
