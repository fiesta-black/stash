package models

import (
	"math"
	"reflect"
	"testing"
)

func TestValidateSceneTimeBounds(t *testing.T) {
	float64Pointer := func(value float64) *float64 {
		return &value
	}

	tests := []struct {
		name     string
		start    *float64
		end      *float64
		duration float64
		wantErr  bool
	}{
		{name: "default file bounds", duration: 100},
		{name: "custom start", start: float64Pointer(10), duration: 100},
		{name: "custom end at file end", end: float64Pointer(100), duration: 100},
		{name: "custom interval", start: float64Pointer(10), end: float64Pointer(90), duration: 100},
		{name: "negative start", start: float64Pointer(-1), duration: 100, wantErr: true},
		{name: "end past file", end: float64Pointer(101), duration: 100, wantErr: true},
		{name: "empty interval", start: float64Pointer(10), end: float64Pointer(10), duration: 100, wantErr: true},
		{name: "reversed interval", start: float64Pointer(20), end: float64Pointer(10), duration: 100, wantErr: true},
		{name: "non-finite start", start: float64Pointer(math.NaN()), duration: 100, wantErr: true},
		{name: "non-finite end", end: float64Pointer(math.Inf(1)), duration: 100, wantErr: true},
		{name: "invalid duration", duration: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSceneTimeBounds(tt.start, tt.end, tt.duration)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateSceneTimeBounds() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestScenePartial_UpdateInput(t *testing.T) {
	const (
		id    = 1
		idStr = "1"
	)

	var (
		title          = "title"
		code           = "1337"
		details        = "details"
		director       = "director"
		url            = "url"
		date           = "2001-02-03"
		productionDate = "2001-01-02"
		rating100      = 80
		organized      = true
		studioID       = 2
		studioIDStr    = "2"
	)

	dateObj, _ := ParseDate(date)
	productionDateObj, _ := ParseDate(productionDate)

	tests := []struct {
		name string
		id   int
		s    ScenePartial
		want SceneUpdateInput
	}{
		{
			"full",
			id,
			ScenePartial{
				Title:    NewOptionalString(title),
				Code:     NewOptionalString(code),
				Details:  NewOptionalString(details),
				Director: NewOptionalString(director),
				URLs: &UpdateStrings{
					Values: []string{url},
					Mode:   RelationshipUpdateModeSet,
				},
				Date:           NewOptionalDate(dateObj),
				ProductionDate: NewOptionalDate(productionDateObj),
				Rating:         NewOptionalInt(rating100),
				Organized:      NewOptionalBool(organized),
				StudioID:       NewOptionalInt(studioID),
			},
			SceneUpdateInput{
				ID:             idStr,
				Title:          &title,
				Code:           &code,
				Details:        &details,
				Director:       &director,
				Urls:           []string{url},
				Date:           &date,
				ProductionDate: &productionDate,
				Rating100:      &rating100,
				Organized:      &organized,
				StudioID:       &studioIDStr,
			},
		},
		{
			"empty",
			id,
			ScenePartial{},
			SceneUpdateInput{
				ID: idStr,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.UpdateInput(tt.id); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ScenePartial.UpdateInput() = %v, want %v", got, tt.want)
			}
		})
	}
}
