package loadtest

import (
	"sync"
	"testing"
)

func TestKVStoreClientGenerateTxConcurrentRace(t *testing.T) {
	f := NewKVStoreClientFactory()
	cfg := Config{
		ClientFactory: "kvstore",
		Connections:   1,
		Time:          1,
		SendPeriod:    1,
		Rate:          10,
		Count:         10,
		Size:          20,
	}
	client, err := f.NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				tx, err := client.GenerateTx()
				if err != nil {
					t.Errorf("GenerateTx failed: %v", err)
					return
				}
				if len(tx) != cfg.Size {
					t.Errorf("expected tx len %d, got %d", cfg.Size, len(tx))
					return
				}
			}
		}()
	}
	wg.Wait()
}
