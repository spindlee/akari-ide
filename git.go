package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type GitFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

type GitState struct {
	Root   string    `json:"root"`
	Branch string    `json:"branch"`
	Files  []GitFile `json:"files"`
}

func gitCommand(root string, args ...string) ([]byte, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("git %s: %s", strings.Join(args, " "), message)
	}
	return output, nil
}

func GitStatus(root string) (GitState, error) {
	if strings.TrimSpace(root) == "" {
		return GitState{}, errors.New("open a project folder before using Git")
	}
	top, err := gitCommand(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return GitState{}, err
	}
	repoRoot := strings.TrimSpace(string(top))
	branchOutput, err := gitCommand(repoRoot, "branch", "--show-current")
	if err != nil {
		return GitState{}, err
	}
	status, err := gitCommand(repoRoot, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return GitState{}, err
	}
	state := GitState{Root: repoRoot, Branch: strings.TrimSpace(string(branchOutput)), Files: []GitFile{}}
	for _, line := range strings.Split(strings.TrimRight(string(status), "\n"), "\n") {
		if len(line) < 4 {
			continue
		}
		state.Files = append(state.Files, GitFile{Status: line[:2], Path: line[3:]})
	}
	return state, nil
}

func GitDiff(root, path string, staged bool) (string, error) {
	args := []string{"diff", "--no-ext-diff"}
	if staged {
		args = append(args, "--cached")
	}
	args = append(args, "--")
	if path != "" {
		args = append(args, path)
	}
	output, err := gitCommand(root, args...)
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func GitStage(root string, paths []string) error {
	if len(paths) == 0 {
		return errors.New("select at least one file to stage")
	}
	args := []string{"add", "--"}
	for _, path := range paths {
		if filepath.IsAbs(path) {
			return errors.New("Git paths must be relative to the repository")
		}
		clean := filepath.Clean(path)
		if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return errors.New("Git paths must stay inside the repository")
		}
		args = append(args, clean)
	}
	_, err := gitCommand(root, args...)
	return err
}

func GitCommit(root, message string) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return errors.New("commit message is required")
	}
	_, err := gitCommand(root, "commit", "-m", message)
	return err
}
