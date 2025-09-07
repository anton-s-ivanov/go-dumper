package dump

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
	delayedreader "update-test_server-db/internal/utils/delayed_reader"
	"update-test_server-db/internal/utils/ssh"

	go_ssh "golang.org/x/crypto/ssh"
)

// Импортировать дамп БД на удаленном сервере.
func ImportDumpRemote(cmd string, dbPassword string, sshParams ssh.SSHParams) error {
	client, err := sshParams.GetClient()
	if err != nil {
		return fmt.Errorf("importDumpRemote: get client error: %v", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("importDumpRemote: new session error: %v", err)
	}
	defer session.Close()

	modes := go_ssh.TerminalModes{
		go_ssh.ECHO:          0,
		go_ssh.TTY_OP_ISPEED: 14400,
		go_ssh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
		return fmt.Errorf("importDumpRemote: request for pseudo terminal failed: %v", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		return fmt.Errorf("importDumpRemote: stdin pipe error: %v", err)
	}

	go func() {
		defer stdin.Close()
		time.Sleep(500 * time.Millisecond)
		io.WriteString(stdin, dbPassword+"\n")
	}()

	err = session.Run(cmd)
	if err != nil {
		return fmt.Errorf("importDumpRemote: session run cmd error: %v", err)
	}

	return nil
}

// Импортировать дамп БД на локальном сервере.
func ImportDumpLocal(cmd string, dbPassword string, dumpPath string) error {
	importCmdParts := strings.Fields(strings.Split(cmd, "|")[1])
	importCmd := exec.Command(importCmdParts[0], importCmdParts[1:]...)

	dumpFile, err := os.Open(dumpPath)
	if err != nil {
		return fmt.Errorf("importDumpLocal: failed to open dump file: %v", err)
	}
	defer dumpFile.Close()

	gunzipCmd := exec.Command("gunzip")
	gunzipCmd.Stdin = dumpFile

	importCmdIn, gunzipOut := io.Pipe()
	defer importCmdIn.Close()

	gunzipCmd.Stdout = gunzipOut

	delayedReader := io.MultiReader(
		strings.NewReader(dbPassword+"\n"),
		&delayedreader.DelayedReader{Reader: importCmdIn, Delay: 200 * time.Millisecond},
	)

	importCmd.Stdin = delayedReader

	if err := gunzipCmd.Start(); err != nil {
		gunzipOut.Close()
		return fmt.Errorf("importDumpLocal: gunzipCmd start failed: %v", err)
	}

	if err := importCmd.Start(); err != nil {
		gunzipOut.Close()
		return fmt.Errorf("importDumpLocal: importCmd start failed: %v", err)
	}

	if err := gunzipCmd.Wait(); err != nil {
		gunzipOut.Close()
		return fmt.Errorf("importDumpLocal: gunzipCmd failed: %v", err)
	}
	// если закрывать через defer срипт срабатывает, но importCmd не завершается
	gunzipOut.Close()

	if err := importCmd.Wait(); err != nil {
		return fmt.Errorf("importDumpLocal: importCmd import failed: %v", err)
	}

	return nil
}
