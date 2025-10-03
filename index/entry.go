package index

import "github.com/kanon1343/fsegit/sha"

type Entry struct {
	Hash sha.SHA1
	Path string
}