package server

import (
	"testing"
	"time"

	"github.com/scaxe/scaxe-go/pkg/config"
	"github.com/scaxe/scaxe-go/pkg/event"
	"github.com/scaxe/scaxe-go/pkg/player"
	"github.com/scaxe/scaxe-go/pkg/protocol"
)

// TestHandleBatchPacketDispatchesChat verifies that a compressed 0x92 batch
// (as sent by MCPE clients) is decompressed and its inner packets dispatched.
func TestHandleBatchPacketDispatchesChat(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AuthEnabled = false
	srv := NewServer(cfg)

	received := make(chan string, 1)
	event.Register("PlayerChatEvent", func(e event.Event) {
		if chat, ok := e.(*event.PlayerChatEvent); ok {
			select {
			case received <- chat.GetMessage():
			default:
			}
		}
	}, 0, "batch-test")

	p := player.NewPlayer(nil, "127.0.0.1", 19133)

	chat := protocol.NewTextPacket()
	chat.TextType = protocol.TextTypeChat
	chat.SourceName = "Probe"
	chat.Message = "batched-probe"

	payload, err := protocol.CreateBatch([]protocol.DataPacket{chat})
	if err != nil {
		t.Fatalf("create batch: %v", err)
	}

	batch := protocol.NewBatchPacket()
	batch.Payload = payload

	stream := protocol.NewBinaryStream()
	if err := batch.Encode(stream); err != nil {
		t.Fatalf("encode batch: %v", err)
	}
	encoded := stream.Bytes()
	if len(encoded) < 2 || encoded[0] != protocol.IDBatch {
		t.Fatalf("unexpected batch encoding: %v", encoded)
	}

	srv.handleBatchPacket(p, encoded[1:])

	select {
	case msg := <-received:
		if msg != "batched-probe" {
			t.Fatalf("unexpected chat message %q", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("chat event was not dispatched from batch packet")
	}
}
