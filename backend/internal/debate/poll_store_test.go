package debate

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestVoteRejectsUnknownOption(t *testing.T) {
	server := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	store := &PollStore{rdb: rdb, ctx: context.Background()}

	pollID, err := store.CreatePoll("d1", "p1", "Who wins?", []string{"For", "Against"})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ poll, option string }{
		{pollID, "injected"},
		{pollID, ""},
		{"no-such-poll", "For"},
	} {
		ok, err := store.Vote("d1", tc.poll, tc.option, "spectator")
		if err != nil || ok {
			t.Errorf("Vote(%q, %q) = %v, %v; want rejected", tc.poll, tc.option, ok, err)
		}
	}

	// The rejected attempts must not have used up the spectator's vote
	ok, err := store.Vote("d1", pollID, "For", "spectator")
	if err != nil || !ok {
		t.Fatalf("valid vote = %v, %v; want accepted", ok, err)
	}

	counts, err := rdb.HGetAll(context.Background(), "debate:d1:poll:p1:counts").Result()
	if err != nil {
		t.Fatal(err)
	}
	if len(counts) != 2 || counts["For"] != "1" || counts["Against"] != "0" {
		t.Errorf("counts = %v", counts)
	}
	if server.Exists("debate:d1:poll:no-such-poll:counts") {
		t.Error("voting on an unknown poll created it")
	}
}
