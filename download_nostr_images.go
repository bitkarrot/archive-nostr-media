package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	// Configuration
	jsonFile := "bk_events_damus_2MAY2022_8JUN2023.json"
	outputDir := "downloaded_media_2022-05-02_2023-06-08"
	urlPattern := `https://[^\s"]+\.(jpg|jpeg|png|gif|webp|bmp|svg|tiff|mp4|mov|avi|mkv|webm|m4v)`

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		panic(err)
	}

	// Open JSON file
	file, err := os.Open(jsonFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Parse NDJSON (newline-delimited JSON)
	var events []map[string]interface{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var event map[string]interface{}
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			println("Error parsing line:", err.Error())
			continue
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Extract URLs
	re := regexp.MustCompile(urlPattern)
	urls := []string{}
	for _, event := range events {
		content, ok := event["content"].(string)
		if ok {
			found := re.FindAllString(content, -1)
			urls = append(urls, found...)
		}
	}

	// Download files
	for _, url := range urls {
		filename := filepath.Join(outputDir, filepath.Base(url))
		resp, err := http.Get(url)
		if err != nil {
			println("Error downloading", url, ":", err.Error())
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			println("Failed to download", url, ":", resp.Status)
			continue
		}

		file, err := os.Create(filename)
		if err != nil {
			println("Error creating file", filename, ":", err.Error())
			continue
		}
		defer file.Close()

		_, err = io.Copy(file, resp.Body)
		if err != nil {
			println("Error writing file", filename, ":", err.Error())
			continue
		}
		println("Downloaded:", filename)
	}

	println("Found and attempted to download", len(urls), "files")
}
