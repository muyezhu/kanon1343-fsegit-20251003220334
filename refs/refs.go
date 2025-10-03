package refs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kanon1343/fsegit/sha"
	"github.com/kanon1343/fsegit/util"
)

const DefaultBranch = "refs/heads/main"

type Refs struct {
	path string
}

func New() (*Refs, error) {
	gitRoot, err := util.FindGitRoot(".")
	if err != nil {
		return nil, fmt.Errorf("not a git repository")
	}
	return &Refs{
		path: filepath.Join(gitRoot, ".git"),
	}, nil
}

func (r *Refs) ReadHead() (string, error) {
	headPath := filepath.Join(r.path, "HEAD")
	data, err := os.ReadFile(headPath)
	if os.IsNotExist(err) {
		// On the first commit, HEAD doesn't exist yet.
		// We'll create it and point it to the default branch.
		return "ref: " + DefaultBranch, nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func (r *Refs) UpdateHead(hash sha.SHA1) error {
	headContent, err := r.ReadHead()
	if err != nil {
		return err
	}

	var refPath string
	if strings.HasPrefix(headContent, "ref: ") {
		refPath = strings.TrimPrefix(headContent, "ref: ")
	} else {
		// Detached HEAD, update HEAD directly
		refPath = "HEAD"
	}

	// If the refPath is HEAD, it's a detached head. Otherwise, it's a branch.
	// In the case of the very first commit, headContent is `ref: refs/heads/main`
	// but the HEAD file doesn't exist. We need to write both.
	if refPath == "HEAD" || headContent == "ref: "+DefaultBranch {
		headPath := filepath.Join(r.path, "HEAD")
		if err := os.WriteFile(headPath, []byte("ref: "+DefaultBranch), 0644); err != nil {
			return err
		}
	}

	// Now write the hash to the actual ref file (e.g., .git/refs/heads/main)
	fullRefPath := filepath.Join(r.path, refPath)
	if err := os.MkdirAll(filepath.Dir(fullRefPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(fullRefPath, []byte(hash.String()), 0644)
}

func (r *Refs) GetHeadHash() (sha.SHA1, error) {
	head, err := r.ReadHead()
	if err != nil {
		return nil, err
	}

	if strings.HasPrefix(head, "ref: ") {
		refPath := strings.TrimPrefix(head, "ref: ")
		return r.readRef(refPath)
	}

	// Detached HEAD, so HEAD contains the hash directly
	return sha.FromString(head)
}

func (r *Refs) readRef(refPath string) (sha.SHA1, error) {
	path := filepath.Join(r.path, refPath)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil // No branch, no hash
	}
	if err != nil {
		return nil, err
	}
	return sha.FromString(strings.TrimSpace(string(data)))
}