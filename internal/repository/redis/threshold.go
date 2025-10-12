package redis

import (
	"time"

	"github.com/hibiken/asynq"
)

type Threshold struct {
	PendingHigh int
	LatencyHigh time.Duration
	// UtilizationHigh = active / estConcurrency (0..1), kalau 1 artinya semua worker penuh
	UtilizationHigh float64
}

type queueScore struct {
	name       string
	pending    int
	latency    time.Duration
	util       float64
	estConc    int
	scoreValue float64
}

// Semakin kecil skor semakin baik
func scoreQueue(qi *asynq.QueueInfo, estConc int, th Threshold) queueScore {
	util := 0.0
	if estConc > 0 {
		util = float64(qi.Active) / float64(estConc)
		if util > 1 {
			util = 1
		}
	}

	// Skor linear + penalti step di atas threshold
	// tuning bebas: bobot pending 1, latency per detik 0.05, util 2.0
	v := float64(qi.Pending) +
		0.05*qi.Latency.Seconds() +
		2.0*util

	// Penalti keras jika melewati threshold
	if qi.Pending > th.PendingHigh {
		v += 500
	}
	if qi.Latency > th.LatencyHigh {
		v += 300
	}
	if util >= th.UtilizationHigh && estConc > 0 {
		v += 400
	}
	return queueScore{
		name:       qi.Queue,
		pending:    qi.Pending,
		latency:    qi.Latency,
		util:       util,
		estConc:    estConc,
		scoreValue: v,
	}
}

func estimateConcurrency(ins *asynq.Inspector, q string) (int, error) {
	servers, err := ins.Servers()
	if err != nil {
		return 0, err
	}
	sum := 0
	for _, s := range servers {
		for name, _ := range s.Queues {
			if name == q {
				sum += s.Concurrency
				break
			}
		}
	}
	return sum, nil
}
