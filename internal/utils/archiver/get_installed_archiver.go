package archiver

import (
	"fmt"
	"os/exec"
	"strings"
	"update-test_server-db/internal/utils/ssh"

	go_ssh "golang.org/x/crypto/ssh"
)

var archivers = [2]string{"pigz", "gzip"}

// Определяем какой ахиватор использовать. Приоритет pigz - если установлен.
func GetArchiver(sshParams ssh.SSHParams) (string, error) {
	if sshParams.Host != "" {
		return GetInstalledArchiverRemote(sshParams)
	}

	return GetInstalledArchiverLocal(), nil
}

// Определить тип установленного архиватора локально.
func GetInstalledArchiverLocal() (archiver string) {
	for _, archiver = range archivers {
		isExists := isProgramExistsLocal(archiver)
		if isExists {
			return
		}
	}

	return ""
}

// Проверить установлена ли программа локально.
func isProgramExistsLocal(name string) bool {
	cmd := exec.Command("which", name)

	output, err := cmd.Output()

	if err != nil {
		return false
	}

	if strings.TrimSpace(string(output)) != "" {
		return true
	}

	return false
}

// Определить тип установленного архиватора на удаленном сервере.
func GetInstalledArchiverRemote(sshParams ssh.SSHParams) (archiver string, err error) {
	client, err := sshParams.GetClient()
	if err != nil {
		return "", fmt.Errorf("GetInstalledArchiverRemote get client error: %v", err)
	}
	defer client.Close()

	for _, archiver = range archivers {
		isExists := isProgramExistsRemote(archiver, client)
		if isExists {
			return archiver, nil
		}
	}

	return "", nil
}

// Проверить установлена ли программа на удаленном сервере.
func isProgramExistsRemote(name string, client *go_ssh.Client) bool {
	session, _ := client.NewSession()
	defer session.Close()

	notInstalledSign := "not_installed"

	cmd := fmt.Sprintf("which %s || echo '%s'", name, notInstalledSign)

	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return false
	}

	result := strings.TrimSpace(string(output))

	if strings.Contains(result, fmt.Sprintf("no %s in", name)) {
		return false
	}

	if result != notInstalledSign && result != "" {
		return true
	}

	return false
}
