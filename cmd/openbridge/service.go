package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func invoke(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func manage(action string, args []string) error {
	if action == "service" {
		if len(args) != 1 || (args[0] != "install" && args[0] != "uninstall") {
			return fmt.Errorf("usage: openbridge service install|uninstall")
		}
		action = args[0]
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	ws := envPort("OPENBRIDGE_WS_PORT", 10087)
	api := envPort("OPENBRIDGE_API_PORT", 10088)
	switch runtime.GOOS {
	case "linux":
		unit := "openbridge.service"
		config, e := os.UserConfigDir()
		if e != nil {
			return e
		}
		dir := filepath.Join(config, "systemd", "user")
		path := filepath.Join(dir, unit)
		if action == "install" {
			if e = os.MkdirAll(dir, 0700); e != nil {
				return e
			}
			escaped := strings.NewReplacer("%", "%%", "$", "$$").Replace(exe)
			content := fmt.Sprintf("[Unit]\nDescription=OpenBridge local browser service\n[Service]\nExecStart=%s serve --port %d --api-port %d\nRestart=on-failure\nRestartSec=3\n[Install]\nWantedBy=default.target\n", strconv.Quote(escaped), ws, api)
			if e = os.WriteFile(path, []byte(content), 0600); e != nil {
				return e
			}
			if e = invoke("systemctl", "--user", "daemon-reload"); e != nil {
				return e
			}
			if e = invoke("systemctl", "--user", "enable", unit); e != nil {
				return e
			}
			action = "restart"
		}
		if action == "uninstall" {
			if e = invoke("systemctl", "--user", "disable", "--now", unit); e != nil {
				return e
			}
			if e = os.Remove(path); e != nil {
				return e
			}
			return invoke("systemctl", "--user", "daemon-reload")
		}
		if action == "logs" {
			params := []string{"--user", "-u", unit, "-n", "120", "--no-pager"}
			if len(args) > 0 && args[0] == "--follow" {
				params = append(params, "-f")
			}
			return invoke("journalctl", params...)
		}
		return invoke("systemctl", "--user", action, unit)
	case "darwin":
		label := "io.github.60ke.openbridge"
		domain := "gui/" + strconv.Itoa(os.Getuid())
		dir := filepath.Join(home, "Library", "LaunchAgents")
		path := filepath.Join(dir, label+".plist")
		log := filepath.Join(home, "Library", "Logs", "openbridge.log")
		if action == "logs" {
			params := []string{"-n", "120"}
			if len(args) > 0 && args[0] == "--follow" {
				params = append(params, "-f")
			}
			return invoke("tail", append(params, log)...)
		}
		if action == "stop" {
			return invoke("launchctl", "bootout", domain+"/"+label)
		}
		if action == "uninstall" {
			if exec.Command("launchctl", "print", domain+"/"+label).Run() == nil {
				if e = invoke("launchctl", "bootout", domain+"/"+label); e != nil {
					return e
				}
			}
			return os.Remove(path)
		}
		if action == "install" {
			if e = os.MkdirAll(dir, 0700); e != nil {
				return e
			}
			var esc, logEsc strings.Builder
			xml.EscapeText(&esc, []byte(exe))
			xml.EscapeText(&logEsc, []byte(log))
			content := fmt.Sprintf("<plist version=\"1.0\"><dict><key>Label</key><string>%s</string><key>ProgramArguments</key><array><string>%s</string><string>serve</string><string>--port</string><string>%d</string><string>--api-port</string><string>%d</string></array><key>RunAtLoad</key><true/><key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict><key>StandardErrorPath</key><string>%s</string></dict></plist>", label, esc.String(), ws, api, logEsc.String())
			if e = os.WriteFile(path, []byte(content), 0600); e != nil {
				return e
			}
			if exec.Command("launchctl", "print", domain+"/"+label).Run() == nil {
				if e = invoke("launchctl", "bootout", domain+"/"+label); e != nil {
					return e
				}
			}
		}
		if action == "restart" && exec.Command("launchctl", "print", domain+"/"+label).Run() == nil {
			return invoke("launchctl", "kickstart", "-k", domain+"/"+label)
		}
		return invoke("launchctl", "bootstrap", domain, path)
	case "windows":
		const task = "OpenBridge"
		if action == "install" {
			script := `$ErrorActionPreference='Stop'; $a=New-ScheduledTaskAction -Execute $env:OPENBRIDGE_EXECUTABLE -Argument ('serve --port '+$env:OPENBRIDGE_WS_PORT+' --api-port '+$env:OPENBRIDGE_API_PORT); $u=[System.Security.Principal.WindowsIdentity]::GetCurrent().Name; $t=New-ScheduledTaskTrigger -AtLogOn -User $u; $p=New-ScheduledTaskPrincipal -UserId $u -LogonType Interactive -RunLevel Limited; $s=New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries; Register-ScheduledTask -TaskName OpenBridge -Action $a -Trigger $t -Principal $p -Settings $s -Force | Out-Null; Start-ScheduledTask -TaskName OpenBridge`
			c := exec.Command("powershell", "-NoProfile", "-Command", script)
			c.Env = append(os.Environ(), "OPENBRIDGE_EXECUTABLE="+exe, fmt.Sprintf("OPENBRIDGE_WS_PORT=%d", ws), fmt.Sprintf("OPENBRIDGE_API_PORT=%d", api))
			c.Stderr = os.Stderr
			return c.Run()
		}
		if action == "stop" || action == "restart" || action == "uninstall" {
			if e = invoke("schtasks", "/End", "/TN", task); e != nil {
				return e
			}
			if action == "stop" {
				return nil
			}
		}
		if action == "uninstall" {
			return invoke("schtasks", "/Delete", "/TN", task, "/F")
		}
		if action == "logs" {
			return invoke("wevtutil", "qe", "Microsoft-Windows-TaskScheduler/Operational", "/q:*[EventData[Data='\\OpenBridge']]", "/rd:true", "/c:50", "/f:text")
		}
		return invoke("schtasks", "/Run", "/TN", task)
	}
	return fmt.Errorf("unsupported platform %s", runtime.GOOS)
}
