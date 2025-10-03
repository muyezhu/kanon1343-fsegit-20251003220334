package sha

import (
	"encoding/hex"
	"fmt"
)

type SHA1 []byte // len(SHA1) == 20

func (sha1 SHA1) String() string {
	return hex.EncodeToString(sha1)
}

// FromString converts a hex string to a SHA1.
func FromString(s string) (SHA1, error) {
	decoded, err := hex.DecodeString(s)
	if err != nil {
		return nil, err
	}
	if len(decoded) != 20 {
		return nil, fmt.Errorf("invalid sha1 string length: %s", s)
	}
	var sha1 SHA1 = decoded
	return sha1, nil
}