package biz

import (
	"strings"
	"testing"
)

// Every redis.open in the generated policy must honor cluster mode. On a
// Redis/Valkey Cluster a plain connection fails any write whose key lives on
// another node ("Moved: 2381 10.1.114.1:7001"), silently dropping log events.
func TestRenderRedisClusterMode(t *testing.T) {
	for _, cluster := range []bool{false, true} {
		snap := ConfigSnapshot{
			VMTAs: []*VMTA{{ID: "v1", Name: "v1", ListenerID: "l1", IPAddress: "203.0.113.1", EHLOName: "v1.example.com", Status: VMTAStatusActive}},
			// Enable every Redis-backed feature so all redis.open sites render.
			LogStreamRedisURL:     "redis://10.0.0.1:7000",
			LogStreamRedisCluster: cluster,
			BounceDomain:          "bounce.example.com",
			BounceVerpSecret:      "s3cret-verp-key",
			DMARCReportAddr:       "dmarc@example.com",
		}
		r, err := RenderKumoConfig(snap)
		if err != nil {
			t.Fatalf("cluster=%v render: %v", cluster, err)
		}
		if !r.Valid {
			t.Fatalf("cluster=%v policy failed lint: %v", cluster, r.LintIssues)
		}

		want := "local LOGSTREAM_REDIS_CLUSTER = false\n"
		if cluster {
			want = "local LOGSTREAM_REDIS_CLUSTER = true\n"
		}
		if !strings.Contains(r.Content, want) {
			t.Errorf("cluster=%v: policy missing %q", cluster, strings.TrimSpace(want))
		}

		opens := 0
		for _, line := range strings.Split(r.Content, "\n") {
			if !strings.Contains(line, "redis.open") {
				continue
			}
			opens++
			if !strings.Contains(line, "cluster = LOGSTREAM_REDIS_CLUSTER") {
				t.Errorf("cluster=%v: redis.open without cluster option: %s", cluster, strings.TrimSpace(line))
			}
		}
		if opens < 2 {
			t.Fatalf("cluster=%v: expected several redis.open sites, found %d", cluster, opens)
		}
	}
}
