package sftp

import (
	"fmt"
	"io"
	"os"
	"update-test_server-db/internal/utils/files"

	"golang.org/x/crypto/ssh"
)

// Скопировать файл с удаленного сервера на локальный.
func CopyFileFromRemoteToLocal(sshClient *ssh.Client, remoteFilePath string, localFilePath string) error {
	remoteFile, sftpClient, err := files.OpenRemoteFile(sshClient, remoteFilePath)
	if err != nil {
		return fmt.Errorf("CopyFileFromRemoteToLoacal: %v", err)
	}
	defer sftpClient.Close()
	defer remoteFile.Close()

	localFile, err := files.CreateLocalFile(localFilePath)
	if err != nil {
		return fmt.Errorf("CopyFileFromRemoteToLoacal: %v", err)
	}
	defer localFile.Close()

	_, err = io.Copy(localFile, remoteFile)

	return err
}

// Скопировать файл с локального сервера на удаленный.
func CopyFileFromLocalToRemote(sshClient *ssh.Client, remoteFilePath string, localFilePath string) error {
	remoteFile, sftpClient, err := files.CreateRemoteFile(sshClient, remoteFilePath)
	if err != nil {
		return fmt.Errorf("CopyFileFromLocalToRemote: %v", err)
	}
	defer sftpClient.Close()
	defer remoteFile.Close()

	localFile, err := os.Open(localFilePath)
	if err != nil {
		return fmt.Errorf("CopyFileFromLocalToRemote open file filed: %v", err)
	}
	defer localFile.Close()

	_, err = io.Copy(remoteFile, localFile)

	return err
}

// Скопировать файл с одного удаленного сервера на другой.
func CopyFileFromRemoteToRemote(sshClientFom *ssh.Client, sshClientTo *ssh.Client, filePathFrom string, filePathTo string) error {
	remoteFileFrom, sftpClientFrom, err := files.OpenRemoteFile(sshClientFom, filePathFrom)
	if err != nil {
		return fmt.Errorf("CopyFileFromRemoteToRemote remoteFileFrom: %v", err)
	}
	defer sftpClientFrom.Close()
	defer remoteFileFrom.Close()

	remoteFileTo, sftpClientTo, err := files.CreateRemoteFile(sshClientTo, filePathTo)
	if err != nil {
		return fmt.Errorf("CopyFileFromRemoteToRemote remoteFileTo: %v", err)
	}
	defer sftpClientTo.Close()
	defer remoteFileTo.Close()

	_, err = io.Copy(remoteFileTo, remoteFileFrom)

	return err
}
