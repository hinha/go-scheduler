package redis

import (
	"context"
	"sync"

	"github.com/hibiken/asynq"
)

type Picker struct {
	ins *asynq.Inspector
	th  Threshold

	// optional: cache agar tidak flip-flop; TTL bisa diterapkan jika perlu
	lastRoute sync.Map // key = scheduleUUID, value = queueName
}

func NewPicker(ins *asynq.Inspector, th Threshold) *Picker {
	return &Picker{ins: ins, th: th}
}

func (p *Picker) PickQueue(ctx context.Context, prefix string, stages int, scheduleUUID string) (string, error) {
	// 1) Baseline: consistent hash (stabil per schedule)
	base := shardByKey(prefix, stages, scheduleUUID)

	// 2) Cek apakah baseline “sehat”
	baseQI, err := p.ins.GetQueueInfo(base)
	if err != nil {
		return base, nil // fallback: tetap base kalau inspector error
	}
	estConc, _ := estimateConcurrency(p.ins, base)
	sBase := scoreQueue(baseQI, estConc, p.th)
	// Jika aman, pakai base saja (menghindari jitter)
	if sBase.scoreValue < 1e9 && baseQI.Pending <= p.th.PendingHigh && baseQI.Latency <= p.th.LatencyHigh && !(estConc > 0 && sBase.util >= p.th.UtilizationHigh) {
		p.lastRoute.Store(scheduleUUID, base)
		return base, nil
	}

	// 3) Power of Two Choices (dua kandidat random) → pilih skor terbaik
	// NB: untuk mengurangi race, Po2C cukup kuat di traffic besar
	var cands []string
	// Pastikan kandidat berbeda dan valid
	for len(cands) < 2 {
		q, err := randShard(prefix, stages)
		if err == nil && q != base && (len(cands) == 0 || q != cands[0]) {
			cands = append(cands, q)
		}
	}
	names := append([]string{base}, cands...) // pertimbangkan base juga

	infos := make(map[string]*asynq.QueueInfo, len(names))
	for _, name := range names {
		if qi, err := p.ins.GetQueueInfo(name); err == nil {
			infos[name] = qi
		}
	}

	best := sBase
	for name, qi := range infos {
		est, _ := estimateConcurrency(p.ins, name)
		s := scoreQueue(qi, est, p.th)
		if s.scoreValue < best.scoreValue {
			best = s
		}
	}

	p.lastRoute.Store(scheduleUUID, best.name)
	return best.name, nil
}
