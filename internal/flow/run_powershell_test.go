package flow

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

// A failing program inside a PowerShell step must give its own exit code, not just 1.
func TestRunKeepsTheExitCodeOfAFailingProgramInPowerShell(t *testing.T) {
	name := "pwsh"
	if _, err := exec.LookPath(name); err != nil {
		name = "powershell"
		if _, err := exec.LookPath(name); err != nil {
			t.Skip("PowerShell not installed")
		}
	}
	w := Workflow{
		Name:  "t",
		Shell: name,
		Steps: []string{"echo before-marker", name + " -NoProfile -Command exit 3", "echo never-marker"},
	}
	var out, errOut bytes.Buffer
	res, err := Run(w, t.TempDir(), strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed != 2 || res.ExitCode != 3 {
		t.Errorf("result = %+v, want Failed 2 and ExitCode 3", res)
	}
	if strings.Contains(out.String(), "never-marker") {
		t.Errorf("a step after the failure must not run:\n%s", out.String())
	}
}

// A failing cmdlet has no program exit code, so the step must still fail with 1.
func TestRunFailsOnAFailingCmdletInPowerShell(t *testing.T) {
	name := "pwsh"
	if _, err := exec.LookPath(name); err != nil {
		name = "powershell"
		if _, err := exec.LookPath(name); err != nil {
			t.Skip("PowerShell not installed")
		}
	}
	w := Workflow{Name: "t", Shell: name, Steps: []string{"Get-Item nothing-here-xyz", "echo never-marker"}}
	var out, errOut bytes.Buffer
	res, err := Run(w, t.TempDir(), strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed != 1 || res.ExitCode != 1 {
		t.Errorf("result = %+v, want Failed 1 and ExitCode 1", res)
	}
	if strings.Contains(out.String(), "never-marker") {
		t.Errorf("a step after the failure must not run:\n%s", out.String())
	}
}
