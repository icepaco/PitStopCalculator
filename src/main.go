package main

import (
	"fmt"
	"sort"
)

func main() {
	parcourt := []int{1, 3, 4, 8, 9, 10, 11, 15}
	nbStop := 3
	fmt.Println(determineMinPathValue(parcourt, nbStop))
}

func determineMinPathValue(stops []int, nbStop int) int {
	sort.Ints(stops)
	permunations := combinations(stops, nbStop)
	minDistance := make(chan int, len(permunations))
	for _, perm := range permunations {
		go func(p []int) {
			minDistance <- calculateMaxDistance(p)
		}(perm)
	}
	finalDistance := <-minDistance
	fmt.Printf("Distance for permutation 0: %d\n", finalDistance)
	for i := 1; i < len(permunations); i++ {
		val := <-minDistance
		fmt.Printf("Distance for permutation %d: %d\n", i, val)
		if val < finalDistance {
			finalDistance = val
		}
	}
	return finalDistance
}

func combinations(iterable []int, r int) [][]int {
	var result [][]int
	n := len(iterable)

	// Cas d'erreur : si on demande plus d'éléments qu'il n'en existe
	if r > n {
		return result
	}

	var backtrack func(start int, current []int)
	backtrack = func(start int, current []int) {
		// Si la combinaison a la taille souhaitée, on l'ajoute au résultat
		if len(current) == r {
			// Attention : il faut copier la slice 'current' car elle est modifiée par la suite
			temp := make([]int, r)
			copy(temp, current)
			result = append(result, temp)
			return
		}

		// On parcourt les éléments restants
		for j := start; j < n; j++ {
			current = append(current, iterable[j])
			backtrack(j+1, current)
			// On retire le dernier élément pour tester la possibilité suivante (backtrack)
			current = current[:len(current)-1]
		}
	}

	backtrack(0, []int{})
	return result
}

func calculateMaxDistance(stops []int) int {
	minDistance := stops[0]
	for i := 1; i < len(stops); i++ {
		distance := stops[i] - stops[i-1]
		if distance > minDistance {
			minDistance = distance
		}
	}
	lastDist := 16 - stops[len(stops)-1]
	if lastDist > minDistance {
		minDistance = lastDist
	}
	return minDistance
}
