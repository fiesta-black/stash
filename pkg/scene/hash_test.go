package scene

import (
	"testing"

	"github.com/stashapp/stash/pkg/models"
)

func TestGetSceneGeneratedHash(t *testing.T) {
	const baseHash = "file-hash"
	startA, endA := 10.0, 20.0
	startB, endB := 30.0, 40.0

	fullFile := models.Scene{OSHash: baseHash}
	if got := GetSceneGeneratedHash(&fullFile, models.HashAlgorithmOshash); got != baseHash {
		t.Fatalf("full-file hash = %q, want %q", got, baseHash)
	}

	sceneA := models.Scene{OSHash: baseHash, CustomStartTime: &startA, CustomEndTime: &endA}
	hashA := GetSceneGeneratedHash(&sceneA, models.HashAlgorithmOshash)
	if hashA == baseHash {
		t.Fatal("bounded scene hash should differ from the file hash")
	}
	if repeated := GetSceneGeneratedHash(&sceneA, models.HashAlgorithmOshash); repeated != hashA {
		t.Fatalf("same bounds produced inconsistent hashes: %q and %q", hashA, repeated)
	}

	sceneB := models.Scene{OSHash: baseHash, CustomStartTime: &startB, CustomEndTime: &endB}
	if hashB := GetSceneGeneratedHash(&sceneB, models.HashAlgorithmOshash); hashB == hashA {
		t.Fatal("scenes with different bounds should have different hashes")
	}
	if got := GetSceneGeneratedHash(&models.Scene{}, models.HashAlgorithmOshash); got != "" {
		t.Errorf("hash for scene without a file hash = %q, want empty", got)
	}
}
