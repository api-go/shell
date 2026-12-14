//go:build unix

package shell

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

var processSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}

func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func forwardProcessSignal(process *os.Process, sig os.Signal) {
	_ = syscall.Kill(-process.Pid, sig.(syscall.Signal))
}

func (p *Process) kill(grace time.Duration) error {
	pgid := p.cmd.Process.Pid
	var err error
	if err = syscall.Kill(-pgid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	if p.waitProcessGroup(pgid, grace) {
		return nil
	}
	if err = syscall.Kill(-pgid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	p.waitDone(-1)
	if !p.waitProcessGroup(pgid, 2*time.Second) {
		return fmt.Errorf("process group %d did not exit after SIGKILL", pgid)
	}
	return nil
}

func (p *Process) waitProcessGroup(pgid int, timeout time.Duration) bool {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		groupGone := errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH)
		if groupGone && p.waitDone(0) {
			return true
		}
		select {
		case <-ticker.C:
		case <-deadline.C:
			return false
		}
	}
}
