package handler

import (
	"fmt"
	"os"
	"update-test_server-db/internal/utils/files"
	"update-test_server-db/internal/utils/sftp"
)

// Переместить файл.
func moveFile(targetFromTo points) (err error, done bool) {
	if targetFromTo.from.DumpPath == "" || targetFromTo.to.DumpPath == "" {
		return
	}

	fromPath := os.ExpandEnv(targetFromTo.from.DumpPath)
	toPath := os.ExpandEnv(targetFromTo.to.DumpPath)

	if targetFromTo.from.SSHParams.Host != "" && targetFromTo.to.SSHParams.Host != "" {
		sshClientFrom, err := targetFromTo.from.SSHParams.GetClient()
		if err != nil {
			return fmt.Errorf("ssh failed: %v", err), false
		}
		defer sshClientFrom.Close()

		sshClientTo, err := targetFromTo.to.SSHParams.GetClient()
		if err != nil {
			return fmt.Errorf("ssh failed: %v", err), false
		}
		defer sshClientTo.Close()

		err = sftp.CopyFileFromRemoteToRemote(sshClientFrom, sshClientTo, fromPath, toPath)
		if err == nil {
			done = true
		}

		return err, done
	}

	if targetFromTo.from.SSHParams.Host != "" && targetFromTo.to.SSHParams.Host == "" {
		sshClient, err := targetFromTo.from.SSHParams.GetClient()
		if err != nil {
			return fmt.Errorf("ssh failed: %v", err), false
		}
		defer sshClient.Close()

		err = sftp.CopyFileFromRemoteToLocal(sshClient, fromPath, toPath)
		if err == nil {
			done = true
		}

		return err, done
	}

	if targetFromTo.from.SSHParams.Host == "" && targetFromTo.to.SSHParams.Host != "" {
		sshClient, err := targetFromTo.to.SSHParams.GetClient()
		if err != nil {
			return fmt.Errorf("ssh failed: %v", err), false
		}
		defer sshClient.Close()

		err = sftp.CopyFileFromLocalToRemote(sshClient, toPath, fromPath)
		if err == nil {
			done = true
		}

		return err, done
	}

	if targetFromTo.from.SSHParams.Host == "" && targetFromTo.to.SSHParams.Host == "" {
		err = files.CopyFileFromLocalToLocal(fromPath, toPath)
		if err == nil {
			done = true
		}

		return err, done
	}

	return
}
