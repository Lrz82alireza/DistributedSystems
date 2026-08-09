package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	ID          string   `json:"id"`
	Port        int      `json:"port"`
	Peers       []string `json:"peers"`
	Consistency string   `json:"consistency"`
	QuorumSize  int      `json:"quorumSize"`
	DelayMS     int      `json:"delayMS"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	err = json.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
