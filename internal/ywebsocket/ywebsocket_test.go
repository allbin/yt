package ywebsocket

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/allbin/yt/internal/ywebsocket/ywstest"
	y "github.com/skyterra/y-crdt"
)

func dial(t *testing.T, srv *ywstest.Server) (*Conn, context.Context) {
	t.Helper()
	hs := httptest.NewServer(srv)
	t.Cleanup(hs.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	conn, err := Dial(ctx, "ws"+strings.TrimPrefix(hs.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, ctx
}

func serverKeys(srv *ywstest.Server) []string {
	var keys []string
	srv.Do(func(doc *y.Doc) { keys = doc.GetMap("nodes").(*y.YMap).Keys() })
	return keys
}

func TestChangeReachesServer(t *testing.T) {
	srv := ywstest.New()
	conn, ctx := dial(t, srv)
	nodes := conn.Doc.GetMap("nodes").(*y.YMap)

	if err := conn.Change(ctx, func(*y.Doc) { nodes.Set("576-1", "card") }); err != nil {
		t.Fatal(err)
	}
	if got := serverKeys(srv); len(got) != 1 || got[0] != "576-1" {
		t.Fatalf("server has %v after insert, want [576-1]", got)
	}

	// A delete moves no clock; it must still be sent.
	if err := conn.Change(ctx, func(*y.Doc) { nodes.Delete("576-1") }); err != nil {
		t.Fatal(err)
	}
	if got := serverKeys(srv); len(got) != 0 {
		t.Fatalf("server has %v after delete, want none", got)
	}
}

func TestChangeNotStoredIsAnError(t *testing.T) {
	srv := ywstest.New()
	srv.DropUpdates = true
	conn, ctx := dial(t, srv)
	nodes := conn.Doc.GetMap("nodes").(*y.YMap)

	err := conn.Change(ctx, func(*y.Doc) { nodes.Set("576-1", "card") })
	if !errors.Is(err, errNotStored) {
		t.Fatalf("err = %v, want errNotStored", err)
	}
}
