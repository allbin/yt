// Package ywstest is a y-websocket server for tests: it holds one Yjs
// document and syncs it with every client, as the YouTrack whiteboard
// server does.
package ywstest

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	y "github.com/skyterra/y-crdt"
)

// Server serves one document. Set DropUpdates to have it read updates
// without storing them, as a server refusing an edit does.
type Server struct {
	mu          sync.Mutex
	doc         *y.Doc
	DropUpdates bool
}

// New returns a server whose document the server has already built:
// "isInitialized" holds true.
func New() *Server {
	doc := y.NewDoc("", false, nil, nil, false)
	doc.GetArray("isInitialized").Push([]any{true})
	return &Server{doc: doc}
}

// Do runs f on the document, between clients' messages.
func (s *Server) Do(f func(doc *y.Doc)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s.doc)
}

// ServeHTTP accepts a WebSocket and syncs the document over it until the
// client goes away.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = ws.CloseNow() }()
	ctx := r.Context()
	// Like y-websocket, the server opens with its own step 1.
	s.mu.Lock()
	sv := y.EncodeStateVector(s.doc, nil, y.NewUpdateEncoderV1())
	s.mu.Unlock()
	if ws.Write(ctx, websocket.MessageBinary, message(0, sv)) != nil {
		return
	}
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		r := bytes.NewReader(data)
		if msg, err := binary.ReadUvarint(r); err != nil || msg != 0 {
			continue
		}
		kind, err := binary.ReadUvarint(r)
		if err != nil {
			return
		}
		n, err := binary.ReadUvarint(r)
		if err != nil {
			return
		}
		payload := make([]byte, n)
		if _, err := r.Read(payload); err != nil && n > 0 {
			return
		}
		var reply []byte
		s.Do(func(doc *y.Doc) {
			switch {
			case kind == 0:
				reply = message(1, y.EncodeStateAsUpdate(doc, payload))
			case !s.DropUpdates:
				y.ApplyUpdate(doc, payload, nil)
			}
		})
		if reply != nil && ws.Write(ctx, websocket.MessageBinary, reply) != nil {
			return
		}
	}
}

func message(kind int, payload []byte) []byte {
	msg := binary.AppendUvarint([]byte{0}, uint64(kind))
	msg = binary.AppendUvarint(msg, uint64(len(payload)))
	return append(msg, payload...)
}
