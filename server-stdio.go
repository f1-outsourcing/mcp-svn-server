package main

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// NewServer creates a new SVN MCP server with all svn tools registered.
func NewServer() *server.MCPServer {
	s := server.NewMCPServer(
		"mcp-svn-stdio",
		version,
		server.WithToolCapabilities(true),
	)

	// Register all svn tools
	registerTools(s)

	return s
}

func registerTools(s *server.MCPServer) {
	// svn_status - Show working tree status
	s.AddTool(mcp.NewTool("svn_status",
		mcp.WithDescription("Shows the working tree status"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
	), handleSvnStatus)

	// svn_diff_unstaged - Show unstaged changes (in SVN, this would be uncommitted changes)
	s.AddTool(mcp.NewTool("svn_diff_unstaged",
		mcp.WithDescription("Shows changes in working directory not yet committed"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
	), handleSvnDiffUnstaged)

	// svn_diff_staged - Show staged changes (SVN uses different approach)
	s.AddTool(mcp.NewTool("svn_diff_staged",
		mcp.WithDescription("Shows changes that are staged for commit (SVN equivalent)"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
	), handleSvnDiffStaged)

	// svn_diff - Show differences between revisions
	s.AddTool(mcp.NewTool("svn_diff",
		mcp.WithDescription("Shows differences between revisions"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("target",
			mcp.Required(),
			mcp.Description("Target revision to compare with"),
		),
	), handleSvnDiff)

	// svn_add - Add files to version control
	s.AddTool(mcp.NewTool("svn_add",
		mcp.WithDescription("Adds file contents to version control"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithArray("files",
			mcp.Required(),
			mcp.Description("Array of file paths to add"),
			mcp.Items(map[string]any{"type": "string"}),
		),
	), handleSvnAdd)

	// svn_restore - Restore a file in the working directory to HEAD
	s.AddTool(mcp.NewTool("svn_restore",
		mcp.WithDescription("Restores a file in the working directory to the last committed version"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Path of the file to restore"),
		),
	), handleSvnRestore)

	// svn_reset - Revert changes (SVN equivalent would be revert)
	s.AddTool(mcp.NewTool("svn_reset",
		mcp.WithDescription("Reverts all local changes (SVN equivalent of reset)"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
	), handleSvnReset)

	// svn_commit - Create a commit
	s.AddTool(mcp.NewTool("svn_commit",
		mcp.WithDescription("Records changes to the repository"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("message",
			mcp.Required(),
			mcp.Description("Commit message"),
		),
	), handleSvnCommit)

	// svn_log - Show commit history
	s.AddTool(mcp.NewTool("svn_log",
		mcp.WithDescription("Shows the commit logs"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithNumber("max_count",
			mcp.Description("Maximum number of commits to show (default: 10)"),
		),
	), handleSvnLog)

	// svn_create_branch - Create a new branch (in SVN this would be a copy operation)
	s.AddTool(mcp.NewTool("svn_create_branch",
		mcp.WithDescription("Creates a new branch by copying the repository"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("branch_name",
			mcp.Required(),
			mcp.Description("Name of the new branch"),
		),
		mcp.WithString("base_url",
			mcp.Description("Base URL to create branch from (defaults to trunk)"),
		),
	), handleSvnCreateBranch)

	// svn_checkout - Switch to a different branch/revision
	s.AddTool(mcp.NewTool("svn_checkout",
		mcp.WithDescription("Switches to a different branch or revision"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("url",
			mcp.Required(),
			mcp.Description("URL of branch or revision to checkout"),
		),
	), handleSvnCheckout)

	// svn_show - Show revision contents
	s.AddTool(mcp.NewTool("svn_show",
		mcp.WithDescription("Shows the contents of a revision"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
		mcp.WithString("revision",
			mcp.Required(),
			mcp.Description("The revision to show"),
		),
	), handleSvnShow)

	// svn_branch - List branches (SVN equivalent is to list directories in repo structure)
	s.AddTool(mcp.NewTool("svn_branch",
		mcp.WithDescription("Lists SVN repository branches"),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Path to SVN repository"),
		),
	), handleSvnBranch)
}