package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	proxyFile        = "proxies.txt"
	outputFile       = "docker-compose.yml"
	imageName        = "sansalfian/ingestion-bi5:1.0.0"
	volumePath       = "/home/sans/geonera/ingestion/resources:/app/resources"
	overallStartDate = "2026-04-11"
	overallEndDate   = "2026-04-12"
	dateFormat       = "2006-01-02" // Layout format for parsing dates in Go
)

type Service struct {
	Image         string   `yaml:"image"`
	ContainerName string   `yaml:"container_name"`
	Restart       string   `yaml:"restart,omitempty"`
	Environment   []string `yaml:"environment"`
	Volumes       []string `yaml:"volumes"`
}

type ComposeConfig struct {
	Version  string             `yaml:"version"`
	Services map[string]Service `yaml:"services"`
}

func main() {
	proxyData, err := os.ReadFile(proxyFile)
	if err != nil {
		log.Printf("Warning: Proxy file '%s' not found. Continuing without proxies.", proxyFile)
		proxyData = []byte{} // Treat as empty
	}

	proxies := strings.Split(strings.TrimSpace(string(proxyData)), "\n")
	if len(proxies) == 1 && proxies[0] == "" {
		proxies = []string{}
	}

	numContainers := len(proxies)
	if numContainers == 0 {
		log.Println("Proxy file is empty. Generating a single service without a proxy.")
		numContainers = 1 // Generate one service
	}

	startDateObj, err := time.Parse(dateFormat, overallStartDate)
	if err != nil {
		log.Fatalf("Error parsing start date: %v", err)
	}
	endDateObj, err := time.Parse(dateFormat, overallEndDate)
	if err != nil {
		log.Fatalf("Error parsing end date: %v", err)
	}

	totalDays := int(endDateObj.Sub(startDateObj).Hours()/24) + 1
	daysPerContainer := totalDays / numContainers
	extraDays := totalDays % numContainers
	composeConfig := ComposeConfig{
		Version:  "3.8",
		Services: make(map[string]Service),
	}

	currentStartDate := startDateObj

	for i := 0; i < numContainers; i++ {
		serviceNumber := i + 1
		serviceName := fmt.Sprintf("ingestion-%d", serviceNumber)

		interval := daysPerContainer
		if i < extraDays {
			interval++
		}

		currentEndDate := currentStartDate.AddDate(0, 0, interval-1)
		if currentEndDate.After(endDateObj) {
			currentEndDate = endDateObj
		}

		containerName := fmt.Sprintf("ingestion-bi5-job-%d", serviceNumber)

		environment := []string{
			fmt.Sprintf("START_DATE=%s", currentStartDate.Format(dateFormat)),
			fmt.Sprintf("END_DATE=%s", currentEndDate.Format(dateFormat)),
		}

		if len(proxies) > 0 {
			proxyAddress := strings.TrimSpace(proxies[i])
			if proxyAddress != "" {
				environment = append(environment, fmt.Sprintf("HTTPS_PROXY=http://%s", proxyAddress))
				environment = append(environment, fmt.Sprintf("HTTP_PROXY=http://%s", proxyAddress))
			}
		}

		service := Service{
			Image:         imageName,
			ContainerName: containerName,
			Restart:       "always",
			Environment:   environment,
			Volumes:       []string{volumePath},
		}

		composeConfig.Services[serviceName] = service
		currentStartDate = currentEndDate.AddDate(0, 0, 1)
	}

	yamlData, err := yaml.Marshal(&composeConfig)
	if err != nil {
		log.Fatalf("Failed to generate YAML: %v", err)
	}

	err = os.WriteFile(outputFile, yamlData, 0644)
	if err != nil {
		log.Fatalf("Failed to write file: %v", err)
	}

	fmt.Printf("Success! File '%s' with %d services has been created.\n", outputFile, len(composeConfig.Services))
	fmt.Printf("The date range from %s to %s has been divided.\n", overallStartDate, overallEndDate)
}
