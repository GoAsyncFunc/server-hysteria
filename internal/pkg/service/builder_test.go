package service

import (
	"context"
	"testing"
	"time"

	api "github.com/GoAsyncFunc/uniproxy/pkg"
	"github.com/stretchr/testify/assert"
)

func TestNewBuilder(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		NodeID:             1,
		NodeType:           "hysteria2",
		FetchUsersInterval: time.Minute,
	}
	nodeInfo := &api.NodeInfo{
		Id: 1,
		Hysteria2: &api.Hysteria2Node{
			CommonNode: api.CommonNode{
				ServerPort: 8080,
			},
			UpMbps:   100,
			DownMbps: 100,
		},
	}
	apiClient := &api.Client{} // Mock if possible, but New struct doesn't use methods yet

	builder := New(ctx, config, nodeInfo, apiClient)

	assert.NotNil(t, builder)
	assert.Equal(t, config, builder.config)
	assert.Equal(t, nodeInfo, builder.nodeInfo)
	assert.NotNil(t, builder.ctx)
	assert.NotNil(t, builder.cancel)
	assert.NotNil(t, builder.authenticator)
	assert.NotNil(t, builder.trafficStats)
}
