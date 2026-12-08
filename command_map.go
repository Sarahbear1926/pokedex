package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type locationAreaResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

func commandMap(cfg *config, args []string) error {
	return fetchLocationAreas(cfg, cfg.nextLocationsURL)
}

func commandMapBack(cfg *config, args []string) error {
	if cfg.previousLocationsURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return fetchLocationAreas(cfg, cfg.previousLocationsURL)
}

func fetchLocationAreas(cfg *config, url string) error {
	var data locationAreaResponse
	_, err := fetchCachedResponse(cfg, url, func(responseBytes []byte) error {
		return json.Unmarshal(responseBytes, &data)
	})
	if err != nil {
		return fmt.Errorf("couldn't fetch location areas: %w", err)
	}

	printLocationAreas(cfg, data)
	return nil
}

func fetchCachedResponse(cfg *config, url string, decode func([]byte) error) ([]byte, error) {
	if cachedBytes, ok := cfg.cache.Get(url); ok {
		if err := decode(cachedBytes); err != nil {
			return nil, fmt.Errorf("couldn't decode cached response: %w", err)
		}
		return cachedBytes, nil
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("request failed with status %s", resp.Status)
	}

	responseBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("couldn't read response: %w", err)
	}
	if err := decode(responseBytes); err != nil {
		return nil, fmt.Errorf("couldn't decode response: %w", err)
	}
	cfg.cache.Add(url, responseBytes)
	return responseBytes, nil
}

func printLocationAreas(cfg *config, data locationAreaResponse) {
	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.nextLocationsURL = data.Next
	cfg.previousLocationsURL = data.Previous
}
