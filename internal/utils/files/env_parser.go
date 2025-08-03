package files

import (
	"strings"
)

// Получить значения ENV-переменных по заданным ключам.
func GetEnvValues(keys []string, fileContent string) ([]string, error) {
	res := make([]string, len(keys))

	envMap := parseEnv(fileContent)

	for index, key := range keys {
		res[index] = envMap[key]
	}

	return res, nil
}

// Получить мапу ключ-значение из ENV-файла.
func parseEnv(envString string) map[string]string {
	envMap := make(map[string]string)

	lines := strings.Split(envString, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Split(line, "=")

		if len(parts) != 2 {
			continue
		}

		value := strings.Split(parts[1], " #")[0]

		key := strings.TrimSpace(parts[0])
		value = strings.TrimSpace(value)

		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			value = strings.Trim(value, "'\"")
		}

		envMap[key] = value
	}

	return envMap
}
