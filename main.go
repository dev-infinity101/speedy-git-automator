package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type GitAutomator struct {
	workingDir string
	timeout    time.Duration
	dryRun     bool
}

type GitStatus struct {
	Branch        string
	Ahead         int
	Behind        int
	Modified      []string
	Untracked     []string
	Staged        []string
	HasConflicts  bool
}

func NewGitAutomator(workingDir string) *GitAutomator {
	return &GitAutomator{
		workingDir: workingDir,
		timeout:    30 * time.Second,
		dryRun:     false,
	}
}

func main() {
	fmt.Println("🚀 Enhanced Git Workflow Automator")
	fmt.Println("==================================")

	// Initialize automator
	wd, err := os.Getwd()
	if err != nil {
		fmt.Printf("❌ Error getting working directory: %v\n", err)
		return
	}
	
	fmt.Printf("📁 Working directory: %s\n", wd)

	automator := NewGitAutomator(wd)

	// Comprehensive initialization checks
	if err := automator.initialize(); err != nil {
		fmt.Printf("❌ Initialization failed: %v\n", err)
		
		// Additional troubleshooting info
		fmt.Println("\n🔧 Troubleshooting:")
		fmt.Println("1. Make sure you're in a Git repository directory")
		fmt.Println("2. Try running: git init (if this is a new project)")
		fmt.Println("3. Check if .git directory exists in current or parent directories")
		
		return
	}

	// Main workflow loop
	for {
		if err := automator.runWorkflow(); err != nil {
			fmt.Printf("❌ Workflow error: %v\n", err)
		}
		
		fmt.Print("\n🔄 Continue with another operation? (y/N): ")
		if !askConfirmation() {
			break
		}
		fmt.Println()
	}

	fmt.Println("👋 Thanks for using Speedy Git Automator!")
}

func (ga *GitAutomator) initialize() error {
	fmt.Println("🔍 Checking Git installation...")
	// Check Git installation
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is not installed or not in PATH")
	}
	fmt.Println("✅ Git found!")

	fmt.Println("🔍 Verifying Git repository...")
	// Verify we're in a Git repository
	if !ga.isGitRepository() {
		return fmt.Errorf("not a git repository (or any parent directories)")
	}
	fmt.Println("✅ Git repository confirmed!")

	fmt.Println("🔍 Checking Git configuration...")
	// Check for git configuration
	if err := ga.checkGitConfig(); err != nil {
		fmt.Printf("⚠️  Warning: %v\n", err)
	} else {
		fmt.Println("✅ Git configuration OK!")
	}

	fmt.Println("✅ Initialization complete!")
	return nil
}

func (ga *GitAutomator) isGitRepository() bool {
	fmt.Println("  🔍 Running: git rev-parse --git-dir")
	
	// Use a simple command without context timeout for basic checks
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = ga.workingDir
	
	err := cmd.Run()
	if err != nil {
		fmt.Printf("  ❌ Git repository check failed: %v\n", err)
		
		// Additional debugging
		if exitError, ok := err.(*exec.ExitError); ok {
			fmt.Printf("  📝 Git command exit code: %d\n", exitError.ExitCode())
		}
		
		// Try alternative check
		fmt.Println("  🔍 Trying alternative check...")
		if _, statErr := os.Stat(filepath.Join(ga.workingDir, ".git")); statErr == nil {
			fmt.Println("  ✅ Found .git directory!")
			return true
		} else {
			fmt.Printf("  ❌ No .git directory found: %v\n", statErr)
		}
		
		return false
	}
	fmt.Println("  ✅ Git directory found!")
	return true
}

func (ga *GitAutomator) checkGitConfig() error {
	fmt.Println("  🔍 Checking git user.name...")
	// Use simple command without timeout for config checks
	cmd := exec.Command("git", "config", "user.name")
	cmd.Dir = ga.workingDir
	
	if _, err := cmd.Output(); err != nil {
		fmt.Println("  ⚠️  Git user.name not configured")
		return fmt.Errorf("git user.name not configured")
	}
	fmt.Println("  ✅ Git user.name OK!")
	
	fmt.Println("  🔍 Checking git user.email...")
	cmd = exec.Command("git", "config", "user.email")
	cmd.Dir = ga.workingDir
	
	if _, err := cmd.Output(); err != nil {
		fmt.Println("  ⚠️  Git user.email not configured")
		return fmt.Errorf("git user.email not configured")
	}
	fmt.Println("  ✅ Git user.email OK!")
	
	return nil
}

