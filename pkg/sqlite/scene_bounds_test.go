package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stashapp/stash/pkg/models"
	"github.com/stashapp/stash/pkg/sqlite"
	"github.com/stretchr/testify/require"
)

func TestSceneFileBoundsCanBeSharedIndependently(t *testing.T) {
	database := sqlite.NewDatabase()
	err := database.Open(filepath.Join(t.TempDir(), "scene-bounds.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, database.Close())
	})

	ctx, err := database.Begin(context.Background(), true)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, database.Rollback(ctx))
	})

	now := time.Now()
	folder := models.Folder{
		Path: filepath.Join(t.TempDir(), "media"),
		DirEntry: models.DirEntry{
			ModTime: now,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	require.NoError(t, database.Folder.Create(ctx, &folder))

	videoFile := &models.VideoFile{
		BaseFile: &models.BaseFile{
			Basename:       "shared.mp4",
			ParentFolderID: folder.ID,
			Size:           1,
			DirEntry:       models.DirEntry{ModTime: now},
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		Format:     "mp4",
		Width:      1920,
		Height:     1080,
		Duration:   100,
		VideoCodec: "h264",
		AudioCodec: "aac",
		FrameRate:  24,
		BitRate:    1000,
	}
	require.NoError(t, database.File.Create(ctx, videoFile))

	sceneIDs := make([]int, 2)
	for i := range sceneIDs {
		scene := models.NewScene()
		require.NoError(t, database.Scene.Create(ctx, &scene, nil))
		sceneIDs[i] = scene.ID
		require.NoError(t, database.Scene.AssignFiles(ctx, scene.ID, []models.FileID{videoFile.ID}))
	}

	bounds := [][2]float64{{10, 30}, {45, 75}}
	for i, sceneID := range sceneIDs {
		_, err := database.Scene.UpdatePartial(ctx, sceneID, models.ScenePartial{
			CustomStartTime: models.NewOptionalFloat64(bounds[i][0]),
			CustomEndTime:   models.NewOptionalFloat64(bounds[i][1]),
		})
		require.NoError(t, err)
	}

	for i, sceneID := range sceneIDs {
		scene, err := database.Scene.Find(ctx, sceneID)
		require.NoError(t, err)
		require.NotNil(t, scene.CustomStartTime)
		require.NotNil(t, scene.CustomEndTime)
		require.Equal(t, bounds[i][0], *scene.CustomStartTime)
		require.Equal(t, bounds[i][1], *scene.CustomEndTime)
	}

	_, err = database.Scene.UpdatePartial(ctx, sceneIDs[0], models.ScenePartial{
		CustomStartTime: models.OptionalFloat64{Set: true, Null: true},
	})
	require.NoError(t, err)

	firstScene, err := database.Scene.Find(ctx, sceneIDs[0])
	require.NoError(t, err)
	require.Nil(t, firstScene.CustomStartTime)
	require.NotNil(t, firstScene.CustomEndTime)
	require.Equal(t, bounds[0][1], *firstScene.CustomEndTime)

	secondScene, err := database.Scene.Find(ctx, sceneIDs[1])
	require.NoError(t, err)
	require.NotNil(t, secondScene.CustomStartTime)
	require.NotNil(t, secondScene.CustomEndTime)
	require.Equal(t, bounds[1][0], *secondScene.CustomStartTime)
	require.Equal(t, bounds[1][1], *secondScene.CustomEndTime)

	_, err = database.Scene.UpdatePartial(ctx, sceneIDs[0], models.ScenePartial{
		CustomEndTime: models.NewOptionalFloat64(videoFile.Duration + 1),
	})
	require.Error(t, err)
}
