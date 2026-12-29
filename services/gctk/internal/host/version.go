package host

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// VersionWait bounds a read of a command's version.
const VersionWait = 20 * time.Second

// Version is the version `<bin> --version` prints, its first word that starts
// with a digit, as in "2.1.358 (Claude Code)" and "codex-cli 0.177.3", and
// false when bin is not on PATH, does not answer in VersionWait, or prints no
// such word.
func Version(bin string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), VersionWait)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--version").Output()
	if err != nil {
		return "", false
	}
	for _, f := range strings.Fields(string(out)) {
		if f[0] >= '0' && f[0] <= '9' {
			return f, true
		}
	}
	return "", false
}
