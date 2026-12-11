package ssh

import (
	"bufio"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
)

type HostEntry struct {
	Alias    string
	HostName string
	Port     string
	User     string
}

func ParseConfig() ([]HostEntry, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	configPath := filepath.Join(home, ".ssh", "config")

	entries, err := parseConfigFile(configPath, home)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Alias) < strings.ToLower(entries[j].Alias)
	})
	return entries, nil
}

func parseConfigFile(path string, home string) ([]HostEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []HostEntry
	var current *HostEntry

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.ReplaceAll(line, "%d", home)

		key, value, ok := splitConfigLine(line)
		if !ok {
			continue
		}

		switch strings.ToLower(key) {
		case "host":
			if current != nil {
				entries = append(entries, *current)
			}
			current = &HostEntry{
				Alias:    value,
				HostName: value,
				Port:     "22",
			}
		case "hostname":
			if current != nil {
				current.HostName = value
			}
		case "user":
			if current != nil {
				current.User = value
			}
		case "port":
			if current != nil {
				current.Port = value
			}
		case "include":
			includePath := value
			if strings.HasPrefix(includePath, "~/") {
				includePath = filepath.Join(home, includePath[2:])
			} else if !strings.HasPrefix(includePath, "/") {
				includePath = filepath.Join(filepath.Dir(path), includePath)
			}
			matches, err := filepath.Glob(includePath)
			if err != nil {
				continue
			}
			for _, match := range matches {
				included, err := parseConfigFile(match, home)
				if err != nil {
					continue
				}
				if current != nil {
					entries = append(entries, *current)
					current = nil
				}
				entries = append(entries, included...)
			}
		}
	}

	if current != nil {
		entries = append(entries, *current)
	}

	return entries, scanner.Err()
}

func splitConfigLine(line string) (string, string, bool) {
	if idx := strings.IndexAny(line, " \t="); idx > 0 {
		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])
		return key, value, true
	}
	return "", "", false
}

func ConnectEntry(entry HostEntry) (*Transport, error) {
	user := entry.User
	if user == "" {
		u, err := osUser()
		if err != nil {
			user = "root"
		} else {
			user = u
		}
	}
	return Connect(entry.HostName, entry.Port, user, "")
}

func DialByAlias(alias string) (*Transport, error) {
	entries, err := ParseConfig()
	if err != nil {
		return nil, fmt.Errorf("parse ssh config: %w", err)
	}
	for _, e := range entries {
		if e.Alias == alias {
			return ConnectEntry(e)
		}
	}
	return nil, fmt.Errorf("host %q not found in ssh config", alias)
}

func osUser() (string, error) {
	u, err := osUserCurrent()
	if err != nil {
		return "", err
	}
	return u.Username, nil
}

func osUserCurrent() (*user.User, error) { return user.Current() }
