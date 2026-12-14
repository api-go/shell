//go:build !unix

package shell

import (
	"errors"
	"os"
	"os/exec"
	"time"
)

var processSignals = []os.Signal{os.Interrupt}

func configureProcess(_ *exec.Cmd) {}

func forwardProcessSignal(process *os.Process, _ os.Signal) {
	_ = process.Kill()
}

func (p *Process) kill(_ time.Duration) error {
	if err := p.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	p.waitDone(-1)
	return nil
}
