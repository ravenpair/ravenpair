package grpcbridge

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// connEntry holds a single gRPC connection.
type connEntry struct {
	conn   *grpc.ClientConn
	addr   string
}

// Pool manages a pool of gRPC connections to a single agent address.
type Pool struct {
	mu      sync.Mutex
	addr    string
	conns   []*connEntry
	maxSize int
	idx     atomic.Uint64
	timeout time.Duration
}

func NewPool(addr string, maxSize int, timeout time.Duration) *Pool {
	return &Pool{
		addr:    addr,
		maxSize: maxSize,
		timeout: timeout,
	}
}

func (p *Pool) Get(ctx context.Context) (*grpc.ClientConn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.conns) < p.maxSize {
		conn, err := p.dial()
		if err != nil {
			return nil, err
		}
		p.conns = append(p.conns, &connEntry{conn: conn, addr: p.addr})
	}

	if len(p.conns) == 0 {
		return nil, fmt.Errorf("no connections available for %s", p.addr)
	}

	// Round-robin
	idx := int(p.idx.Add(1)) % len(p.conns)
	return p.conns[idx].conn, nil
}

func (p *Pool) dial() (*grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, p.addr, //nolint:staticcheck
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("dialing %s: %w", p.addr, err)
	}
	return conn, nil
}

func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.conns {
		e.conn.Close()
	}
	p.conns = nil
}
