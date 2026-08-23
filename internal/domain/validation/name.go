package validation

import (
	"regexp"
	"strings"
)

var branchName = regexp.MustCompile(`^[a-z][a-z0-9._/-]{2,80}$`)

func BranchName(value string) bool {
	return branchName.MatchString(strings.TrimSpace(value)) && !strings.Contains(value, "..") && !strings.HasSuffix(value, "/")
}
func RepositoryName(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" || len(v) > 80 {
		return false
	}
	for _, r := range v {
		if !(r == '-' || r == '_' || r == '.' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
