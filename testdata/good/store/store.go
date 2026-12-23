// Package store keeps the shop in a file.
//
//strict:io
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type Counter struct {
	mu sync.Mutex
	n  map[string]int
}

func NewCounter() *Counter { return &Counter{n: map[string]int{}} }

func (c *Counter) Add(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n[k]++
}

func Load(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	m := map[string]int{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func Each(words []string) *Counter {
	c := NewCounter()
	var wg sync.WaitGroup
	done := make(chan string, len(words))
	for i, w := range words {
		wg.Go(func() {
			c.Add(w)
			done <- fmt.Sprint(i, w)
		})
	}
	wg.Wait()
	close(done)
	for s := range done {
		c.Add(s)
	}
	return c
}
