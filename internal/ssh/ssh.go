package ssh

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
)

func ConnectSsh() (io.Reader, error) {
	keyPath := os.ExpandEnv("$HOME/.ssh/test")
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	key, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, err
	}

	// Configure SSH client
	sshClientConfig := &ssh.ClientConfig{
		User: "yakaska",
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(key),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}

	host := "192.168.1.70"
	address := net.JoinHostPort(host, "22")
	client, err := ssh.Dial("tcp", address, sshClientConfig)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Connected to %s\n", host)
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		log.Fatalf("failed to create session: %s", err)
	}
	defer session.Close()

	// Run the command on the remote machine
	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := session.Run("ls ~"); err != nil {
		return nil, err
	}

	return stdout, nil
}