func (ga *GitAutomator) runWorkflow() error {
	// Get current Git status
	status, err := ga.getGitStatus()
	if err != nil {
		return fmt.Errorf("failed to get git status: %v", err)
	}

	// Display current status
	ga.displayStatus(status)

	// Show menu and handle choice
	return ga.handleUserChoice(status)
}

func (ga *GitAutomator) getGitStatus() (*GitStatus, error) {
	status := &GitStatus{}

	// Get current branch
	if branch, err := ga.runGitCommandWithOutput("rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		status.Branch = strings.TrimSpace(branch)
	}

	// Get status information
	output, err := ga.runGitCommandWithOutput("status", "--porcelain", "-b")
	if err != nil {
		return nil, err
	}

	// Parse status output
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "##") {
			// Parse branch information for ahead/behind
			ga.parseBranchInfo(line, status)
		} else if len(line) >= 3 {
			filename := line[3:]
			switch line[:2] {
			case "M ", "MM", "AM", "AD":
				status.Staged = append(status.Staged, filename)
			case " M", " D", "MD":
				status.Modified = append(status.Modified, filename)
			case "??":
				status.Untracked = append(status.Untracked, filename)
			case "UU", "AA", "DD":
				status.HasConflicts = true
			}
		}
	}

	return status, nil
}

func (ga *GitAutomator) parseBranchInfo(line string, status *GitStatus) {
	// Parse ahead/behind information from branch line
	aheadRegex := regexp.MustCompile(`ahead (\d+)`)
	behindRegex := regexp.MustCompile(`behind (\d+)`)
	
	if matches := aheadRegex.FindStringSubmatch(line); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &status.Ahead)
	}
	if matches := behindRegex.FindStringSubmatch(line); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &status.Behind)
	}
}

func (ga *GitAutomator) displayStatus(status *GitStatus) {
	fmt.Printf("\n📍 Current Status\n")
	fmt.Printf("Branch: %s", status.Branch)
	
	if status.Ahead > 0 {
		fmt.Printf(" (↑%d ahead)", status.Ahead)
	}
	if status.Behind > 0 {
		fmt.Printf(" (↓%d behind)", status.Behind)
	}
	fmt.Println()

	if status.HasConflicts {
		fmt.Printf("⚠️  CONFLICTS DETECTED! Resolve conflicts before proceeding.\n")
	}

	if len(status.Staged) > 0 {
		fmt.Printf("📦 Staged changes: %d files\n", len(status.Staged))
	}
	if len(status.Modified) > 0 {
		fmt.Printf("📝 Modified files: %d files\n", len(status.Modified))
	}
	if len(status.Untracked) > 0 {
		fmt.Printf("❓ Untracked files: %d files\n", len(status.Untracked))
	}
}

func (ga *GitAutomator) handleUserChoice(status *GitStatus) error {
	fmt.Println("\n🎯 Choose an action:")
	fmt.Println("1. 📦 Stage all changes (git add .)")
	fmt.Println("2. 💬 Commit staged changes")
	fmt.Println("3. ⬆️  Push to remote")
	fmt.Println("4. 🚀 Smart workflow (stage → commit → push)")
	fmt.Println("5. 🌿 Branch operations")
	fmt.Println("6. ⬇️  Pull latest changes")
	fmt.Println("7. 🔍 Show detailed status")
	fmt.Println("8. 🧹 Cleanup workflow")
	fmt.Println("9. ⚙️  Advanced options")
	fmt.Println("0. 🚪 Exit")

	choice := getUserInput("\nEnter your choice: ")

	switch choice {
	case "1":
		return ga.stageChanges()
	case "2":
		return ga.commitChanges()
	case "3":
		return ga.pushChanges(status)
	case "4":
		return ga.smartWorkflow(status)
	case "5":
		return ga.branchOperations()
	case "6":
		return ga.pullChanges()
	case "7":
		return ga.showDetailedStatus()
	case "8":
		return ga.cleanupWorkflow()
	case "9":
		return ga.advancedOptions()
	case "0":
		os.Exit(0)
	default:
		fmt.Println("❌ Invalid choice. Please try again.")
	}

	return nil
}

