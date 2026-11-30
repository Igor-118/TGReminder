package service

import (
	"sync"
	"testing"
)

func TestStateStore_Race(t *testing.T) {
	store := NewStateStore()

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(tgID int64) {
			defer wg.Done()

			store.Set(tgID, registration{
				Step: stepName,
			})

			_, _ = store.Get(tgID)

			store.Delete(tgID)
		}(int64(i))
	}

	wg.Wait()
}

func TestStateStore_RaceSameUser(t *testing.T) {
	store := NewStateStore()

	tgID := int64(12345)

	store.Set(tgID, registration{
		Age: 0,
	})

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				reg, _ := store.Get(tgID)

				reg.Age++

				store.Set(tgID, reg)
			}
		}()
	}

	wg.Wait()
}
