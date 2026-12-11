package ssh

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	gossh "golang.org/x/crypto/ssh"
	sshagent "golang.org/x/crypto/ssh/agent"
)

const connectTimeout = 10 * time.Second

type Transport struct {
	mu      sync.Mutex
	client  *gossh.Client
	session *gossh.Session
	stdin   io.WriteCloser
	stdout  io.Reader
	host    string
	user    string
	port    string
	closed  bool
}

func Connect(host, port, user, password string) (*Transport, error) {
	var authMethods []gossh.AuthMethod

	if password != "" {
		authMethods = append(authMethods, gossh.Password(password))
	}

	keys := loadPrivateKeys()
	authMethods = append(authMethods, keys...)

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("no auth methods: provide password or add keys to ~/.ssh/")
	}

	config := &gossh.ClientConfig{
		User:            user,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback(),
		Timeout:         connectTimeout,
	}

	addr := net.JoinHostPort(host, port)
	client, err := gossh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}

	session, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("new session: %w", err)
	}

	if err := session.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{
		gossh.ECHO:          1,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}); err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("request pty: %w", err)
	}

	stdin, err := session.StdinPipe()
	if err != nil {
		session.Close()
		client.Close()
		return nil, fmt.Errorf("stdin pipe: %w", err)
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		stdin.Close()
		session.Close()
		client.Close()
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		stdin.Close()
		session.Close()
		client.Close()
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}

	merged := newMergedReader(stdout, stderr)

	if err := session.Shell(); err != nil {
		stdin.Close()
		session.Close()
		client.Close()
		return nil, fmt.Errorf("shell: %w", err)
	}

	return &Transport{
		client:  client,
		session: session,
		stdin:   stdin,
		stdout:  merged,
		host:    host,
		user:    user,
		port:    port,
	}, nil
}

func (t *Transport) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return 0, io.EOF
	}
	return t.stdin.Write(p)
}

func (t *Transport) Read(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return 0, io.EOF
	}
	return t.stdout.Read(p)
}

func (t *Transport) NewReader() *bufio.Reader {
	return bufio.NewReader(t.stdout)
}

func (t *Transport) Resize(rows, cols int) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return io.EOF
	}
	return t.session.WindowChange(rows, cols)
}

func (t *Transport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	t.stdin.Close()
	t.session.Close()
	t.client.Close()
	return nil
}

func (t *Transport) Host() string { return t.host }

func (t *Transport) User() string { return t.user }

func (t *Transport) Addr() string { return t.user + "@" + t.host }

func loadPrivateKeys() []gossh.AuthMethod {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	sshDir := filepath.Join(home, ".ssh")
	keyNames := []string{"id_ed25519", "id_rsa", "id_ecdsa", "id_ed25519_sk"}

	var methods []gossh.AuthMethod
	for _, name := range keyNames {
		data, err := os.ReadFile(filepath.Join(sshDir, name))
		if err != nil {
			continue
		}
		signer, err := gossh.ParsePrivateKey(data)
		if err != nil {
			continue
		}
		methods = append(methods, gossh.PublicKeys(signer))
	}

	if agent := loadAgent(); agent != nil {
		methods = append(methods, agent)
	}

	return methods
}

func loadAgent() gossh.AuthMethod {
	socket := os.Getenv("SSH_AUTH_SOCK")
	if socket == "" {
		return nil
	}
	return gossh.PublicKeysCallback(func() ([]gossh.Signer, error) {
		conn, err := net.Dial("unix", socket)
		if err != nil {
			return nil, err
		}
		ag := sshagent.NewClient(conn)
		return ag.Signers()
	})
}

func hostKeyCallback() gossh.HostKeyCallback {
	return gossh.InsecureIgnoreHostKey()
}

type mergedReader struct {
	reader *io.PipeReader
	writer *io.PipeWriter
}

func newMergedReader(readers ...io.Reader) *mergedReader {
	r, w := io.Pipe()
	mr := &mergedReader{reader: r, writer: w}

	var wg sync.WaitGroup
	for _, src := range readers {
		wg.Add(1)
		go func(s io.Reader) {
			defer wg.Done()
			io.Copy(w, s)
		}(src)
	}

	go func() {
		wg.Wait()
		w.Close()
	}()

	return mr
}

func (m *mergedReader) Read(p []byte) (int, error) {
	return m.reader.Read(p)
}