func (ga *GitAutomator) stageChanges() error {
	fmt.Println("\n📦 Staging changes...")
	return ga.runGitCommand("add", ".")
}

func (ga *GitAutomator) commitChanges() error {
	// Check if there are staged changes
	output, err := ga.runGitCommandWithOutput("diff", "--cached", "--name-only")
	if err != nil {
		return err
	}
	
	if strings.TrimSpace(output) == "" {
		fmt.Println("⚠️  No staged changes to commit.")
		return nil
	}

	message := getUserInput("💬 Enter commit message: ")
	if message == "" {
		message = fmt.Sprintf("Auto commit - %s", time.Now().Format("2006-01-02 15:04:05"))
	}

	fmt.Printf("\n💾 Committing with message: %s\n", message)
	return ga.runGitCommand("commit", "-m", message)
}

func (ga *GitAutomator) pushChanges(status *GitStatus) error {
	// Check if there are commits to push
	if status.Ahead == 0 {
		fmt.Println("ℹ️  No commits to push.")
		return nil
	}

	// Check if we need to set upstream
	if err := ga.runGitCommand("push"); err != nil {
		// Try to set upstream for new branches
		fmt.Println("🌿 Setting upstream for new branch...")
		return ga.runGitCommand("push", "--set-upstream", "origin", status.Branch)
	}

	return nil
}

func (ga *GitAutomator) smartWorkflow(status *GitStatus) error {
	fmt.Println("\n🚀 Starting smart workflow...")

	// Check for conflicts first
	if status.HasConflicts {
		return fmt.Errorf("cannot proceed with conflicts present")
	}

	// Pull latest changes if behind
	if status.Behind > 0 {
		fmt.Println("⬇️  Pulling latest changes...")
		if err := ga.runGitCommand("pull"); err != nil {
			return fmt.Errorf("failed to pull: %v", err)
		}
	}

	// Stage changes if there are unstaged files
	if len(status.Modified) > 0 || len(status.Untracked) > 0 {
		fmt.Println("📦 Staging changes...")
		if err := ga.stageChanges(); err != nil {
			return err
		}
	}

	// Commit if there are staged changes
	return ga.commitAndPush()
}

func (ga *GitAutomator) commitAndPush() error {
	// Check for staged changes
	output, err := ga.runGitCommandWithOutput("diff", "--cached", "--name-only")
	if err != nil {
		return err
	}
	
	if strings.TrimSpace(output) == "" {
		fmt.Println("ℹ️  No changes to commit and push.")
		return nil
	}

	// Commit
	if err := ga.commitChanges(); err != nil {
		return err
	}

	// Push
	fmt.Println("⬆️  Pushing changes...")
	status, _ := ga.getGitStatus() // Refresh status
	return ga.pushChanges(status)
}

func (ga *GitAutomator) branchOperations() error {
	fmt.Println("\n🌿 Branch Operations:")
	fmt.Println("1. List branches")
	fmt.Println("2. Switch branch")
	fmt.Println("3. Create new branch")
	fmt.Println("4. Delete branch")

	choice := getUserInput("Choose operation: ")

	switch choice {
	case "1":
		return ga.runGitCommand("branch", "-a")
	case "2":
		return ga.switchBranch()
	case "3":
		return ga.createBranch()
	case "4":
		return ga.deleteBranch()
	default:
		fmt.Println("❌ Invalid choice.")
	}

	return nil
}

func (ga *GitAutomator) switchBranch() error {
	// Show available branches
	ga.runGitCommand("branch")
	
	branch := getUserInput("\n🌿 Enter branch name to switch to: ")
	if branch == "" {
		return fmt.Errorf("branch name cannot be empty")
	}

	return ga.runGitCommand("checkout", branch)
}

func (ga *GitAutomator) createBranch() error {
	branch := getUserInput("🌱 Enter new branch name: ")
	if branch == "" {
		return fmt.Errorf("branch name cannot be empty")
	}

	// Validate branch name
	if !isValidBranchName(branch) {
		return fmt.Errorf("invalid branch name")
	}

	return ga.runGitCommand("checkout", "-b", branch)
}

func (ga *GitAutomator) deleteBranch() error {
	ga.runGitCommand("branch")
	
	branch := getUserInput("\n🗑️  Enter branch name to delete: ")
	if branch == "" {
		return fmt.Errorf("branch name cannot be empty")
	}

	fmt.Printf("⚠️  Are you sure you want to delete branch '%s'? ", branch)
	if !askConfirmation() {
		return nil
	}

	return ga.runGitCommand("branch", "-d", branch)
}

