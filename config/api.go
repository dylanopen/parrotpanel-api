package config

import (
	"encoding/json"
	"os"
)

type PortConfig struct {
	Api     uint16
	Minimum uint16
	Maximum uint16
}

type ApiConfig struct {
	Port PortConfig
}

var Config ApiConfig

func LoadConfig() ApiConfig {
	jsonFile, err := os.Open("apiconfig.json")
	if err != nil {
		panic("Error opening apiconfig.json: " + err.Error())
	}
	defer jsonFile.Close()

	var config ApiConfig

	err = json.NewDecoder(jsonFile).Decode(&config)
	if err != nil {
		panic("Error parsing apiconfig.json: " + err.Error())
	}

	return config
}
