package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type ServiceConfig struct {
	Name       string `json:"name"`
	URLHealth  string `json:"url_health"`
	Namespace  string `json:"namespace,omitempty"`
	Deployment string `json:"deployment,omitempty"`
}

type servicesFile struct {
	Services []ServiceConfig `json:"services"`
}

func loadServices(path string) ([]ServiceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var file servicesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	for index, service := range file.Services {
		if service.Name == "" {
			return nil, fmt.Errorf("service #%d: name is required", index)
		}
		if service.URLHealth == "" {
			return nil, fmt.Errorf("service %q: url_health is required", service.Name)
		}
	}

	return file.Services, nil
}
