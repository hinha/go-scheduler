package redis

import (
	"crypto/rand"
	"fmt"
	"hash/fnv"
	"math/big"

	"github.com/hibiken/asynq"
)

func shardByKey(prefix string, stages int, key string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	idx := int(h.Sum32()%uint32(stages)) + 1 // 1..stages
	return fmt.Sprintf("%s-%d", prefix, idx)
}

// random shard 1..stages (crypto/rand)
func randShard(prefix string, stages int) (string, error) {
	if stages <= 0 {
		return "", fmt.Errorf("stages must be > 0")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(stages))) // 0..stages-1
	if err != nil {
		return "", fmt.Errorf("rand: %w", err)
	}
	return fmt.Sprintf("%s-%d", prefix, int(n.Int64())+1), nil
}

// ambil info semua shard yg diperlukan
func getQueueInfos(ins *asynq.Inspector, names []string) (map[string]*asynq.QueueInfo, error) {
	out := make(map[string]*asynq.QueueInfo, len(names))
	for _, n := range names {
		qi, err := ins.GetQueueInfo(n)
		if err != nil {
			return nil, err
		}
		out[n] = qi
	}
	return out, nil
}
