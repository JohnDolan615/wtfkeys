package switcher

import (
	"strings"
	"sync"
)

// ExclusionChecker checks if an application should be excluded from WTFKey processing
type ExclusionChecker struct {
	apps map[string]struct{}
	mu   sync.RWMutex
}

// NewExclusionChecker creates a new exclusion checker with the given list of app names
func NewExclusionChecker(apps []string) *ExclusionChecker {
	e := &ExclusionChecker{
		apps: make(map[string]struct{}, len(apps)),
	}
	for _, app := range apps {
		e.apps[strings.ToLower(app)] = struct{}{}
	}
	return e
}

// IsExcluded checks if the given application name is in the exclusion list
// Comparison is case-insensitive
func (e *ExclusionChecker) IsExcluded(appName string) bool {
	if appName == "" {
		return false
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	_, ok := e.apps[strings.ToLower(appName)]
	return ok
}

// Update replaces the exclusion list with a new set of apps
func (e *ExclusionChecker) Update(apps []string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.apps = make(map[string]struct{}, len(apps))
	for _, app := range apps {
		e.apps[strings.ToLower(app)] = struct{}{}
	}
}
