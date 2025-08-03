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

	return
}

// Получить параметр SSH HostKeyCallback из known hosts.
func getHostKeyCallback() ssh.HostKeyCallback {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	knownHostsPath := fmt.Sprintf("%s/.ssh/known_hosts", homeDir)
	callback, err := knownhosts.New(knownHostsPath)
	if err != nil {
		log.Fatal(err)
	}

	return callback
}

// Получить публичный ключ.
func publicKeyAuth() ssh.AuthMethod {
	if sshAgent, err := net.Dial("unix", os.Getenv("SSH_AUTH_SOCK")); err == nil {
		return ssh.PublicKeysCallback(agent.NewClient(sshAgent).Signers)
	}

	log.Fatal("SSH_AUTH_SOCK not found. Is ssh-agent running?")

	return nil
}
