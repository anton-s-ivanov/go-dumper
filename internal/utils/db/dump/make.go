package dump

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
	"update-test_server-db/internal/utils/ssh"
)

// Создать дамп БД на удаленном сервере.
func MakeDumpRemote(cmd string, dbPassword string, sshParams ssh.SSHParams) error {
	client, err := sshParams.GetClient()
	if err != nil {
		return fmt.Errorf("makeDump get client error: %v", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("makeDump new session error: %v", err)
	}
	defer session.Close()

	stdin, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("makeDump stdin pipe error: %v", err)
	}

	go func(dbPassword string) {
		defer stdin.Close()
		time.Sleep(100 * time.Millisecond)
		stdin.Write([]byte(dbPassword + "\n"))
	}(dbPassword)

	err = session.Run(cmd)
	if err != nil {
		return fmt.Errorf("makeDump session run cmd error: %v", err)
	}

	return nil
}

// Создать дамп БД на локальном сервере.
func MakeDumpLocal(cmd string, dbPassword string, dumpPath string) error {
	fmt.Println("MakeDumpLocal")
	fmt.Println("cmd", cmd)
	cmdParts := strings.Fields(strings.Split(cmd, "|")[0])

	makeDumpCmd := exec.Command(cmdParts[0], cmdParts[1:]...)
	gzipCmd := exec.Command("gzip")

	stdin, err := makeDumpCmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe error: %v", err)
	}
	defer stdin.Close()

	makeDumpOutput, err := makeDumpCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("makeDumpLocal StdoutPipe error: %v", err)
	}

	outputFile, err := os.Create(dumpPath)
	if err != nil {
		return fmt.Errorf("makeDumpLocal output file create error: %v", err)
	}
	defer outputFile.Close()

	gzipCmd.Stdin = makeDumpOutput
	gzipCmd.Stdout = outputFile

	if err := makeDumpCmd.Start(); err != nil {
		return fmt.Errorf("mysqldump start error: %v", err)
	}

	if _, err := io.WriteString(stdin, dbPassword+"\n"); err != nil {
		return fmt.Errorf("password write error: %v", err)
	}

	if err := gzipCmd.Start(); err != nil {
		return fmt.Errorf("gzip start error: %v", err)
	}

	if err := makeDumpCmd.Wait(); err != nil {
		return fmt.Errorf("mysqldump error: %v", err)
	}

	if err := gzipCmd.Wait(); err != nil {
		return fmt.Errorf("gzip error: %v", err)
	}

	return nil
}
