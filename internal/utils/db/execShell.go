package db

import (
	"fmt"
	"os/exec"
	"strings"
	"update-test_server-db/internal/utils/ssh"
)

// Выполнить консольные команды на удаленном сервере.
func ExecShellCommandsRemote(sshParams ssh.SSHParams, shellCommands []string) error {
	client, err := sshParams.GetClient()
	if err != nil {
		return fmt.Errorf("get client error: %v", err)
	}
	defer client.Close()

	for _, command := range shellCommands {
		if command == "" {
			continue
		}

		session, err := client.NewSession()
		if err != nil {
			return fmt.Errorf("new session error: %v", err)
		}
		defer session.Close()

		err = session.Run(command)
		if err != nil {
			return fmt.Errorf("failed ExecSqlRemote: %s, %v", command, err)
		}
	}

	return nil
}

// Выполнить консольные команды на локальном сервере.
func ExecShellCommandsLocal(shellCommands []string) error {
	for _, command := range shellCommands {
		if command == "" {
			continue
		}

		cmdParts := strings.Fields(command)

		cmd := exec.Command(cmdParts[0], cmdParts[1:]...)

		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("ExecShellCommandsLocal failed: %s, %v", cmd, err)
		}
	}

	return nil
}
