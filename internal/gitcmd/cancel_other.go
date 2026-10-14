//go:build !unix

package gitcmd

import "os/exec"

func configureCancellation(cmd *exec.Cmd) {}
