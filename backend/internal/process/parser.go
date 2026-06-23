package process

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type ProcessInfo struct {
	PID     int     `json:"pid"`
	User    string  `json:"user"`
	CPU     float64 `json:"cpu"`
	Memory  float64 `json:"memory"`
	Command string  `json:"command"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	State       string `json:"state"`
	Active      string `json:"active"`
}

type FirewallRule struct {
	Number  int    `json:"number"`
	Action  string `json:"action"`
	From    string `json:"from"`
	To      string `json:"to"`
	Details string `json:"details"`
}

type FirewallStatus struct {
	Enabled bool           `json:"enabled"`
	Rules   []FirewallRule `json:"rules"`
	Raw     string         `json:"raw,omitempty"`
}

func ParsePsOutput(data string) ([]ProcessInfo, error) {
	var procs []ProcessInfo
	scanner := bufio.NewScanner(strings.NewReader(data))
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}
		pid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		cpu, _ := strconv.ParseFloat(fields[2], 64)
		mem, _ := strconv.ParseFloat(fields[3], 64)
		cmd := strings.Join(fields[10:], " ")
		procs = append(procs, ProcessInfo{
			PID:     pid,
			User:    fields[0],
			CPU:     cpu,
			Memory:  mem,
			Command: cmd,
		})
	}
	return procs, scanner.Err()
}

func ParseSystemctlOutput(data string) ([]ServiceInfo, error) {
	var services []ServiceInfo
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		name := fields[0]
		if !strings.HasSuffix(name, ".service") {
			continue
		}
		services = append(services, ServiceInfo{
			Name:        strings.TrimSuffix(name, ".service"),
			Description: strings.Join(fields[4:], " "),
			State:       fields[2],
			Active:      fields[3],
		})
	}
	return services, scanner.Err()
}

func ParseUFWStatus(data string) (*FirewallStatus, error) {
	status := &FirewallStatus{Raw: data}
	lines := strings.Split(data, "\n")
	if len(lines) == 0 {
		return status, nil
	}
	status.Enabled = strings.Contains(strings.ToLower(lines[0]), "active")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		// [ 1] 22/tcp                     ALLOW IN    Anywhere
		closeIdx := strings.Index(line, "]")
		if closeIdx < 0 {
			continue
		}
		numStr := strings.TrimSpace(line[1:closeIdx])
		num, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}
		rest := strings.TrimSpace(line[closeIdx+1:])
		parts := strings.Fields(rest)
		if len(parts) < 2 {
			continue
		}
		rule := FirewallRule{
			Number:  num,
			Details: rest,
			Action:  parts[len(parts)-2],
		}
		if len(parts) >= 3 {
			rule.To = parts[0]
		}
		status.Rules = append(status.Rules, rule)
	}
	return status, nil
}

func FormatUFWAddRule(port int, proto, action string) (string, error) {
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("invalid port")
	}
	proto = strings.ToLower(proto)
	if proto != "tcp" && proto != "udp" {
		return "", fmt.Errorf("invalid protocol")
	}
	action = strings.ToLower(action)
	if action != "allow" && action != "deny" && action != "reject" {
		return "", fmt.Errorf("invalid action")
	}
	return fmt.Sprintf("ufw %s %d/%s", action, port, proto), nil
}

func SanitizePath(path string) (string, error) {
	if path == "" {
		return "/", nil
	}
	if !strings.HasPrefix(path, "/") {
		return "", fmt.Errorf("path must be absolute")
	}
	if strings.Contains(path, "..") {
		return "", fmt.Errorf("path traversal not allowed")
	}
	return path, nil
}