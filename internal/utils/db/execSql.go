package db

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
	"update-test_server-db/internal/utils/ssh"

	go_ssh "golang.org/x/crypto/ssh"
)

// Выполнить SQL-команды на удаленном сервере.
func ExecSqlRemote(baseSqlCmd string, dbPassword string, sshParams ssh.SSHParams, sqlCommands []string) error {
	client, err := sshParams.GetClient()
	if err != nil {
		return fmt.Errorf("get client error: %v", err)
	}
	defer client.Close()

	var command string

	for _, sqlCommand := range sqlCommands {
		if sqlCommand == "" {
			continue
		}

		command = fmt.Sprintf("%s \"%s;\"", baseSqlCmd, sqlCommand)

		session, err := client.NewSession()
		if err != nil {
			return fmt.Errorf("new session error: %v", err)
		}
		defer session.Close()

		modes := go_ssh.TerminalModes{
			go_ssh.ECHO:          0,
			go_ssh.TTY_OP_ISPEED: 14400,
			go_ssh.TTY_OP_OSPEED: 14400,
		}
		if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
			return fmt.Errorf("ExecSqlRemote: request for pseudo terminal failed: %v", err)
		}

		stdin, err := session.StdinPipe()
		if err != nil {
			return fmt.Errorf("StdinPipe error: %v", err)
		}

		go func(dbPassword string) {
			defer stdin.Close()
			time.Sleep(500 * time.Millisecond)
			stdin.Write([]byte(dbPassword + "\n"))
		}(dbPassword)

		err = session.Run(command)
		if err != nil {
			return fmt.Errorf("failed ExecSqlRemote: %s, %v", command, err)
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}

// Выполнить SQL-команды на локальном сервере.
func ExecSqlLocal(baseSqlCmd string, dbPassword string, sqlCommands []string) error {
	var cParts []string

	for _, sqlCommand := range sqlCommands {
		cParts = strings.Fields(baseSqlCmd)
		cParts = append(cParts, sqlCommand)

		command := exec.Command(cParts[0], cParts[1:]...)

		reader, writer := io.Pipe()
		command.Stdin = reader
		defer reader.Close()

		if err := command.Start(); err != nil {
			writer.Close()
			return fmt.Errorf("failed start ExecSqlLocal %v, command: %s", err, command)
		}

		_, err := io.WriteString(writer, dbPassword+"\n")
		if err != nil {
			writer.Close()
			return fmt.Errorf("password write error: %v", err)
		}
		writer.Close()

		if err := command.Wait(); err != nil {
			return fmt.Errorf("failed ExecSqlLocal %v, command: %s", err, command)
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}
