package scene

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/stashapp/stash/pkg/models"
)

// GetHash returns the hash of the file, based on the hash algorithm provided. If
// hash algorithm is MD5, then Checksum is returned. Otherwise, OSHash is returned.
func GetHash(f models.File, hashAlgorithm models.HashAlgorithm) string {
	switch hashAlgorithm {
	case models.HashAlgorithmMd5:
		return f.Base().Fingerprints.GetString(models.FingerprintTypeMD5)
	case models.HashAlgorithmOshash:
		return f.Base().Fingerprints.GetString(models.FingerprintTypeOshash)
	default:
		panic("unknown hash algorithm")
	}
}

func GetSceneGeneratedHash(s *models.Scene, hashAlgorithm models.HashAlgorithm) string {
	hash := s.GetHash(hashAlgorithm)
	if hash == "" || (s.CustomStartTime == nil && s.CustomEndTime == nil) {
		return hash
	}

	start, end := "default", "default"
	if s.CustomStartTime != nil {
		start = strconv.FormatFloat(*s.CustomStartTime, 'g', -1, 64)
	}
	if s.CustomEndTime != nil {
		end = strconv.FormatFloat(*s.CustomEndTime, 'g', -1, 64)
	}
	bounds := start + ":" + end
	digest := sha256.Sum256([]byte(bounds))
	return fmt.Sprintf("%s_%s", hash, hex.EncodeToString(digest[:6]))
}
