package store_test

import (
	"sync"
	"testing"
	"calibration-hub/internal/calibration"
	"calibration-hub/internal/domain"
	"calibration-hub/internal/store"
)

func TestSnapshotConcurrentWithObservationWritesIsRaceFree(t *testing.T) {
	r := store.NewMemoryRepository(calibration.DefaultDevices())
	plan := domain.CalibrationPlan{ID:"p", DeviceID:"sensor-alpha", Operator:"a", TargetMin:10, TargetMax:20, Stage:domain.StageSampling, Steps:[]domain.PlanStep{{Number:1,Target:12,Required:true},{Number:2,Target:18,Required:true}}}
	if err:=r.CreatePlan(plan); err!=nil { t.Fatal(err) }
	var wg sync.WaitGroup
	for i:=0;i<20;i++ { wg.Add(1); go func(i int){ defer wg.Done(); _ = r.SaveObservation(domain.Observation{ID: string(rune('a'+i)), PlanID:"p", Step:(i%2)+1, Measured:12, Target:12, CapturedBy:"a"}); r.Snapshot(); r.ListObservations("p") }(i) }
	wg.Wait()
}
