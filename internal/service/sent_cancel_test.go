package service

import (
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func cancelUUID(id string) []byte {
	return rankingUUID(id)
}

func TestEncodeRemoveFriendsUsesFriendIDParams(t *testing.T) {
	id := "0002a6cb-2abc-4499-ad7e-3e1b6c74db53"
	body, err := encodeRemoveFriends([]string{id})
	if err != nil {
		t.Fatal(err)
	}
	// params(1) -> friendId(1) -> UUID{high(1), low(2)}
	fields := map[protowire.Number][][]byte{}
	if err := walkFields(body, func(f wireField) error {
		fields[f.number] = f.data
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields[1]; !ok {
		t.Fatal("missing params field")
	}
	inner := map[protowire.Number][][]byte{}
	if err := walkFields(fields[1][0], func(f wireField) error {
		inner[f.number] = f.data
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err := atlasUUID(inner[1][0])
	if err != nil || got != id {
		t.Fatalf("friendId round trip: %q %v", got, err)
	}
	if len(body) != len(bytesField(1, bytesField(1, cancelUUID(id)))) {
		t.Fatal("unexpected request length")
	}
	if _, err := encodeRemoveFriends([]string{"not-a-uuid"}); err == nil {
		t.Fatal("accepted invalid recipient")
	}
}

func TestDecodeRemoveFriendsResponse(t *testing.T) {
	okID := "0002a6cb-2abc-4499-ad7e-3e1b6c74db53"
	badID := "0003a6cb-2abc-4499-ad7e-3e1b6c74db53"
	failure := append(bytesField(1, cancelUUID(badID)), numberField(2, 4)...)
	payload := append(bytesField(1, cancelUUID(okID)), bytesField(2, failure)...)
	payload = append(payload, bytesField(3, []byte("done"))...)
	successes, failures, message, err := decodeRemoveFriendsResponse(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(successes) != 1 || successes[0] != okID || message != "done" {
		t.Fatalf("unexpected decode: %v %q", successes, message)
	}
	if len(failures) != 1 || failures[0]["recipient_id"] != badID || failures[0]["reason"] != uint64(4) {
		t.Fatalf("unexpected failure decode: %v", failures)
	}
	if _, _, _, err := decodeRemoveFriendsResponse([]byte{0x0a, 0x01}); err == nil {
		t.Fatal("accepted truncated response")
	}
}

func TestClassifyCancellationRefusesConfirmedFriends(t *testing.T) {
	self := "0000a6cb-2abc-4499-ad7e-3e1b6c74db53"
	friend := "0001a6cb-2abc-4499-ad7e-3e1b6c74db53"
	pending := "0002a6cb-2abc-4499-ad7e-3e1b6c74db53"
	other := "0003a6cb-2abc-4499-ad7e-3e1b6c74db53"
	confirmed := map[string]bool{friend: true}
	pend := map[string]bool{pending: true}
	targets, err := classifyCancellation([]string{pending, pending}, confirmed, pend, self)
	if err != nil || len(targets) != 1 || targets[0] != pending {
		t.Fatalf("pending dedupe: %v %v", targets, err)
	}
	if _, err := classifyCancellation([]string{friend}, confirmed, pend, self); err == nil {
		t.Fatal("confirmed friend was accepted")
	} else if e, ok := err.(*Error); !ok || e.Code != "friendship_confirmed" {
		t.Fatalf("wrong refusal: %v", err)
	}
	if _, err := classifyCancellation([]string{other}, confirmed, pend, self); err == nil {
		t.Fatal("non-pending recipient was accepted")
	} else if e, ok := err.(*Error); !ok || e.Code != "not_pending_request" {
		t.Fatalf("wrong refusal: %v", err)
	}
	if _, err := classifyCancellation([]string{self}, confirmed, pend, self); err == nil {
		t.Fatal("self was accepted")
	}
	if _, err := classifyCancellation([]string{"bad"}, confirmed, pend, self); err == nil {
		t.Fatal("invalid UUID was accepted")
	}
}
