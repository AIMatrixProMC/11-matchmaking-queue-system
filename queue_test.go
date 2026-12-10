package main

import "testing"

func TestBalanceMinimalDiff(t *testing.T) {
	players := []Player{
		{Player: "alpha", Elo: 1000},
		{Player: "bravo", Elo: 1010},
		{Player: "charlie", Elo: 2000},
		{Player: "delta", Elo: 2010},
	}

	teamA, teamB, diff := Balance(players)
	if len(teamA) != 2 || len(teamB) != 2 {
		t.Fatalf("expected 2v2, got %d and %d", len(teamA), len(teamB))
	}
	if diff != 0 {
		t.Fatalf("expected an exact balance, got diff %d", diff)
	}
	if sum(teamA)-sum(teamB) != 0 {
		t.Fatalf("team sums do not match: %d vs %d", sum(teamA), sum(teamB))
	}
}

func TestBalanceOddLobby(t *testing.T) {
	players := []Player{
		{Player: "a", Elo: 900},
		{Player: "b", Elo: 1200},
		{Player: "c", Elo: 1500},
		{Player: "d", Elo: 1700},
		{Player: "e", Elo: 2100},
	}

	teamA, teamB, diff := Balance(players)
	if len(teamA) != 2 || len(teamB) != 3 {
		t.Fatalf("expected 2v3, got %d and %d", len(teamA), len(teamB))
	}
	if diff < 0 {
		t.Fatalf("diff must not be negative")
	}
	if len(teamA)+len(teamB) != len(players) {
		t.Fatalf("players were lost during balancing")
	}
}

func TestQueueRejectsDuplicatePlayer(t *testing.T) {
	queue := NewQueue()
	if _, added := queue.Join(Player{Player: "alpha", Elo: 1000}); !added {
		t.Fatal("first join should succeed")
	}
	if _, added := queue.Join(Player{Player: "alpha", Elo: 1100}); added {
		t.Fatal("duplicate join should be rejected")
	}
	if queue.Len() != 1 {
		t.Fatalf("expected queue size 1, got %d", queue.Len())
	}
}

func TestMatchRequiresTwoPlayers(t *testing.T) {
	queue := NewQueue()
	queue.Join(Player{Player: "solo", Elo: 1000})
	if got := queue.Match(10); got != nil {
		t.Fatalf("expected no match with one player, got %v", got)
	}
	if queue.Len() != 1 {
		t.Fatalf("a failed match must not drain the queue")
	}
}

func TestMatchRemovesPlayers(t *testing.T) {
	queue := NewQueue()
	queue.Join(Player{Player: "a", Elo: 1000})
	queue.Join(Player{Player: "b", Elo: 1000})
	queue.Join(Player{Player: "c", Elo: 1000})

	matched := queue.Match(2)
	if len(matched) != 2 {
		t.Fatalf("expected 2 matched players, got %d", len(matched))
	}
	if queue.Len() != 1 {
		t.Fatalf("expected 1 remaining player, got %d", queue.Len())
	}
}

func sum(players []Player) int {
	total := 0
	for _, player := range players {
		total += player.Elo
	}
	return total
}
