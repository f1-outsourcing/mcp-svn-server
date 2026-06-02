package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// getAuthArgs checks for SVN_USERNAME and SVN_PASSWORD environment variables
// and returns appropriate command arguments for SVN authentication
func getAuthArgs() []string {
	var args []string
	
	username := os.Getenv("SVN_USERNAME")
	password := os.Getenv("SVN_PASSWORD")
	
	if username != "" {
		args = append(args, "--username", username)
	}
	
	if password != "" {
		args = append(args, "--password", password)
	}
	
	return args
}

func handleSvnStatus(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	authArgs := getAuthArgs()
	args := append([]string{"status", "--verbose", repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn status failed: %v\n%s", err, string(out))), nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return mcp.NewToolResultText("Working copy is clean"), nil
	}

	return mcp.NewToolResultText(output), nil
}

func handleSvnDiffUnstaged(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	authArgs := getAuthArgs()
	args := append([]string{"diff", repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn diff failed: %v\n%s", err, string(out))), nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return mcp.NewToolResultText("No unstaged changes"), nil
	}

	return mcp.NewToolResultText(output), nil
}

func handleSvnDiffStaged(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	// SVN doesn't have a direct equivalent to staged changes, so we'll show diff of working copy vs last commit
	authArgs := getAuthArgs()
	args := append([]string{"diff", "--summarize", repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn diff failed: %v\n%s", err, string(out))), nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return mcp.NewToolResultText("No staged changes"), nil
	}

	return mcp.NewToolResultText(output), nil
}

func handleSvnDiff(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	target := request.GetString("target", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}
	if target == "" {
		return mcp.NewToolResultError("target is required"), nil
	}

	authArgs := getAuthArgs()
	args := append([]string{"diff", "-r", target, repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn diff failed: %v\n%s", err, string(out))), nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return mcp.NewToolResultText("No differences"), nil
	}

	return mcp.NewToolResultText(output), nil
}

func handleSvnAdd(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	args := request.GetArguments()
	filesRaw, ok := args["files"]
	if !ok {
		return mcp.NewToolResultError("files is required"), nil
	}

	filesSlice, ok := filesRaw.([]any)
	if !ok {
		return mcp.NewToolResultError("files must be an array of strings"), nil
	}

	var staged []string
	for _, f := range filesSlice {
		file, ok := f.(string)
		if !ok {
			continue
		}
		
		// Use svn add command
		authArgs := getAuthArgs()
		args := append([]string{"add", "--force", file}, authArgs...)
		cmd := exec.Command("svn", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("failed to add %s: %v\n%s", file, err, string(out))), nil
		}
		staged = append(staged, file)
	}

	return mcp.NewToolResultText(fmt.Sprintf("Added files: %s", strings.Join(staged, ", "))), nil
}

func handleSvnRestore(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	file := request.GetString("file", "")
	if file == "" {
		return mcp.NewToolResultError("file is required"), nil
	}

	authArgs := getAuthArgs()
	args := append([]string{"revert", file}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn revert failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Restored file: %s", file)), nil
}

func handleSvnReset(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	// SVN reset would be revert all changes
	authArgs := getAuthArgs()
	args := append([]string{"revert", "--recursive", repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn revert failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText("Reset successful"), nil
}

func handleSvnCommit(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	message := request.GetString("message", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}
	if message == "" {
		return mcp.NewToolResultError("message is required"), nil
	}

	authArgs := getAuthArgs()
	args := append([]string{"commit", "-m", message, repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn commit failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Committed successfully:\n%s", string(out))), nil
}

func handleSvnLog(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	args := request.GetArguments()
	maxCount := 10
	if mc, ok := args["max_count"].(float64); ok && mc > 0 {
		maxCount = int(mc)
	}

	authArgs := getAuthArgs()
	argsList := append([]string{"log", "--limit", fmt.Sprintf("%d", maxCount), "--verbose", repoPath}, authArgs...)
	cmd := exec.Command("svn", argsList...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn log failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(string(out)), nil
}

func handleSvnCreateBranch(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	branchName := request.GetString("branch_name", "")
	baseUrl := request.GetString("base_url", "")

	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}
	if branchName == "" {
		return mcp.NewToolResultError("branch_name is required"), nil
	}

	// In SVN, creating a branch means copying the trunk or branch to a new location
	// We'll assume trunk/base is at repoPath/trunk or use repository root for trunk
	var url string
	if baseUrl != "" {
		url = baseUrl
	} else {
		// Try to figure out trunk from the repo path
		if strings.Contains(repoPath, "/trunk") {
			// This is already trunk, so create branch from this
			url = repoPath
		} else {
			// Assume root of repository (may need to adjust for your setup)
			url = repoPath
		}
	}

	// Create repository structure using svn copy (equivalent to branch creation)
	branchPath := fmt.Sprintf("%s/branches/%s", strings.TrimSuffix(url, "/"), branchName)
	
	authArgs := getAuthArgs()
	args := append([]string{"copy", url, branchPath, "-m", fmt.Sprintf("Created branch %s", branchName)}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn copy failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Created branch '%s' at %s", branchName, branchPath)), nil
}

func handleSvnCheckout(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	url := request.GetString("url", "")

	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}
	if url == "" {
		return mcp.NewToolResultError("url is required"), nil
	}

	// Checkout the provided URL to repo path
	authArgs := getAuthArgs()
	args := append([]string{"checkout", url, repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn checkout failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Checked out '%s' to '%s'", url, repoPath)), nil
}

func handleSvnShow(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	revision := request.GetString("revision", "")

	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}
	if revision == "" {
		return mcp.NewToolResultError("revision is required"), nil
	}

	// Show contents of a specific revision
	authArgs := getAuthArgs()
	args := append([]string{"cat", "-r", revision, repoPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("svn cat failed: %v\n%s", err, string(out))), nil
	}

	return mcp.NewToolResultText(string(out)), nil
}

func handleSvnBranch(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	repoPath := request.GetString("repo_path", "")
	if repoPath == "" {
		return mcp.NewToolResultError("repo_path is required"), nil
	}

	// List branches by checking directories in branches folder
	branchesPath := fmt.Sprintf("%s/branches", repoPath)
	authArgs := getAuthArgs()
	args := append([]string{"list", branchesPath}, authArgs...)
	cmd := exec.Command("svn", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// If no branches directory, try to get branches from repository root or return error
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list branches: %v\n%s", err, string(out))), nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return mcp.NewToolResultText("No branches found"), nil
	}

	return mcp.NewToolResultText(output), nil
}