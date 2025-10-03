/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/kanon1343/fsegit/index"
	"github.com/kanon1343/fsegit/object"
	"github.com/kanon1343/fsegit/refs"
	"github.com/kanon1343/fsegit/store"
	"github.com/spf13/cobra"
)

var message string

// commitCmd represents the commit command
var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Record changes to the repository",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if message == "" {
			return fmt.Errorf("commit message must be specified with -m flag")
		}

		// Get the index
		idx, err := index.GetIndex()
		if err != nil {
			return err
		}

		if len(idx.Entries) == 0 {
			return fmt.Errorf("nothing to commit, working tree clean")
		}

		// Create tree entries from the index
		var treeEntries []object.TreeEntry
		for path, entry := range idx.Entries {
			treeEntries = append(treeEntries, object.TreeEntry{
				Mode: "100644", // Regular file mode
				Path: path,
				Hash: entry.Hash,
			})
		}
		tree := object.NewTree(treeEntries)
		treeObj := object.NewObject(object.TreeObject, tree.Serialize())

		// Get the refs client
		r, err := refs.New()
		if err != nil {
			return err
		}

		// Get the parent commit hash
		parentHash, err := r.GetHeadHash()
		if err != nil {
			return err
		}

		// Get author and committer info
		authorName := os.Getenv("GIT_AUTHOR_NAME")
		if authorName == "" {
			authorName = "fsegit-user"
		}
		authorEmail := os.Getenv("GIT_AUTHOR_EMAIL")
		if authorEmail == "" {
			authorEmail = "fsegit-user@example.com"
		}
		author := object.Sign{
			Name:      authorName,
			Email:     authorEmail,
			Timestamp: time.Now(),
		}
		// For simplicity, committer is the same as author
		committer := author

		commitData := fmt.Sprintf("tree %s\n", treeObj.Hash)
		if parentHash != nil {
			commitData += fmt.Sprintf("parent %s\n", parentHash)
		}
		commitData += fmt.Sprintf("author %s <%s> %d %s\n", author.Name, author.Email, author.Timestamp.Unix(), author.Timestamp.Format("-0700"))
		commitData += fmt.Sprintf("committer %s <%s> %d %s\n", committer.Name, committer.Email, committer.Timestamp.Unix(), committer.Timestamp.Format("-0700"))
		commitData += fmt.Sprintf("\n%s\n", message)

		commitObj := object.NewObject(object.CommitObject, []byte(commitData))

		// Get the store client
		s, err := store.NewClient(".")
		if err != nil {
			return err
		}

		// Write the tree and commit objects
		if err := s.WriteObject(treeObj); err != nil {
			return err
		}
		if err := s.WriteObject(commitObj); err != nil {
			return err
		}

		// Update HEAD
		if err := r.UpdateHead(commitObj.Hash); err != nil {
			return err
		}

		fmt.Printf("[%s] %s\n", commitObj.Hash.String()[:7], message)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(commitCmd)

	commitCmd.Flags().StringVarP(&message, "message", "m", "", "Commit message")
}