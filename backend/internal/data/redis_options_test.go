package data

import (
	"reflect"
	"testing"

	"github.com/menta2k/iris/backend/internal/conf"
)

func TestUniversalOptions(t *testing.T) {
	tests := []struct {
		name        string
		in          conf.Redis
		wantAddrs   []string
		wantCluster bool
		wantErr     bool
	}{
		{name: "single node (default)", in: conf.Redis{Addr: "localhost:6379"}, wantAddrs: []string{"localhost:6379"}},
		{name: "single node keeps db", in: conf.Redis{Addr: "localhost:6379", DB: 2}, wantAddrs: []string{"localhost:6379"}},
		{name: "cluster one seed", in: conf.Redis{Addr: "127.0.0.1:7000", Cluster: true}, wantAddrs: []string{"127.0.0.1:7000"}, wantCluster: true},
		{name: "cluster several seeds", in: conf.Redis{Addr: " 10.0.0.1:7000, 10.0.0.2:7000 ,", Cluster: true}, wantAddrs: []string{"10.0.0.1:7000", "10.0.0.2:7000"}, wantCluster: true},
		{name: "several seeds need cluster", in: conf.Redis{Addr: "a:1,b:2"}, wantErr: true},
		{name: "cluster rejects db", in: conf.Redis{Addr: "a:1", Cluster: true, DB: 1}, wantErr: true},
		{name: "empty addr", in: conf.Redis{Addr: " , "}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := universalOptions(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got.Addrs, tt.wantAddrs) {
				t.Errorf("Addrs = %q, want %q", got.Addrs, tt.wantAddrs)
			}
			if got.IsClusterMode != tt.wantCluster {
				t.Errorf("IsClusterMode = %v, want %v", got.IsClusterMode, tt.wantCluster)
			}
			if got.DB != tt.in.DB {
				t.Errorf("DB = %d, want %d", got.DB, tt.in.DB)
			}
		})
	}
}
