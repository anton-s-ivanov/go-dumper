package processinfo

import (
	"fmt"
	"time"
)

const (
	RED   = "\033[31m"
	GREEN = "\033[32m"
	RESET = "\033[0m"
)

// Получить строку зеленого цвета.
func GetGreenString(str string) {
	fmt.Printf("%s%s%s\n", GREEN, str, RESET)
}

// Получить строку красного цвета.
func GetRedString(str string) {
	fmt.Printf("%s%s%s\n", RED, str, RESET)
}

// Запустить консольный индикатор процесса.
func RotationIndicator(stopChan <-chan bool) {
	positions := map[string]string{
		"—":  "\\",
		"\\": "|",
		"|":  "/",
		"/":  "—",
	}

	current := "—"

	for {
		select {
		case <-stopChan:
			return
		default:
			current = positions[current]
			fmt.Printf("   %s\r", current)
			time.Sleep(200 * time.Millisecond)
		}
	}
}
