package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Wrapper handles git operations.
type Wrapper struct {
	WorkingDir string
}

func New(workingDir string) *Wrapper {
	return &Wrapper{WorkingDir: workingDir}
}

func (g *Wrapper) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.WorkingDir
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("git error: %s: %s", err, stderr.String())
	}
	return strings.TrimSpace(out.String()), nil
}

// Init initializes a new git repository.
func (g *Wrapper) Init() error {
	_, err := g.run("init")
	return err
}

// AddRemote adds a remote repository.
func (g *Wrapper) AddRemote(name, url string) error {
	_, err := g.run("remote", "add", name, url)
	return err
}

// Fetch fetches from a remote.
func (g *Wrapper) Fetch(remote string) error {
	_, err := g.run("fetch", remote)
	return err
}

// MergeTree runs git merge-tree to simulate a merge.
// It returns the output which can be parsed for conflicts.
func (g *Wrapper) MergeTree(base, branch1, branch2 string) (string, error) {
	return g.run("merge-tree", base, branch1, branch2)
}

// MergeBase finds the common ancestor.
func (g *Wrapper) MergeBase(commit1, commit2 string) (string, error) {
	return g.run("merge-base", commit1, commit2)
}

// GetHeadHash returns the current HEAD hash.
func (g *Wrapper) GetHeadHash() (string, error) {
	return g.run("rev-parse", "HEAD")
}

// Commit commits changes with a message.
func (g *Wrapper) Commit(message string) error {
	_, err := g.run("add", ".")
	if err != nil {
		return err
	}
	_, err = g.run("commit", "-m", message)
	return err
}
