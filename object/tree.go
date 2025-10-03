package object

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/kanon1343/fsegit/sha"
)

type TreeEntry struct {
	Mode string
	Path string
	Hash sha.SHA1
}

type Tree struct {
	Entries []TreeEntry
}

func (t *Tree) Serialize() []byte {
	var buffer bytes.Buffer
	for _, entry := range t.Entries {
		buffer.WriteString(fmt.Sprintf("%s %s\x00", entry.Mode, entry.Path))
		buffer.Write(entry.Hash)
	}
	return buffer.Bytes()
}

func NewTree(entries []TreeEntry) *Tree {
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return &Tree{Entries: entries}
}