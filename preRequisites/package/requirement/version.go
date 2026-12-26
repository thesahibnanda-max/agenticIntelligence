package requirement

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

var claudeVersionPattern = regexp.MustCompile(`^\s*(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)? \(Claude Code\)\s*$`)

type version struct {
	numbers    [3]uint64
	prerelease string
}

func parseClaudeVersion(output string) (version, error) {
	parts := claudeVersionPattern.FindStringSubmatch(output)
	if parts == nil {
		return version{}, fmt.Errorf("it did not answer like Claude Code")
	}
	parsed := version{prerelease: parts[4]}
	for i := range parsed.numbers {
		number, err := strconv.ParseUint(parts[i+1], 10, 64)
		if err != nil {
			return version{}, fmt.Errorf("it answered with an impossible version")
		}
		parsed.numbers[i] = number
	}
	return parsed, nil
}

func (v version) isOlderThan(other version) bool {
	order := slices.CompareFunc(v.numbers[:], other.numbers[:], cmp.Compare[uint64])
	return order < 0 || (order == 0 && v.prerelease != "" && other.prerelease == "")
}

func (v version) String() string {
	return fmt.Sprintf("%d.%d.%d%s", v.numbers[0], v.numbers[1], v.numbers[2], v.prerelease)
}
