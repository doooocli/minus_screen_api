package daemon

import (
	"os"
	"os/exec"
	"strconv"
)

func init() {
	for _, arg := range os.Args {
		if arg == "--help" {
			return
		}
		if arg == "--no-daemon" {
			return
		}
	}
	if os.Getenv("__DAEMON_IGNORED__") != "" {
		return
	}
	ppid := os.Getppid()
	if ppid == 1 {
		return
	}
	if dppid := os.Getenv("__DAEMON_PPID__"); dppid == strconv.Itoa(ppid) {
		return
	}

	cmd := exec.Command(os.Args[0])
	if len(os.Args) > 1 {
		cmd = exec.Command(os.Args[0], os.Args[1:]...)
	}
	cmd.Env = append(os.Environ(), "__DAEMON_PPID__="+strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		os.Exit(-1)
	}
	os.Exit(0)
}
