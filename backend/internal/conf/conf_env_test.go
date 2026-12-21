package conf

import "testing"

func TestApplyEnvRedisCluster(t *testing.T) {
	tests := []struct {
		env  string
		init bool
		want bool
	}{
		{"true", false, true},
		{"1", false, true},
		{"false", true, false},
		{"", true, true},        // unset keeps the YAML value
		{"garbage", true, true}, // unparsable keeps the YAML value
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			t.Setenv("IRIS_REDIS_CLUSTER", tt.env)
			c := &Config{}
			c.Data.Redis.Cluster = tt.init
			c.applyEnv()
			if c.Data.Redis.Cluster != tt.want {
				t.Errorf("IRIS_REDIS_CLUSTER=%q: Cluster = %v, want %v", tt.env, c.Data.Redis.Cluster, tt.want)
			}
		})
	}
}