func (ga *GitAutomator) pullChanges() error {
	fmt.Println("\n⬇️  Pulling latest changes...")
	return ga.runGitCommand("pull")
}

func (ga *GitAutomator) showDetailedStatus() error {
	fmt.Println("\n🔍 Detailed Status:")
	return ga.runGitCommand("status", "-v")
}

func (ga *GitAutomator) cleanupWorkflow() error {
	fmt.Println("\n🧹 Cleanup Options:")
	fmt.Println("1. Remove untracked files")
	fmt.Println("2. Reset unstaged changes")
	fmt.Println("3. Reset to last commit (hard)")

	choice := getUserInput("Choose cleanup option: ")

	switch choice {
	case "1":
		fmt.Print("⚠️  This will delete untracked files. Continue? ")
		if askConfirmation() {
			return ga.runGitCommand("clean", "-f")
		}
	case "2":
		fmt.Print("⚠️  This will reset unstaged changes. Continue? ")
		if askConfirmation() {
			return ga.runGitCommand("checkout", ".")
		}
	case "3":
		fmt.Print("⚠️  This will reset all changes to last commit. Continue? ")
		if askConfirmation() {
			return ga.runGitCommand("reset", "--hard", "HEAD")
		}
	}

	return nil
}

func (ga *GitAutomator) advancedOptions() error {
	fmt.Println("\n⚙️  Advanced Options:")
	fmt.Println("1. Toggle dry run mode")
	fmt.Println("2. Set timeout")
	fmt.Println("3. View git log")
	fmt.Println("4. Stash operations")

	choice := getUserInput("Choose option: ")

	switch choice {
	case "1":
		ga.dryRun = !ga.dryRun
		fmt.Printf("🔄 Dry run mode: %t\n", ga.dryRun)
	case "2":
		timeout := getUserInput("Enter timeout in seconds: ")
		if duration, err := time.ParseDuration(timeout + "s"); err == nil {
			ga.timeout = duration
			fmt.Printf("⏱️  Timeout set to: %v\n", ga.timeout)
		}
	case "3":
		return ga.runGitCommand("log", "--oneline", "-10")
	case "4":
		return ga.stashOperations()
	}

	return nil
}

func (ga *GitAutomator) stashOperations() error {
	fmt.Println("📚 Stash Operations:")
	fmt.Println("1. Stash changes")
	fmt.Println("2. List stashes")
	fmt.Println("3. Apply stash")
	fmt.Println("4. Pop stash")

	choice := getUserInput("Choose stash operation: ")

	switch choice {
	case "1":
		message := getUserInput("Stash message (optional): ")
		if message != "" {
			return ga.runGitCommand("stash", "save", message)
		}
		return ga.runGitCommand("stash")
	case "2":
		return ga.runGitCommand("stash", "list")
	case "3":
		return ga.runGitCommand("stash", "apply")
	case "4":
		return ga.runGitCommand("stash", "pop")
	}

	return nil
}

func (ga *GitAutomator) createCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = ga.workingDir
	return cmd
}

func (ga *GitAutomator) createCommandWithTimeout(args ...string) *exec.Cmd {
	ctx, cancel := context.WithTimeout(context.Background(), ga.timeout)
	// Don't defer cancel here - let the caller handle it
	_ = cancel // Avoid unused variable warning
	
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = ga.workingDir
	return cmd
}

func (ga *GitAutomator) runGitCommand(args ...string) error {
	if ga.dryRun {
		fmt.Printf("🔍 [DRY RUN] git %s\n", strings.Join(args, " "))
		return nil
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = ga.workingDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("🔧 Running: git %s\n", strings.Join(args, " "))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed: %v", err)
	}

	fmt.Println("✅ Command executed successfully!")
	return nil
}

func (ga *GitAutomator) runGitCommandWithOutput(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = ga.workingDir
	
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// Utility functions
func getUserInput(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func askConfirmation() bool {
	response := getUserInput("")
	return strings.ToLower(response) == "y" || strings.ToLower(response) == "yes"
}

func isValidBranchName(name string) bool {
	// Basic branch name validation
	if name == "" || strings.Contains(name, " ") {
		return false
	}
	// Add more validation rules as needed
	return true
}