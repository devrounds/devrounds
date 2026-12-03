package flow

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Approval says how the user must approve a run.
type Approval int

const (
	// ApprovalNone: the user passed --yes and nothing is risky.
	ApprovalNone Approval = iota
	// ApprovalYesNo: ask a yes or no question.
	ApprovalYesNo
	// ApprovalTyped: the user must type the workflow name.
	ApprovalTyped
)

// ApprovalFor decides how a run must be approved. Risky steps always need the name typed
// at an interactive terminal, and --yes never skips that.
func ApprovalFor(riskyCount int, yes, interactive bool) (Approval, error) {
	switch {
	case riskyCount > 0 && !interactive:
		return ApprovalNone, errors.New("this workflow has destructive or risky steps, which can only be confirmed by typing at an interactive terminal")
	case riskyCount > 0:
		return ApprovalTyped, nil
	case yes:
		return ApprovalNone, nil
	}
	return ApprovalYesNo, nil
}

// CheckTyped reports whether the user typed the workflow name exactly.
func CheckTyped(answer, name string) bool {
	return strings.TrimSpace(answer) == name
}

// psExit makes PowerShell exit with the real exit code of a failing program.
// Without it, powershell -Command reports plain 1 for any failing program.
const psExit = "if (-not $?) { if ($LASTEXITCODE) { exit $LASTEXITCODE } else { exit 1 } }"

// shellFor finds the shell program and the arguments that come before the step text.
func shellFor(shell string) (string, []string, error) {
	shell = strings.ToLower(shell)
	if shell == "" {
		if runtime.GOOS == "windows" {
			shell = "powershell"
		} else {
			shell = "sh"
		}
	}
	candidates := []string{shell}
	var prefix []string
	switch shell {
	case "powershell":
		prefix = []string{"-NoProfile", "-Command"}
		candidates = []string{"powershell", "pwsh"}
	case "pwsh":
		prefix = []string{"-NoProfile", "-Command"}
	case "cmd":
		prefix = []string{"/C"}
	case "sh", "bash", "zsh":
		prefix = []string{"-c"}
	default:
		return "", nil, fmt.Errorf("unsupported shell %q (use powershell, pwsh, cmd, sh, bash or zsh)", shell)
	}
	for _, c := range candidates {
		if p, err := exec.LookPath(c); err == nil {
			return p, prefix, nil
		}
	}
	return "", nil, fmt.Errorf("the shell %q was not found", shell)
}

// RunResult is what happened when a workflow ran.
type RunResult struct {
	Ran      int // steps that finished successfully
	Failed   int // position (starting at 1) of the step that failed, 0 if none
	ExitCode int // exit code of the failed step
}

// Run executes the steps one after another in dir and stops at the first failure.
// It does not ask anything: the caller must have the user's approval first.
func Run(w Workflow, dir string, in io.Reader, out, errOut io.Writer) (RunResult, error) {
	if err := w.Validate(); err != nil {
		return RunResult{}, err
	}
	prog, prefix, err := shellFor(w.Shell)
	if err != nil {
		return RunResult{}, err
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return RunResult{}, fmt.Errorf("the workflow folder does not exist: %s", dir)
	}
	isPowerShell := len(prefix) > 0 && prefix[len(prefix)-1] == "-Command"
	var res RunResult
	for i, step := range w.Steps {
		fmt.Fprintf(out, "[%d/%d] %s\n", i+1, len(w.Steps), step)
		text := step
		if isPowerShell {
			text += "\n" + psExit
		}
		args := append(append([]string(nil), prefix...), text)
		cmd := exec.Command(prog, args...)
		cmd.Dir = dir
		cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errOut
		if err := cmd.Run(); err != nil {
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				res.Failed = i + 1
				res.ExitCode = ee.ExitCode()
				if res.ExitCode <= 0 {
					res.ExitCode = 1
				}
				return res, nil
			}
			return res, fmt.Errorf("step %d could not start: %w", i+1, err)
		}
		res.Ran++
	}
	return res, nil
}
