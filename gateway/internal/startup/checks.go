package startup

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// CheckResult holds the results of environment checks.
type CheckResult struct {
	NodeVersion       string
	ClaudeCodeVersion string
	NodeOK            bool
	ClaudeOK          bool
	Errors            []string
}

// MinimumNodeVersion is the minimum Node.js version required (18.0.0).
const MinimumNodeVersion = "18.0.0"

// RunChecks executes environment checks for Node.js and Claude Code.
func RunChecks() *CheckResult {
	result := &CheckResult{
		Errors: make([]string, 0),
	}

	// Check Node.js
	nodeVersion, nodeOK := checkNode(result)
	result.NodeVersion = nodeVersion
	result.NodeOK = nodeOK

	// Check Claude Code
	claudeVersion, claudeOK := checkClaudeCode(result)
	result.ClaudeCodeVersion = claudeVersion
	result.ClaudeOK = claudeOK

	return result
}

// checkNode verifies Node.js installation and version.
func checkNode(result *CheckResult) (version string, ok bool) {
	output, err := exec.Command("node", "--version").Output()
	if err != nil {
		result.Errors = append(result.Errors, "Node.js not found. Please install Node.js 18 or higher from https://nodejs.org/")
		return "", false
	}

	version = strings.TrimSpace(string(output))
	// Remove 'v' prefix if present
	version = strings.TrimPrefix(version, "v")

	if !versionSufficient(version, MinimumNodeVersion) {
		result.Errors = append(result.Errors, fmt.Sprintf("Node.js version %s is below minimum required %s", version, MinimumNodeVersion))
		return version, false
	}

	return version, true
}

// checkClaudeCode verifies Claude Code CLI installation and version.
func checkClaudeCode(result *CheckResult) (version string, ok bool) {
	// Try 'claude --version' first
	output, err := exec.Command("claude", "--version").Output()
	if err != nil {
		// Try npx as fallback
		output, err = exec.Command("npx", "@anthropic-ai/claude-code", "--version").Output()
		if err != nil {
			result.Errors = append(result.Errors, "Claude Code CLI not found. Please install with: npm install -g @anthropic-ai/claude-code")
			return "", false
		}
	}

	version = strings.TrimSpace(string(output))
	// Extract version number if there's additional output
	if idx := strings.Index(version, " "); idx > 0 {
		version = version[:idx]
	}
	version = strings.TrimPrefix(version, "v")

	return version, true
}

// versionSufficient checks if a version string meets the minimum requirement.
func versionSufficient(current, minimum string) bool {
	currentParts := parseVersion(current)
	minParts := parseVersion(minimum)

	for i := 0; i < 3; i++ {
		if i >= len(currentParts) || i >= len(minParts) {
			break
		}
		if currentParts[i] > minParts[i] {
			return true
		}
		if currentParts[i] < minParts[i] {
			return false
		}
	}
	return true
}

// parseVersion extracts numeric version parts from a version string.
func parseVersion(ver string) []int {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(ver, -1)

	result := make([]int, 0, 3)
	for _, match := range matches {
		var num int
		fmt.Sscanf(match, "%d", &num)
		result = append(result, num)
	}

	// Ensure at least 3 parts (major.minor.patch)
	for len(result) < 3 {
		result = append(result, 0)
	}

	return result
}
