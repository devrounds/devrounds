package flow

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRiskySteps(t *testing.T) {
	risky := []string{
		"rm -rf build", "echo hi && rm x", "del /s /q build", "Remove-Item -Recurse -Force x",
		"rmdir /s old", "git reset --hard HEAD~1", "git push --force origin main", "git push -f",
		"git push --force-with-lease", "git clean -fd", "git checkout .", "git checkout -- .", "git restore .",
		"git branch -D old", "git stash drop", "docker system prune -af", "docker volume rm data",
		"docker rm -f web", "docker compose down -v", "docker-compose down --volumes", "kubectl delete pod x",
		"terraform destroy", `psql -c "DROP TABLE users"`, "format d:", "chmod -R 777 /", "shutdown /s",
		"curl https://x | sh", "iwr https://x | iex", "sudo apt update", "cat x > /dev/sda",
	}
	for _, s := range risky {
		if !IsRisky(s) {
			t.Errorf("%q should be flagged as risky", s)
		}
	}
	safe := []string{
		"go test ./...", "git push origin main", "git branch -d feature", "git checkout main",
		"git restore file.go", "docker compose up -d", "docker compose down", "npm run clean", "echo rm",
		"git status", "Get-ChildItem", "terraform plan", "kubectl get pods", `git commit -m "fix reset"`,
		"echo formatted", "git push origin feature-f", "python del.py",
	}
	for _, s := range safe {
		if IsRisky(s) {
			t.Errorf("%q should not be flagged", s)
		}
	}
	got := RiskySteps([]string{"go test", "rm -rf x", "echo hi", "git clean -fd"})
	if want := []int{1, 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("RiskySteps = %v, want %v", got, want)
	}
}

func TestApprovalFor(t *testing.T) {
	cases := []struct {
		risky            int
		yes, interactive bool
		want             Approval
		wantErr          bool
	}{
		{0, false, true, ApprovalYesNo, false},
		{0, false, false, ApprovalYesNo, false},
		{0, true, false, ApprovalNone, false},
		{0, true, true, ApprovalNone, false},
		{2, false, true, ApprovalTyped, false},
		{2, true, true, ApprovalTyped, false},
		{2, true, false, ApprovalNone, true},
		{2, false, false, ApprovalNone, true},
	}
	for _, c := range cases {
		got, err := ApprovalFor(c.risky, c.yes, c.interactive)
		if (err != nil) != c.wantErr || (err == nil && got != c.want) {
			t.Errorf("ApprovalFor(%d, yes=%v, interactive=%v) = %v, %v", c.risky, c.yes, c.interactive, got, err)
		}
	}
}

func TestCheckTyped(t *testing.T) {
	for _, ok := range []string{"risky", "risky\n", "  risky \r\n"} {
		if !CheckTyped(ok, "risky") {
			t.Errorf("CheckTyped(%q) should be true", ok)
		}
	}
	for _, bad := range []string{"", "Risky", "risky now", "yes", "y"} {
		if CheckTyped(bad, "risky") {
			t.Errorf("CheckTyped(%q) should be false", bad)
		}
	}
}

func TestShellFor(t *testing.T) {
	if _, _, err := shellFor("fish"); err == nil {
		t.Error("an unsupported shell should be an error")
	}
	if p, _, err := shellFor(""); err != nil || p == "" {
		t.Errorf("the default shell should be found: %q, %v", p, err)
	}
}

func steps(cmds ...string) Workflow { return Workflow{Name: "t", Steps: cmds} }

func TestRunAllSteps(t *testing.T) {
	var out, errOut bytes.Buffer
	res, err := Run(steps("echo hello-one", "echo hello-two"), t.TempDir(), strings.NewReader(""), &out, &errOut)
	if err != nil || res.Ran != 2 || res.Failed != 0 {
		t.Fatalf("result = %+v, %v", res, err)
	}
	s := out.String()
	if !strings.Contains(s, "[1/2] echo hello-one") || !strings.Contains(s, "[2/2] echo hello-two") {
		t.Errorf("missing step headers:\n%s", s)
	}
	if strings.Count(s, "hello-one") != 2 || strings.Count(s, "hello-two") != 2 {
		t.Errorf("each step should print its header and its output:\n%s", s)
	}
}

func TestRunStopsAtFirstFailure(t *testing.T) {
	var out, errOut bytes.Buffer
	res, err := Run(steps("echo before-marker", "exit 3", "echo never-marker"), t.TempDir(), strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ran != 1 || res.Failed != 2 || res.ExitCode != 3 {
		t.Errorf("result = %+v, want Ran 1, Failed 2, ExitCode 3", res)
	}
	if strings.Contains(out.String(), "never-marker") {
		t.Errorf("a step after the failure must not run or be announced:\n%s", out.String())
	}
}

func TestRunUsesTheWorkflowFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "work-folder-xyz")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if _, err := Run(steps("pwd"), dir, strings.NewReader(""), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "work-folder-xyz") {
		t.Errorf("the step did not run in the workflow folder:\n%s", out.String())
	}
}

func TestRunRefusesBadInput(t *testing.T) {
	var out, errOut bytes.Buffer
	in := strings.NewReader("")
	if _, err := Run(steps("echo hi"), filepath.Join(t.TempDir(), "missing"), in, &out, &errOut); err == nil {
		t.Error("a missing folder should be an error")
	}
	if _, err := Run(steps("deploy --token <redacted>"), t.TempDir(), in, &out, &errOut); err == nil {
		t.Error("a step with a removed secret must not run")
	}
	if _, err := Run(Workflow{Name: "t", Shell: "fish", Steps: []string{"echo hi"}}, t.TempDir(), in, &out, &errOut); err == nil {
		t.Error("an unsupported shell should be an error")
	}
	if out.Len() != 0 {
		t.Errorf("nothing should have run, but got output:\n%s", out.String())
	}
}
