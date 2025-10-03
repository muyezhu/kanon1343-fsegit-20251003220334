package util

import (
	"errors"
	"io/ioutil"
	"path/filepath"
)

var ErrNotGitRepository = errors.New("not git repository")

// pathで指定したリポジトリのルートディレクトリを返す
func FindGitRoot(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	for {
		files, err := ioutil.ReadDir(absPath)
		if err == nil {
			for _, file := range files {
				if file.IsDir() && file.Name() == ".git" {
					return absPath, nil
				}
			}
		}

		parent := filepath.Dir(absPath)
		if parent == absPath { // Reached the root directory
			return "", ErrNotGitRepository
		}
		absPath = parent
	}
}