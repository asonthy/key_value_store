package main

import (
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
)

var kvs = NewKeyValueStore()

// KeyValueStore represents a simple in-memory key-value store.
type KeyValueStore struct {
	store map[string]string
	mu    sync.RWMutex
}

// NewKeyValueStore initializes and returns a new KeyValueStore.
func NewKeyValueStore() *KeyValueStore {
	return &KeyValueStore{
		store: make(map[string]string),
	}
}

// Set adds or updates a key-value pair in the store.
func (kvs *KeyValueStore) Set(key, value string) error {
	kvs.mu.Lock()
	defer kvs.mu.Unlock()
	kvs.store[key] = value
	return nil
}

// Get retrieves the value for a given key.
// Returns an error if the key does not exist.
func (kvs *KeyValueStore) Get(key string) (string, error) {
	kvs.mu.RLock()
	defer kvs.mu.RUnlock()
	value, exists := kvs.store[key]
	if !exists {
		return "", errors.New("key not found")
	}
	return value, nil
}

// Delete removes a key-value pair from the store.
// Returns an error if the key does not exist.
func (kvs *KeyValueStore) Delete(key string) error {
	kvs.mu.Lock()
	defer kvs.mu.Unlock()
	if _, exists := kvs.store[key]; !exists {
		return errors.New("key not found")
	}
	delete(kvs.store, key)
	return nil
}

// Keys returns a slice of all keys in the store.
func (kvs *KeyValueStore) Keys() []string {
	kvs.mu.RLock()
	defer kvs.mu.RUnlock()
	keys := make([]string, 0, len(kvs.store))
	for key := range kvs.store {
		keys = append(keys, key)
	}
	return keys
}

func helloMuxHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, Mux!"))
}
func keyValuePutHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]
	value, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusInternalServerError)
		return
	}
	err = kvs.Set(key, string(value))
	if err != nil {
		http.Error(w, "Failed to set key-value", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
func keyValueGetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]
	value, err := kvs.Get(key)
	if err != nil {
		http.Error(w, "Key not found", http.StatusNotFound)
		return
	}
	w.Write([]byte(value))
}
