package ssh

import (
	"fmt"
	"log"
	"net"
	"os"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

type SSHParams struct {
	Host string
	Port string
	User string
}

// Получить клиента SSH соединения.
func (params SSHParams) GetClient() (client *ssh.Client, err error) {
	sshConfig := &ssh.ClientConfig{
		User: params.User,
		Auth: []ssh.AuthMethod{
			publicKeyAuth(),
		},
		HostKeyCallback: getHostKeyCallback(),
	}

	serverAddr := params.Host + ":" + params.Port

	client, err = ssh.Dial("tcp", serverAddr, sshConfig)
	if err != nil {
		return nil, fmt.Errorf("GetClient - failed to dial: %v", err)
	}

	return client, nil
}

// Получить параметр SSH HostKeyCallback из known hosts.
func getHostKeyCallback() ssh.HostKeyCallback {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Failed to get home directory: %v", err)
		return nil
		// return ssh.InsecureIgnoreHostKey() // fallback
	}

	knownHostsPath := fmt.Sprintf("%s/.ssh/known_hosts", homeDir)

	// Проверяем существует ли файл
	if _, err := os.Stat(knownHostsPath); os.IsNotExist(err) {
		log.Printf("known_hosts file not found: %s", knownHostsPath)
		return nil
		// return ssh.InsecureIgnoreHostKey() // fallback
	}

	callback, err := knownhosts.New(knownHostsPath)
	if err != nil {
		log.Printf("Failed to load known_hosts from %s: %v", knownHostsPath, err)
		return nil
		// return ssh.InsecureIgnoreHostKey() // fallback
	}

	return callback
}

// Получить публичный ключ.
func publicKeyAuth() ssh.AuthMethod {
	sshAuthSock := os.Getenv("SSH_AUTH_SOCK")
	if sshAuthSock != "" {
		if sshAgent, err := net.Dial("unix", sshAuthSock); err == nil {
			return ssh.PublicKeysCallback(agent.NewClient(sshAgent).Signers)
		}
	}

	log.Printf("SSH_AUTH_SOCK not set, using private key file")

	keyPaths := []string{
		fmt.Sprintf("%s/.ssh/id_rsa", os.Getenv("HOME")),
		fmt.Sprintf("%s/.ssh/id_ed25519", os.Getenv("HOME")),
		fmt.Sprintf("%s/.ssh/id_dsa", os.Getenv("HOME")),
	}

	for _, keyPath := range keyPaths {
		if key, err := os.ReadFile(keyPath); err == nil {
			if signer, err := ssh.ParsePrivateKey(key); err == nil {
				return ssh.PublicKeys(signer)
			}
		}
	}

	log.Printf("No SSH authentication methods available")
	return nil
}
