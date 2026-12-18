package agent

import (
	"happyrelay/pkg/protocol"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestBillingForwardingCountsBothDirections(t *testing.T) {
	target, _ := net.Listen("tcp4", "127.0.0.1:0")
	defer target.Close()
	go func() {
		c, e := target.Accept()
		if e == nil {
			defer c.Close()
			io.Copy(c, c)
		}
	}()
	spare, _ := net.Listen("tcp4", "127.0.0.1:0")
	port := spare.Addr().(*net.TCPAddr).Port
	spare.Close()
	pm := NewPortManager()
	pm.directDial = (&net.Dialer{}).DialContext
	defer pm.CloseAll()
	result := pm.SyncRules([]protocol.RuleItem{{ID: 1, ListenPort: port, Protocol: "tcp", TargetHost: "127.0.0.1", TargetPort: target.Addr().(*net.TCPAddr).Port}})
	if result[0].State != "running" {
		t.Fatal(result)
	}
	c, e := net.Dial("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if e != nil {
		t.Fatal(e)
	}
	c.SetDeadline(time.Now().Add(time.Second))
	c.Write([]byte("business"))
	data := make([]byte, 8)
	_, e = io.ReadFull(c, data)
	c.Close()
	pm.CloseAll()
	if e != nil || string(data) != "business" {
		t.Fatal(e, string(data))
	}
	if reports := pm.CollectTrafficReports(); len(reports) != 1 || reports[0].RuleID != 1 || reports[0].Bytes != 16 {
		t.Fatal("forwarded business bytes were not counted in both directions", reports)
	}
}
