package main

import (
	"math"
	"sort"
)

// Balance splits players into two teams of as-equal-as-possible size and
// minimizes the absolute Elo difference. For up to 24 players it enumerates
// every equal-size partition, so the result is exact; larger lobbies use a
// deterministic greedy fallback to keep request latency bounded.
func Balance(players []Player) (teamA, teamB []Player, diff int) {
	n := len(players)
	if n == 0 {
		return []Player{}, []Player{}, 0
	}
	if n == 1 {
		return []Player{players[0]}, []Player{}, players[0].Elo
	}
	if n > 24 {
		return balanceGreedy(players)
	}

	total := 0
	for _, player := range players {
		total += player.Elo
	}

	sizeA := n / 2
	bestDiff := math.MaxInt
	bestMask := uint64(0)

	var search func(start, chosen, sum int, mask uint64)
	search = func(start, chosen, sum int, mask uint64) {
		if chosen == sizeA {
			candidate := abs(total - 2*sum)
			if candidate < bestDiff {
				bestDiff = candidate
				bestMask = mask
			}
			return
		}
		remainingNeeded := sizeA - chosen
		if n-start < remainingNeeded {
			return
		}
		for index := start; index <= n-remainingNeeded; index++ {
			search(index+1, chosen+1, sum+players[index].Elo, mask|(uint64(1)<<uint(index)))
		}
	}
	search(0, 0, 0, 0)

	teamA = make([]Player, 0, sizeA)
	teamB = make([]Player, 0, n-sizeA)
	for index, player := range players {
		if bestMask&(uint64(1)<<uint(index)) != 0 {
			teamA = append(teamA, player)
		} else {
			teamB = append(teamB, player)
		}
	}
	sortTeams(teamA)
	sortTeams(teamB)
	return teamA, teamB, bestDiff
}

func balanceGreedy(players []Player) (teamA, teamB []Player, diff int) {
	sorted := append([]Player(nil), players...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Elo == sorted[j].Elo {
			return sorted[i].Player < sorted[j].Player
		}
		return sorted[i].Elo > sorted[j].Elo
	})

	sizeA := len(sorted) / 2
	sizeB := len(sorted) - sizeA
	teamA = make([]Player, 0, sizeA)
	teamB = make([]Player, 0, sizeB)
	sumA, sumB := 0, 0

	for _, player := range sorted {
		useA := len(teamA) < sizeA && (len(teamB) >= sizeB || sumA <= sumB)
		if useA {
			teamA = append(teamA, player)
			sumA += player.Elo
		} else {
			teamB = append(teamB, player)
			sumB += player.Elo
		}
	}
	sortTeams(teamA)
	sortTeams(teamB)
	return teamA, teamB, abs(sumA - sumB)
}

func sortTeams(team []Player) {
	sort.SliceStable(team, func(i, j int) bool {
		if team[i].Elo == team[j].Elo {
			return team[i].Player < team[j].Player
		}
		return team[i].Elo > team[j].Elo
	})
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
