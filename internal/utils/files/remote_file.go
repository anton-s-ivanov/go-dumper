package files

import (
	"bytes"
	"fmt"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// Прочитать файл на удаленном сервере.
func ReadRemoteFile(client *ssh.Client, filePath string) (string, error) {
	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %v", err)
	}
	defer session.Close()

	var stdout bytes.Buffer

	session.Stdout = &stdout

	err = session.Run(fmt.Sprintf("cat %s", filePath))
	if err != nil {
		return "", fmt.Errorf("failed to run command: %v", err)
	}

	return stdout.String(), nil
}

// Открыть файл на удаленном сервере.
// Вернуть файл и связанный с ним sftp-client.
func OpenRemoteFile(sshClient *ssh.Client, remoteFilePath string) (file *sftp.File, sftpClient *sftp.Client, err error) {
	sftpClient, err = sftp.NewClient(sshClient)
	if err != nil {
		return file, sftpClient, fmt.Errorf("failed to create sftp client: %v", err)
	}

	file, err = sftpClient.Open(remoteFilePath)
	if err != nil {
		return file, sftpClient, fmt.Errorf("failed to open remote file: %v", err)
	}

	return
}

// Создать файл на удаленном сервере.
// Вернуть файл и связанный с ним sftp-client.
func CreateRemoteFile(sshClient *ssh.Client, remoteFilePath string) (file *sftp.File, sftpClient *sftp.Client, err error) {
	sftpClient, err = sftp.NewClient(sshClient)
	if err != nil {
		return file, sftpClient, fmt.Errorf("failed to create sftp client: %v", err)
	}

	file, err = sftpClient.Create(remoteFilePath)
	if err != nil {
		return file, sftpClient, fmt.Errorf("failed to create remote file: %v", err)
	}

	return
}
