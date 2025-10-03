/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/kanon1343/fsegit/index"
	"github.com/kanon1343/fsegit/object"
	"github.com/kanon1343/fsegit/store"
	"github.com/kanon1343/fsegit/util"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add file contents to the index",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("nothing specified, nothing added")
		}

		gitRoot, err := util.FindGitRoot(".")
		if err != nil {
			return err
		}

		client, err := store.NewClient(gitRoot)
		if err != nil {
			return err
		}

		idx, err := index.GetIndex()
		if err != nil {
			return err
		}

		for _, arg := range args {
			err := processPath(client, idx, gitRoot, arg)
			if err != nil {
				return err
			}
		}

		// Write the updated index
		if err := idx.Write(); err != nil {
			return fmt.Errorf("failed to write index: %w", err)
		}

		return nil
	},
}

func processPath(client *store.Client, idx *index.Index, gitRoot, path string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat %s: %w", path, err)
	}

	if fileInfo.IsDir() {
		return walkDir(client, idx, gitRoot, path)
	}
	return addFile(client, idx, gitRoot, path)
}

func walkDir(client *store.Client, idx *index.Index, gitRoot, dirPath string) error {
	return filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Ignore the .git directory itself
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		// Add only files
		if !info.IsDir() {
			if err := addFile(client, idx, gitRoot, path); err != nil {
				// We can choose to either stop on first error, or just print and continue.
				// For now, let's stop.
				return err
			}
		}
		return nil
	})
}

func addFile(client *store.Client, idx *index.Index, gitRoot, filePath string) error {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	obj := object.NewObject(object.BlobObject, data)

	if err := client.WriteObject(obj); err != nil {
		return fmt.Errorf("failed to write object for file %s: %w", filePath, err)
	}

	// Get path relative to git root for the index
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	indexPath, err := filepath.Rel(gitRoot, absPath)
	if err != nil {
		return err
	}

	idx.Add(obj.Hash, indexPath)
	fmt.Printf("Added '%s' to the index\n", indexPath)
	return nil
}

func init() {
	rootCmd.AddCommand(addCmd)
}