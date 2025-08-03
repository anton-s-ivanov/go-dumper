package config

import (
	"encoding/json"
	"os"
	"strings"
)

func Load(fileName string) (config Configuration, err error) {
	var data []byte

	data, err = os.ReadFile(fileName)

	if err == nil {
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		m := map[string]interface{}{}
		err = decoder.Decode(&m)

		if err == nil {
			config = &DefaultConfig{configData: m}
		}
	}

	return
}

func GetConfigMap() (data map[string]interface{}, err error) {
	jsonData, err := os.ReadFile(ConfigFile)

	if err != nil {
		panic(err)
	}

	json.Unmarshal([]byte(jsonData), &data)

	return
}
