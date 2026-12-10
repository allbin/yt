// Package ywebsocket is a client for the y-websocket sync protocol: it holds
// a copy of one Yjs document, kept in step with the server's, and sends local
// changes to it.
//
// Only the sync messages are handled. Awareness (who else is looking) and
// application messages are read and ignored.
package ywebsocket

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"

	"github.com/coder/websocket"
	y "github.com/skyterra/y-crdt"
)

// Message types of the y-websocket protocol.
const (
	msgSync = 0
	msgAuth = 2

	syncStep1  = 0 // a state vector: send me what I am missing
	syncStep2  = 1 // an update answering a step 1
	syncUpdate = 2 // an update made by a peer
)

// Conn is a connection to one document on a y-websocket server.
type Conn struct {
	ws  *websocket.Conn
	Doc *y.Doc
}

// Dial connects to the document at url and returns once the server has sent
// its copy. header is sent with the opening request.
func Dial(ctx context.Context, url string, header http.Header) (*Conn, error) {
	ws, resp, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	ws.SetReadLimit(64 << 20)
	c := &Conn{ws: ws, Doc: y.NewDoc("", false, nil, nil, false)}
	if err := c.send(ctx, syncStep1, y.EncodeStateVector(c.Doc, nil, y.NewUpdateEncoderV1())); err != nil {
		_ = c.Close()
		return nil, err
	}
	if _, err := c.readUntilStep2(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

// Close ends the connection.
func (c *Conn) Close() error {
	return c.ws.Close(websocket.StatusNormalClosure, "")
}

// ReadUntil reads from the server until done reports true of the document,
// checking it first. Changes from other peers are applied as they arrive.
func (c *Conn) ReadUntil(ctx context.Context, done func(*y.Doc) bool) error {
	for !done(c.Doc) {
		if _, _, err := c.readOne(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Change runs change on the document in one transaction, sends what it
// changed to the server and waits until the server has stored it. Nothing is
// sent when change changes nothing.
func (c *Conn) Change(ctx context.Context, change func(doc *y.Doc)) error {
	if err := c.newClientID(); err != nil {
		return err
	}
	before := y.GetStateVector(c.Doc.Store)
	var deleted *y.DeleteSet
	err := safely(func() {
		c.Doc.Transact(func(t *y.Transaction) {
			change(c.Doc)
			deleted = t.DeleteSet
		}, nil)
	})
	if err != nil {
		return fmt.Errorf("change the document: %w", err)
	}
	// An insert moves this client's clock; a delete only marks what it
	// removes, so it shows in the transaction's delete set alone.
	clock := y.GetStateVector(c.Doc.Store)[c.Doc.ClientID]
	if clock == before[c.Doc.ClientID] && len(deleted.Clients) == 0 {
		return nil
	}
	encodedBefore := y.EncodeStateVector(c.Doc, before, y.NewUpdateEncoderV1())
	var update []byte
	if err := safely(func() { update = y.EncodeStateAsUpdate(c.Doc, encodedBefore) }); err != nil {
		return fmt.Errorf("encode the change: %w", err)
	}
	if err := c.send(ctx, syncUpdate, update); err != nil {
		return err
	}
	return c.confirm(ctx, encodedBefore, clock, deleted)
}

// errNotStored is returned when the server's copy lacks a change it was sent.
var errNotStored = errors.New("the server did not store the change; you may lack permission to edit it")

// confirm asks the server what it has from this client since before, and
// checks that it holds every insert up to clock and every delete in
// deleted. The server answers messages in order, so its answer comes after
// it handled the update.
func (c *Conn) confirm(ctx context.Context, before []byte, clock int, deleted *y.DeleteSet) error {
	if err := c.send(ctx, syncStep1, before); err != nil {
		return err
	}
	answer, err := c.readUntilStep2(ctx)
	if err != nil {
		return err
	}
	var to map[y.Number]y.Number
	var stored *y.DeleteSet
	err = safely(func() {
		_, to = y.ParseUpdateMeta(answer)
		stored = deleteSet(answer)
	})
	if err != nil {
		return fmt.Errorf("read the server's answer: %w", err)
	}
	if to[c.Doc.ClientID] < clock {
		return errNotStored
	}
	for client, items := range deleted.Clients {
		for _, item := range items {
			for k := range item.Length {
				id := y.GenID(client, item.Clock+k)
				if !y.IsDeleted(stored, &id) {
					return errNotStored
				}
			}
		}
	}
	return nil
}

// deleteSet reads the delete set at the end of an update, after its structs.
func deleteSet(update []byte) *y.DeleteSet {
	decoder := y.NewUpdateDecoderV1(update)
	structs := y.NewLazyStructReader(decoder, false, false)
	for s := structs.Curr; s != nil; s = structs.Next() {
	}
	ds := y.ReadDeleteSet(decoder)
	y.SortAndMergeDeleteSet(ds)
	return ds
}

// newClientID picks a client id no one has written to the document with:
// Yjs tells changes apart by client id and clock, so reusing another's id
// would make the server drop the change as one it already has.
func (c *Conn) newClientID() error {
	sv := y.GetStateVector(c.Doc.Store)
	for range 100 {
		if _, taken := sv[c.Doc.ClientID]; !taken {
			return nil
		}
		c.Doc.ClientID = y.GenerateNewClientID()
	}
	return errors.New("no free Yjs client id")
}

// readUntilStep2 reads until the server answers a step 1, and returns that
// answer, already applied to the document.
func (c *Conn) readUntilStep2(ctx context.Context) ([]byte, error) {
	for {
		kind, payload, err := c.readOne(ctx)
		if err != nil {
			return nil, err
		}
		if kind == syncStep2 {
			return payload, nil
		}
	}
}

// readOne reads one message and handles it: a step 1 is answered, and an
// update applied. It returns the sync message kind and payload, or -1 for a
// message of another type.
func (c *Conn) readOne(ctx context.Context) (int, []byte, error) {
	typ, data, err := c.ws.Read(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("read: %w", err)
	}
	if typ != websocket.MessageBinary {
		return -1, nil, nil
	}
	r := bytes.NewReader(data)
	msg, err := binary.ReadUvarint(r)
	if err != nil {
		return 0, nil, fmt.Errorf("read message type: %w", err)
	}
	switch msg {
	case msgAuth:
		// y-protocols auth: 0 means permission denied, followed by a reason.
		if denied, err := binary.ReadUvarint(r); err == nil && denied == 0 {
			reason, _ := readBytes(r)
			return 0, nil, fmt.Errorf("permission denied: %s", reason)
		}
		return -1, nil, nil
	case msgSync:
	default:
		return -1, nil, nil
	}
	kind, err := binary.ReadUvarint(r)
	if err != nil {
		return 0, nil, fmt.Errorf("read sync message: %w", err)
	}
	payload, err := readBytes(r)
	if err != nil {
		return 0, nil, fmt.Errorf("read sync message: %w", err)
	}
	switch kind {
	case syncStep1:
		var update []byte
		if err := safely(func() { update = y.EncodeStateAsUpdate(c.Doc, payload) }); err != nil {
			return 0, nil, fmt.Errorf("answer the server: %w", err)
		}
		if err := c.send(ctx, syncStep2, update); err != nil {
			return 0, nil, err
		}
	case syncStep2, syncUpdate:
		if err := safely(func() { y.ApplyUpdate(c.Doc, payload, nil) }); err != nil {
			return 0, nil, fmt.Errorf("apply the server's update: %w", err)
		}
	default:
		return 0, nil, fmt.Errorf("unknown sync message %d", kind)
	}
	return int(kind), payload, nil
}

func (c *Conn) send(ctx context.Context, kind int, payload []byte) error {
	msg := binary.AppendUvarint([]byte{msgSync}, uint64(kind))
	msg = binary.AppendUvarint(msg, uint64(len(payload)))
	msg = append(msg, payload...)
	if err := c.ws.Write(ctx, websocket.MessageBinary, msg); err != nil {
		return fmt.Errorf("send: %w", err)
	}
	return nil
}

func readBytes(r *bytes.Reader) ([]byte, error) {
	n, err := binary.ReadUvarint(r)
	if err != nil {
		return nil, err
	}
	if n > uint64(r.Len()) {
		return nil, fmt.Errorf("message cut short: %d bytes announced, %d left", n, r.Len())
	}
	b := make([]byte, n)
	_, err = r.Read(b)
	return b, err
}

// safely runs f, turning a panic into an error: the Yjs library panics on
// documents it cannot read.
func safely(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	f()
	return nil
}
