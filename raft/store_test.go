package raft_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/argyll-systems/timebox"
	"github.com/argyll-systems/timebox/internal/compliance"
	"github.com/argyll-systems/timebox/raft"
)

func TestStore(t *testing.T) {
	compliance.Run(t, compliance.Profile{
		Open: func(
			t *testing.T, cfg timebox.Config, pub timebox.Publisher,
		) (timebox.Backend, *timebox.Store) {
			t.Helper()

			pCfg := testRaftConfig(nodeConfig{
				id:      "node-1",
				addr:    freeAddr(t),
				dataDir: t.TempDir(),
			})
			pCfg.Publisher = pub

			p, err := raft.Open(pCfg)
			if !assert.NoError(t, err) {
				t.FailNow()
			}

			store, err := timebox.NewStore(p, testRaftTimeboxConfig(nodeConfig{
				indexer:    cfg.Indexer,
				trimEvents: cfg.TrimEvents,
			}))
			if !assert.NoError(t, err) {
				t.FailNow()
			}
			t.Cleanup(func() {
				_ = p.Close()
			})
			return p, store
		},
	})
}
