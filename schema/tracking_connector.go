// SPDX-FileCopyrightText: Copyright (c) 2026 The llingr-pgx Authors
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"context"
	"database/sql/driver"
	"sync"
)

// trackingConnector records each connection it hands out, so Migrate can return them to the
// pool when golang-migrate fails to initialise
type trackingConnector struct {
	inner driver.Connector

	mutex sync.Mutex
	conns []driver.Conn
}

func (t *trackingConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := t.inner.Connect(ctx)
	if err != nil {
		return nil, err
	}
	t.mutex.Lock()
	t.conns = append(t.conns, conn)
	t.mutex.Unlock()
	return conn, nil
}

func (t *trackingConnector) Driver() driver.Driver {
	return t.inner.Driver()
}

// release closes every connection handed out; closing one twice is harmless
func (t *trackingConnector) release() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	for _, conn := range t.conns {
		_ = conn.Close()
	}
	t.conns = nil
}
