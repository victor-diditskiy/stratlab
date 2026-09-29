package events

import "testing"

// TestAccountEvent_Topic — bus-тип AccountEvent реализует Event.Topic() (t-35, require 17; образец
// PositionEvent). Публикация на шину — опциональна (backlog без потребителей), тип остаётся.
func TestAccountEvent_Topic(t *testing.T) {
	ev := &AccountEvent{AccountID: "acc-1", Equity: "1000", Seq: 1}
	if ev.Topic() != TopicAccountUpdated {
		t.Fatalf("Topic() = %q, want %q", ev.Topic(), TopicAccountUpdated)
	}
	var _ Event = (*AccountEvent)(nil) // компилятор: реализует интерфейс Event
}
