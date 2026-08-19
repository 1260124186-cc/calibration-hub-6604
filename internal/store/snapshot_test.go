package store_test

import (
	"sync"
	"testing"
	"time"

	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

func TestSnapshotConcurrentWithObservationWritesIsRaceFree(t *testing.T) {
	r := store.NewMemoryRepository(calibration.DefaultDevices())
	plan := domain.CalibrationPlan{ID: "p", DeviceID: "sensor-alpha", Operator: "a", TargetMin: 10, TargetMax: 20, Stage: domain.StageSampling, Steps: []domain.PlanStep{{Number: 1, Target: 12, Required: true}, {Number: 2, Target: 18, Required: true}}}
	if err := r.CreatePlan(plan); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = r.SaveObservation(domain.Observation{ID: string(rune('a' + i)), PlanID: "p", Step: (i % 2) + 1, Measured: 12, Target: 12, CapturedBy: "a"})
			r.Snapshot()
			r.ListObservations("p")
		}(i)
	}
	wg.Wait()
}

// TestConcurrentReadsNeverLoseObservations 验证采样写入与快照/计划/观测查询并发时：
// 既无数据竞争，也不会丢失已成功写入的观测，原有观测数据始终可被查询到。
func TestConcurrentReadsNeverLoseObservations(t *testing.T) {
	r := store.NewMemoryRepository(calibration.DefaultDevices())
	plan := domain.CalibrationPlan{ID: "p", DeviceID: "sensor-alpha", Operator: "a", TargetMin: 10, TargetMax: 20, Stage: domain.StageSampling, Steps: []domain.PlanStep{{Number: 1, Target: 12, Required: true}, {Number: 2, Target: 18, Required: true}}}
	if err := r.CreatePlan(plan); err != nil {
		t.Fatal(err)
	}
	// 先固化两条观测作为"原有观测数据"，后续并发期间不得丢失
	preserved := []domain.Observation{
		{ID: "keep-1", PlanID: "p", Step: 1, Measured: 12, Target: 12, Deviation: 0, CapturedBy: "a", CapturedAt: time.Now().UTC()},
		{ID: "keep-2", PlanID: "p", Step: 2, Measured: 18, Target: 18, Deviation: 0, CapturedBy: "a", CapturedAt: time.Now().UTC()},
	}
	for _, observation := range preserved {
		if err := r.SaveObservation(observation); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// 写者：重复写同一步会冲突，预期部分失败，但绝不能影响读路径稳定性
			_ = r.SaveObservation(domain.Observation{ID: "extra", PlanID: "p", Step: 1, Measured: 12, Target: 12, Deviation: 0, CapturedBy: "a", CapturedAt: time.Now().UTC()})
			// 读路径与写并发：快照、计划查询、观测列表
			_ = r.Snapshot()
			if _, err := r.GetPlan("p"); err != nil {
				t.Errorf("unexpected plan read failure: %v", err)
			}
			items := r.ListObservations("p")
			seen := map[int]bool{}
			for _, item := range items {
				seen[item.Step] = true
			}
			// 原有观测的两步必须始终可见，写入并发不能让查询丢数据
			if !seen[1] || !seen[2] {
				t.Errorf("concurrent read lost preserved observation: %+v", items)
			}
			_ = i
		}(i)
	}
	wg.Wait()

	// 并发结束后，原有观测仍然完整保留
	final := r.ListObservations("p")
	if len(final) != len(preserved) {
		t.Fatalf("expected %d preserved observations, got %d", len(preserved), len(final))
	}
}
