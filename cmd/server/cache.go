package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"goprep/internal/progress"
)

type progressCacheFile struct {
	UpdatedAt time.Time                  `json:"updated_at"`
	Results   map[string]map[string]bool `json:"results"`
}

type progressCache struct {
	mu        sync.RWMutex
	path      string
	updatedAt time.Time
	results   map[string]map[string]bool
}

func newProgressCache(wsRoot string) *progressCache {
	c := &progressCache{
		path:    filepath.Join(wsRoot, ".progress.json"),
		results: make(map[string]map[string]bool),
	}
	c.load()
	return c
}

func (c *progressCache) load() {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	var file progressCacheFile
	if err := json.Unmarshal(data, &file); err != nil {
		return
	}
	c.updatedAt = file.UpdatedAt
	c.results = file.Results
	if c.results == nil {
		c.results = make(map[string]map[string]bool)
	}
}

func (c *progressCache) save() error {
	c.mu.RLock()
	file := progressCacheFile{
		UpdatedAt: c.updatedAt,
		Results:   c.results,
	}
	c.mu.RUnlock()

	data, err := json.Marshal(file)
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0o644)
}

func (c *progressCache) stale() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.updatedAt.IsZero()
}

func (c *progressCache) updatedAtUTC() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.updatedAt.IsZero() {
		return ""
	}
	return c.updatedAt.UTC().Format(time.RFC3339)
}

func (c *progressCache) apply(tasks []*progress.Task) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.updatedAt.IsZero() {
		return
	}
	progress.ApplyResults(tasks, c.results)
}

func (c *progressCache) mergeTopicResults(topic string, topicResults map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if topic == "" || topicResults == nil {
		return
	}
	if c.results[topic] == nil {
		c.results[topic] = make(map[string]bool)
	}
	for name, passed := range topicResults {
		c.results[topic][name] = passed
	}
	c.updatedAt = time.Now()
}

func (c *progressCache) replace(results map[string]map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results = results
	if c.results == nil {
		c.results = make(map[string]map[string]bool)
	}
	c.updatedAt = time.Now()
}

func (c *progressCache) markUnsolved(topic string, number int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.updatedAt.IsZero() {
		return
	}
	prefix := fmt.Sprintf("Test%02d_", number)
	if c.results[topic] == nil {
		c.results[topic] = make(map[string]bool)
	}
	found := false
	for name := range c.results[topic] {
		if strings.HasPrefix(name, prefix) {
			c.results[topic][name] = false
			found = true
		}
	}
	if !found {
		c.results[topic][prefix+"Reset"] = false
	}
	c.updatedAt = time.Now()
}
