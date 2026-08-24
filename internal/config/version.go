package config

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"devicedeploy/internal/store"
)

// ErrUnknownVersion is returned when a config version is missing.
var ErrUnknownVersion = errors.New("unknown config version")

// ErrNotPublished is returned when operating on an unpublished version.
var ErrNotPublished = errors.New("config version is not published")

// PublishVersion durably stores a new published config version.
func PublishVersion(state *store.State, name, content string) (int64, error) {
	if err := ValidateContent(content); err != nil {
		return 0, err
	}
	version := state.NextConfigVersion()
	cfg := &store.ConfigVersion{
		ID:          uuid.NewString(),
		Version:     version,
		Name:        name,
		Status:      store.VersionPublished,
		Content:     NormalizeContent(content),
		CreatedAt:   store.NowUTC(),
		PublishedAt: store.NowUTC(),
	}
	if err := state.PutConfigVersion(cfg); err != nil {
		return 0, fmt.Errorf("persist config version: %w", err)
	}
	return version, nil
}

// CreateDraft stores an unpublished draft revision.
func CreateDraft(state *store.State, name, content string) (int64, error) {
	if err := ValidateContent(content); err != nil {
		return 0, err
	}
	version := state.NextConfigVersion()
	cfg := &store.ConfigVersion{
		ID:        uuid.NewString(),
		Version:   version,
		Name:      name,
		Status:    store.VersionDraft,
		Content:   NormalizeContent(content),
		CreatedAt: store.NowUTC(),
	}
	if err := state.PutConfigVersion(cfg); err != nil {
		return 0, fmt.Errorf("persist draft config: %w", err)
	}
	return version, nil
}

// Get returns a config version by number.
func Get(state *store.State, version int64) (*store.ConfigVersion, bool) {
	return state.ConfigVersion(version)
}

// PreviousPublished returns the newest published version strictly older than
// the given version.
func PreviousPublished(state *store.State, before int64) (*store.ConfigVersion, error) {
	var best *store.ConfigVersion
	for _, version := range state.PublishedVersions() {
		if version.Version >= before {
			continue
		}
		if best == nil || version.Version > best.Version {
			best = version
		}
	}
	if best == nil {
		return nil, errors.New("no previous published version")
	}
	return best, nil
}
