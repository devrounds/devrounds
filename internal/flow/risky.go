package flow

import "regexp"

// riskyPatterns match steps that can destroy data or change the system. The list leans
// towards over-flagging: a false alarm costs one typed confirmation, a miss costs data.
var riskyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(^|[\s;&|(])(rm|del|erase|remove-item|ri|rmdir|rd)\s`),
	regexp.MustCompile(`(?i)\bgit\s+reset\s[^;&|]*--hard`),
	regexp.MustCompile(`(?i)\bgit\s+push\b[^;&|]*\s(--force(-with-lease)?|-f)(\s|=|$)`),
	regexp.MustCompile(`(?i)\bgit\s+clean\b`),
	regexp.MustCompile(`(?i)\bgit\s+(checkout|restore)\s+(--\s+)?\.(\s|$)`),
	regexp.MustCompile(`(?i)\bgit\s+branch\b[^;&|]*\s(?-i:-D)\b`),
	regexp.MustCompile(`(?i)\bgit\s+stash\s+(drop|clear)\b`),
	regexp.MustCompile(`(?i)\bdocker\s+(system|volume|container|image|network|builder)\s+prune\b`),
	regexp.MustCompile(`(?i)\bdocker\s+volume\s+rm\b`),
	regexp.MustCompile(`(?i)\bdocker\s+(rm|rmi)\b[^;&|]*\s(-f|--force)(\s|$)`),
	regexp.MustCompile(`(?i)\bdocker[\s-]compose\s+down\b[^;&|]*\s(-v|--volumes)(\s|$)`),
	regexp.MustCompile(`(?i)\b(kubectl\s+delete|terraform\s+destroy|helm\s+(uninstall|delete))\b`),
	regexp.MustCompile(`(?i)\b(drop\s+(database|table|schema|index|user)|truncate\s+table|delete\s+from)\b`),
	regexp.MustCompile(`(?i)(\bformat\s+[a-z]:|\bmkfs\b|\bdd\s+if=|\bshred\b|\bformat-volume\b|\bclear-disk\b)`),
	regexp.MustCompile(`(?i)\b(chmod|chown)\s+-R\b`),
	regexp.MustCompile(`(?i)\b(shutdown|reboot|restart-computer|stop-computer)\b`),
	regexp.MustCompile(`(?i)\|\s*(sh|bash|zsh|iex|invoke-expression)\b`),
	regexp.MustCompile(`(?i)(^|[\s;&|(])sudo\s`),
	regexp.MustCompile(`>\s*/dev/(sd|nvme|disk)`),
}

// IsRisky reports whether a step looks destructive or risky.
func IsRisky(step string) bool {
	for _, re := range riskyPatterns {
		if re.MatchString(step) {
			return true
		}
	}
	return false
}

// RiskySteps returns the positions (starting at 0) of the destructive or risky steps.
func RiskySteps(steps []string) []int {
	var out []int
	for i, s := range steps {
		if IsRisky(s) {
			out = append(out, i)
		}
	}
	return out
}
