package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type SearchMatch struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Content string `json:"content"`
}

const (
	maxSearchMatches = 1000
	maxSearchFile    = 2 * 1024 * 1024
)

var ignoredSearchDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"build": true, "dist": true, ".idea": true, ".vscode": true,
}

var errSearchLimit = errors.New("search stopped after 1000 matches")

func SearchProject(root, query string) ([]SearchMatch, error) {
	query = strings.TrimSpace(query)
	if root == "" {
		return nil, errors.New("open a project folder before searching")
	}
	if query == "" {
		return nil, errors.New("search query is required")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	results := make([]SearchMatch, 0)
	needle := strings.ToLower(query)
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && ignoredSearchDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > maxSearchFile {
			return nil
		}
		return searchFile(root, path, needle, &results)
	})
	if errors.Is(err, errSearchLimit) {
		return results, nil
	}
	return results, err
}

func searchFile(root, path, needle string, results *[]SearchMatch) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	sample := make([]byte, 512)
	n, err := file.Read(sample)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if bytes.IndexByte(sample[:n], 0) >= 0 {
		return nil
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), maxSearchFile)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if strings.Contains(strings.ToLower(text), needle) {
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			*results = append(*results, SearchMatch{Path: relative, Line: line, Content: text})
			if len(*results) >= maxSearchMatches {
				return errSearchLimit
			}
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, bufio.ErrTooLong) {
		return err
	}
	return nil
}
