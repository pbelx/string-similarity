package main

import (
	"fmt"
	"regexp"
)

func compareTwoStrings(first string, second string) float64 {
	re := regexp.MustCompile(`\s+`)
	first = re.ReplaceAllString(first, "")
	second = re.ReplaceAllString(second, "")

	if first == second {
		return 1
	}
	if len(first) < 2 || len(second) < 2 {
		return 0
	}

	firstBigrams := make(map[string]int)
	for i := 0; i < len(first)-1; i++ {
		bigram := first[i : i+2]
		firstBigrams[bigram]++
	}

	var intersectionSize float64
	for i := 0; i < len(second)-1; i++ {
		bigram := second[i : i+2]
		if count, ok := firstBigrams[bigram]; ok && count > 0 {
			firstBigrams[bigram]--
			intersectionSize++
		}
	}

	return (2.0 * intersectionSize) / float64(len(first)+len(second)-2)
}

type Rating struct {
	Target string
	Rating float64
}

type BestMatch struct {
	Ratings        []Rating
	BestMatch      Rating
	BestMatchIndex int
}

func findBestMatch(mainString string, targetStrings []string) (BestMatch, error) {
	if !areArgsValid(targetStrings) {
		return BestMatch{}, fmt.Errorf("targetStrings slice cannot be empty")
	}

	ratings := make([]Rating, len(targetStrings))
	bestMatchIndex := 0

	for i, currentTargetString := range targetStrings {
		currentRating := compareTwoStrings(mainString, currentTargetString)
		ratings[i] = Rating{Target: currentTargetString, Rating: currentRating}
		if currentRating > ratings[bestMatchIndex].Rating {
			bestMatchIndex = i
		}
	}

	bestMatch := ratings[bestMatchIndex]

	return BestMatch{Ratings: ratings, BestMatch: bestMatch, BestMatchIndex: bestMatchIndex}, nil
}

func areArgsValid(targetStrings []string) bool {
	if len(targetStrings) == 0 {
		return false
	}
	return true
}

func main() {
	fmt.Println(compareTwoStrings("healed", "sealed"))

	targetStrings := []string{"french", "france", "fresco"}
	bestMatch, err := findBestMatch("france", targetStrings)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("%+v\n", bestMatch)
	}
}
