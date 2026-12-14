package manager

import (
	"context"
	"fmt"

	"github.com/stashapp/stash/pkg/fsutil"
	"github.com/stashapp/stash/pkg/logger"
	"github.com/stashapp/stash/pkg/models"
	sceneutil "github.com/stashapp/stash/pkg/scene"
)

type GenerateSpriteTask struct {
	Scene               models.Scene
	Overwrite           bool
	fileNamingAlgorithm models.HashAlgorithm
}

func (t *GenerateSpriteTask) GetDescription() string {
	return fmt.Sprintf("Generating sprites for %s", t.Scene.Path)
}

func (t *GenerateSpriteTask) Start(ctx context.Context) {
	if !t.required() {
		return
	}

	ffprobe := instance.FFProbe
	videoFile, err := ffprobe.NewVideoFile(t.Scene.Path)
	if err != nil {
		logger.Errorf("error reading video file: %s", err.Error())
		return
	}

	startTime := 0.0
	if t.Scene.CustomStartTime != nil {
		startTime = *t.Scene.CustomStartTime
	}
	endTime := videoFile.VideoStreamDuration
	if t.Scene.CustomEndTime != nil {
		endTime = *t.Scene.CustomEndTime
	}
	if startTime < 0 || endTime <= startTime || endTime > videoFile.VideoStreamDuration {
		logger.Errorf("invalid scene time bounds %.3f-%.3f for %s (duration %.3f)", startTime, endTime, t.Scene.Path, videoFile.VideoStreamDuration)
		return
	}

	sceneHash := sceneutil.GetSceneGeneratedHash(&t.Scene, t.fileNamingAlgorithm)
	imagePath := instance.Paths.Scene.GetSpriteImageFilePath(sceneHash)
	vttPath := instance.Paths.Scene.GetSpriteVttFilePath(sceneHash)

	cfg := DefaultSpriteGeneratorConfig
	cfg.SpriteSize = instance.Config.GetSpriteScreenshotSize()

	if instance.Config.GetUseCustomSpriteInterval() {
		cfg.MinimumSprites = instance.Config.GetMinimumSprites()
		cfg.MaximumSprites = instance.Config.GetMaximumSprites()
		cfg.SpriteInterval = instance.Config.GetSpriteInterval()
	}

	generator, err := NewSpriteGenerator(*videoFile, sceneHash, imagePath, vttPath, cfg, startTime, endTime)

	if err != nil {
		logger.Errorf("error creating sprite generator: %s", err.Error())
		return
	}
	generator.Overwrite = t.Overwrite

	if err := generator.Generate(); err != nil {
		logger.Errorf("error generating sprite: %s", err.Error())
		logErrorOutput(err)
		return
	}
}

// required returns true if the sprite needs to be generated
func (t GenerateSpriteTask) required() bool {
	if t.Scene.Path == "" {
		return false
	}

	if t.Overwrite {
		return true
	}

	sceneHash := sceneutil.GetSceneGeneratedHash(&t.Scene, t.fileNamingAlgorithm)
	return !t.doesSpriteExist(sceneHash)
}

func (t *GenerateSpriteTask) doesSpriteExist(sceneChecksum string) bool {
	if sceneChecksum == "" {
		return false
	}

	imageExists, _ := fsutil.FileExists(instance.Paths.Scene.GetSpriteImageFilePath(sceneChecksum))
	vttExists, _ := fsutil.FileExists(instance.Paths.Scene.GetSpriteVttFilePath(sceneChecksum))
	return imageExists && vttExists
}
