package storage

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestCreateFirstUserConcurrent(t *testing.T) {
	db, err := NewDB(filepath.Join(t.TempDir(), "setup.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var wg sync.WaitGroup
	results := make(chan bool, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ok, err := db.CreateFirstUser(&User{Username: fmt.Sprintf("admin%d", i), Password: "test-hash"})
			if err != nil {
				t.Error(err)
			}
			results <- ok
		}(i)
	}
	wg.Wait()
	close(results)
	count := 0
	for ok := range results {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("created %d administrators, expected one", count)
	}
	has, err := db.HasAnyUser()
	if err != nil || !has {
		t.Fatalf("created user not found: %v", err)
	}
}
