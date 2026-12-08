package metrics

import "testing"

func TestRegistryExcludesDatabaseSampledMetrics(t *testing.T) {
	registry := NewRegistry(RegistryOptions{})
	families, err := registry.Gatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}

	retired := map[string]struct{}{
		"zopn_agent_task_queued":                               {},
		"zopn_agent_task_running":                              {},
		"zopn_agent_task_stuck_total":                          {},
		"zopn_business_sampler_query_errors_total":             {},
		"zopn_business_sampler_query_seconds":                  {},
		"zopn_workspace_total":                                 {},
		"zopn_seat_capacity_outbox_pending":                    {},
		"zopn_seat_capacity_outbox_dead_lettered":              {},
		"zopn_seat_capacity_outbox_oldest_pending_age_seconds": {},
		"zopn_channel_media_pending_objects":                   {},
		"zopn_channel_media_tombstoned_objects":                {},
		"zopn_runtime_gc_blocked_observation_failed_total":     {},
		"zopn_runtime_gc_blocked_runtimes":                     {},
		"zopn_runtime_gc_backlog_runtimes":                     {},
	}
	for _, family := range families {
		if _, found := retired[family.GetName()]; found {
			t.Errorf("retired database-sampled metric %q is still registered", family.GetName())
		}
	}
}
