// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package picturetest holds an in memory object store for tests of the code
// that keeps and serves pictures.
package picturetest

import (
	"context"
	"slices"
	"sync"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
)

// Memory is a concurrency safe in memory object store. Like the real client it
// returns objectstore.ErrNotFound for a Get or Delete of a key it does not
// hold.
type Memory struct {
	mu      sync.Mutex
	objects map[string]entry
	gets    int

	// The three errors are returned by the matching method when set, before
	// anything else happens.
	PutErr, GetErr, DeleteErr error
}

type entry struct {
	contentType string
	body        []byte
}

// Put stores a copy of body.
func (m *Memory) Put(_ context.Context, key, contentType string, body []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.PutErr != nil {
		return m.PutErr
	}
	if m.objects == nil {
		m.objects = map[string]entry{}
	}
	m.objects[key] = entry{contentType: contentType, body: slices.Clone(body)}
	return nil
}

// Get returns a copy of the object.
func (m *Memory) Get(_ context.Context, key string) (objectstore.Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gets++
	if m.GetErr != nil {
		return objectstore.Object{}, m.GetErr
	}
	e, ok := m.objects[key]
	if !ok {
		return objectstore.Object{}, objectstore.ErrNotFound
	}
	return objectstore.Object{Body: slices.Clone(e.body), ContentType: e.contentType}, nil
}

// Delete removes the object.
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.DeleteErr != nil {
		return m.DeleteErr
	}
	if _, ok := m.objects[key]; !ok {
		return objectstore.ErrNotFound
	}
	delete(m.objects, key)
	return nil
}

// Keys lists the stored keys in order.
func (m *Memory) Keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := make([]string, 0, len(m.objects))
	for k := range m.objects {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Type returns the content type a key was stored with.
func (m *Memory) Type(key string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.objects[key].contentType
}

// Gets counts the calls of Get.
func (m *Memory) Gets() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.gets
}
