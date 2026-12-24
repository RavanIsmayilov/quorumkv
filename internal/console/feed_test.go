package console

import "testing"

func TestSlowSubscriberGetsTheNewestMessage(t *testing.T) {
	feed := NewFeed()
	feed.Publish([]byte("one"))
	messages, unsubscribe := feed.Subscribe()
	defer unsubscribe()
	feed.Publish([]byte("two"))
	feed.Publish([]byte("three"))
	if got := string(<-messages); got != "three" {
		t.Fatalf("message = %q, want three", got)
	}
	feed.Publish([]byte("three"))
	select {
	case message := <-messages:
		t.Fatalf("unchanged message %q was sent again", message)
	default:
	}
}
