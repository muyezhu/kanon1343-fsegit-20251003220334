package index

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kanon1343/fsegit/sha"
	"github.com/kanon1343/fsegit/util"
)

type Index struct {
	Entries map[string]*Entry
	path    string
}

func New(path string) (*Index, error) {
	index := &Index{
		Entries: make(map[string]*Entry),
		path:    path,
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return index, nil
	}

	if err := index.read(); err != nil {
		return nil, err
	}

	return index, nil
}

func (idx *Index) Add(hash sha.SHA1, path string) {
	idx.Entries[path] = &Entry{
		Hash: hash,
		Path: path,
	}
}

func (idx *Index) read() error {
	file, err := os.Open(idx.path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, " ")
		if len(parts) != 2 {
			continue
		}
		hash, err := sha.FromString(parts[0])
		if err != nil {
			continue
		}

		idx.Entries[parts[1]] = &Entry{
			Hash: hash,
			Path: parts[1],
		}
	}
	return scanner.Err()
}

func (idx *Index) Write() error {
	var buffer bytes.Buffer
	for _, entry := range idx.Entries {
		buffer.WriteString(fmt.Sprintf("%s %s\n", entry.Hash, entry.Path))
	}

	return os.WriteFile(idx.path, buffer.Bytes(), 0644)
}

func GetIndex() (*Index, error) {
	gitRoot, err := util.FindGitRoot(".")
	if err != nil {
		return nil, fmt.Errorf("not a git repository")
	}
	indexPath := filepath.Join(gitRoot, ".git", "index")
	return New(indexPath)
}