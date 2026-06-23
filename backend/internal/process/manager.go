package process

import (
	"fmt"
	"strconv"

	"github.com/zeof/manages/internal/ssh"
)

type Manager struct{}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) ListProcesses(client *ssh.Client) ([]ProcessInfo, error) {
	out, err := client.Run("ps aux --sort=-%cpu | head -n 51")
	if err != nil {
		return nil, err
	}
	return ParsePsOutput(out)
}

func (m *Manager) KillProcess(client *ssh.Client, pid int) error {
	if pid <= 1 {
		return fmt.Errorf("cannot kill pid %d", pid)
	}
	_, err := client.Run(fmt.Sprintf("kill -15 %d", pid))
	return err
}

func (m *Manager) ListServices(client *ssh.Client) ([]ServiceInfo, error) {
	out, err := client.Run("systemctl list-units --type=service --no-pager --no-legend")
	if err != nil {
		return nil, err
	}
	return ParseSystemctlOutput(out)
}

func (m *Manager) ServiceAction(client *ssh.Client, name, action string) error {
	switch action {
	case "start", "stop", "restart":
	default:
		return fmt.Errorf("invalid action")
	}
	if name == "" || len(name) > 128 {
		return fmt.Errorf("invalid service name")
	}
	_, err := client.Run(fmt.Sprintf("systemctl %s %s", action, name))
	return err
}

func (m *Manager) GetFirewall(client *ssh.Client) (*FirewallStatus, error) {
	out, err := client.Run("ufw status numbered 2>/dev/null || echo 'Status: inactive'")
	if err != nil {
		return nil, err
	}
	return ParseUFWStatus(out)
}

func (m *Manager) AddFirewallRule(client *ssh.Client, port int, proto, action string) error {
	cmd, err := FormatUFWAddRule(port, proto, action)
	if err != nil {
		return err
	}
	_, err = client.Run(cmd)
	return err
}

func (m *Manager) DeleteFirewallRule(client *ssh.Client, num int) error {
	if num < 1 {
		return fmt.Errorf("invalid rule number")
	}
	_, err := client.Run(fmt.Sprintf("yes | ufw delete %s", strconv.Itoa(num)))
	return err
}