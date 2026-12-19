package clients

import (
	"errors"
	"net"
	"syscall"
	"time"
)

var errNoSyscallConn = errors.New("connection has no raw access")

// IdleClosingConn closes itself once unused for maxIdle, as go-redis only drops an idle connection on its next use.
type IdleClosingConn struct {
	net.Conn
	maxIdle time.Duration
	timer   *time.Timer
}

func NewIdleClosingConn(conn net.Conn, maxIdle time.Duration) *IdleClosingConn {
	return &IdleClosingConn{
		Conn:    conn,
		maxIdle: maxIdle,
		timer:   time.AfterFunc(maxIdle, func() { _ = conn.Close() }),
	}
}

func (c *IdleClosingConn) Read(buffer []byte) (int, error) {
	c.timer.Reset(c.maxIdle)
	return c.Conn.Read(buffer)
}

func (c *IdleClosingConn) Write(buffer []byte) (int, error) {
	c.timer.Reset(c.maxIdle)
	return c.Conn.Write(buffer)
}

func (c *IdleClosingConn) Close() error {
	c.timer.Stop()
	return c.Conn.Close()
}

// SyscallConn keeps the health check go-redis runs before it reuses a connection.
func (c *IdleClosingConn) SyscallConn() (syscall.RawConn, error) {
	conn, ok := c.Conn.(syscall.Conn)
	if !ok {
		return nil, errNoSyscallConn
	}
	return conn.SyscallConn()
}
