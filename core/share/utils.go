// Copyright 2025 Alex1997377. All rights reserved.
// Use of this source code is governed by the Apache 2.0
// license that can be found in the LICENSE file.

package share

import (
	
)

// TODO: High: Реализовать ProcessFetchResp с io.Pipe. Изучить server/consumer.go (NATS).
// TODO: Med: Добавить метрики Prometheus. Изучить server/monitor.go.

func ProcessFetchResp(fetch *ShareFetch) (*pb.FetchResp, error) {
	r, w := io.Pipe()
	go func() {
		defer w.Close()
		fetch.Partition.offsets.Range(func(key, value interface{}) bool {
			_, err := w.Write(value.(*types.OffsetMetadata).Data)
			return err == nil
		})
	}()
	return &pb.FetchResp{Reader: r}, nil
}
