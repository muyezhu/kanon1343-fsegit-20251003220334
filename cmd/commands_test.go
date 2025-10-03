package cmd

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kanon1343/fsegit/index"
	"github.com/kanon1343/fsegit/object"
	"github.com/kanon1343/fsegit/refs"
	"github.com/kanon1343/fsegit/store"
	"github.com/kanon1343/fsegit/util"
)

func setupTestRepo(t *testing.T) (string, func()) {
	t.Helper()
	tempDir, err := ioutil.TempDir("", "fsegit-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Initialize a git repository
	if _, err := util.FindGitRoot(tempDir); err == util.ErrNotGitRepository {
		gitDir := filepath.Join(tempDir, ".git")
		if err := os.MkdirAll(filepath.Join(gitDir, "objects"), 0755); err != nil {
			t.Fatalf("Failed to create .git/objects dir: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(gitDir, "refs", "heads"), 0755); err != nil {
			t.Fatalf("Failed to create .git/refs/heads dir: %v", err)
		}
		// Set HEAD to default branch, even though it doesn't point to a commit yet
		headPath := filepath.Join(gitDir, "HEAD")
		if err := ioutil.WriteFile(headPath, []byte("ref: "+refs.DefaultBranch), 0644); err != nil {
			t.Fatalf("Failed to write initial HEAD: %v", err)
		}
	} else if err != nil {
		t.Fatalf("Error finding git root: %v", err)
	}

	// Change working directory to the test repo
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current working directory: %v", err)
	}
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change working directory: %v", err)
	}

	cleanup := func() {
		os.Chdir(originalWD)
		os.RemoveAll(tempDir)
	}

	return tempDir, cleanup
}

func TestAddCommit(t *testing.T) {
	_, cleanup := setupTestRepo(t)
	defer cleanup()

	// 1. Create files and a directory
	testFileData1 := []byte("hello world")
	if err := ioutil.WriteFile("hello.txt", testFileData1, 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	if err := os.Mkdir("subdir", 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}
	testFileData2 := []byte("hello from subdir")
	if err := ioutil.WriteFile(filepath.Join("subdir", "sub.txt"), testFileData2, 0644); err != nil {
		t.Fatalf("Failed to write test file in subdir: %v", err)
	}

	// 2. Run `add` command on the directory
	rootCmd.SetArgs([]string{"add", "."})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// 3. Verify the index
	idx, err := index.GetIndex()
	if err != nil {
		t.Fatalf("Failed to get index: %v", err)
	}
	if len(idx.Entries) != 2 {
		t.Fatalf("Expected 2 entries in index, got %d", len(idx.Entries))
	}

	expectedBlob1 := object.NewObject(object.BlobObject, testFileData1)
	entry1, ok := idx.Entries["hello.txt"]
	if !ok {
		t.Fatalf("File 'hello.txt' not found in index")
	}
	if !strings.EqualFold(entry1.Hash.String(), expectedBlob1.Hash.String()) {
		t.Fatalf("Index hash mismatch for hello.txt: got %s, want %s", entry1.Hash, expectedBlob1.Hash)
	}

	expectedBlob2 := object.NewObject(object.BlobObject, testFileData2)
	entry2, ok := idx.Entries[filepath.Join("subdir", "sub.txt")]
	if !ok {
		t.Fatalf("File 'subdir/sub.txt' not found in index")
	}
	if !strings.EqualFold(entry2.Hash.String(), expectedBlob2.Hash.String()) {
		t.Fatalf("Index hash mismatch for subdir/sub.txt: got %s, want %s", entry2.Hash, expectedBlob2.Hash)
	}

	// 4. Set author info and run `commit`
	os.Setenv("GIT_AUTHOR_NAME", "Test Author")
	os.Setenv("GIT_AUTHOR_EMAIL", "author@example.com")
	defer os.Unsetenv("GIT_AUTHOR_NAME")
	defer os.Unsetenv("GIT_AUTHOR_EMAIL")

	commitMessage := "Initial commit"
	rootCmd.SetArgs([]string{"commit", "-m", commitMessage})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("commit command failed: %v", err)
	}

	// 5. Verify HEAD and branch ref
	r, err := refs.New()
	if err != nil {
		t.Fatalf("Failed to create refs client: %v", err)
	}
	headContent, err := r.ReadHead()
	if err != nil {
		t.Fatalf("Failed to read HEAD: %v", err)
	}
	expectedHeadContent := "ref: " + refs.DefaultBranch
	if headContent != expectedHeadContent {
		t.Fatalf("HEAD content mismatch: got %s, want %s", headContent, expectedHeadContent)
	}

	headHash, err := r.GetHeadHash()
	if err != nil {
		t.Fatalf("Failed to get head hash: %v", err)
	}
	if headHash == nil {
		t.Fatalf("HEAD hash is nil after commit")
	}

	// 6. Verify the commit object
	s, err := store.NewClient(".")
	if err != nil {
		t.Fatalf("Failed to create store client: %v", err)
	}
	commitObj, err := s.GetObject(headHash)
	if err != nil {
		t.Fatalf("Failed to get commit object from HEAD hash: %v", err)
	}
	if commitObj.Type != object.CommitObject {
		t.Fatalf("Object at HEAD is not a commit object, but %s", commitObj.Type)
	}

	commitContent := string(commitObj.Data)
	if !strings.Contains(commitContent, "Test Author <author@example.com>") {
		t.Fatalf("Author info not found in commit object")
	}
	if !strings.Contains(commitContent, commitMessage) {
		t.Fatalf("Commit message not found in commit object")
	}
}