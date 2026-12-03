package services

import (
	"regexp"
	"sync"
	"testing"
)

func TestGenerateRoomIDConcurrent(t *testing.T) {
	const total = 2000
	format := regexp.MustCompile(`^\d{12}$`)

	var wg sync.WaitGroup
	ids := make(chan string, total)
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := GenerateRoomID()
			if err != nil {
				t.Error(err)
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)

	seen := map[string]bool{}
	for id := range ids {
		if !format.MatchString(id) {
			t.Fatalf("unexpected room ID format: %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate room ID: %q", id)
		}
		seen[id] = true
	}
}
