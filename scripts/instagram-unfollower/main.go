package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

type FollowerData struct {
	Href      string `json:"href"`
	Value     string `json:"value"`
	Timestamp int    `json:"timestamp"`
}

type Follower struct {
	Title          string         `json:"title"`
	MediaListData  []string       `json:"media_list_data"`
	StringListData []FollowerData `json:"string_list_data"`
}

type FollowingData struct {
	Href      string `json:"href"`
	Timestamp int    `json:"timestamp"`
}

type FollowingAccounts struct {
	Title          string          `json:"title"`
	StringListData []FollowingData `json:"string_list_data"`
}
type Following struct {
	RelationshipFollowing []FollowingAccounts `json:"relationships_following"`
}

func loadFollowing(path string) (Following, error) {
	var accounts Following

	f, err := os.Open(path)
	if err != nil {
		return Following{}, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	byteValue, err := io.ReadAll(f)
	if err != nil {
		return Following{}, fmt.Errorf("reading file: %w", err)
	}

	err = json.Unmarshal(byteValue, &accounts)
	if err != nil {
		return Following{}, fmt.Errorf("unmarshalling json: %w", err)
	}

	return accounts, nil
}

func loadFollowers(path string) ([]Follower, error) {
	var accounts []Follower

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	byteValue, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	err = json.Unmarshal(byteValue, &accounts)
	if err != nil {
		return nil, fmt.Errorf("unmarshalling JSON: %w", err)
	}

	return accounts, nil
}

func extractFollowers(followers []Follower) []string {
	var res []string

	for _, followerData := range followers {
		username := followerData.StringListData[0].Value
		res = append(res, username)
	}

	return res
}

func extractFollowing(following Following) []string {
	var res []string

	accountsData := following.RelationshipFollowing
	for _, followingAccount := range accountsData {
		res = append(res, followingAccount.Title)
	}

	return res
}

// Make a map of accounts that follow me
// Loop through the accounts I follow, if they're not in the map,
// they dont follow back

func makeMap(followers []string) map[string]int {
	followerMap := make(map[string]int)

	for _, follower := range followers {
		followerMap[follower] = 0
	}

	return followerMap
}

func findNonFollowers(followerMap map[string]int, following []string) []string {
	var res []string

	for _, account := range following {
		_, ok := followerMap[account]

		if !ok {
			res = append(res, account)
		}
	}

	return res
}

func updateFile(nonFollowers []string) error {
	f, err := os.Create("./data/non_followers.txt")
	if err != nil {
		return fmt.Errorf("creating file: %v", err)
	}
	defer f.Close()

	for _, nonFollower := range nonFollowers {
		if _, err := fmt.Fprintln(f, nonFollower); err != nil {
			return fmt.Errorf("writing to file: %w", err)
		}
	}

	return nil
}

func main() {
	// Get Followers
	followersData, err := loadFollowers("./data/followers_1.json")
	if err != nil {
		fmt.Printf("%v\n", err)
		log.Fatal("Unable to load followers\n")
	}

	followers := extractFollowers(followersData)

	// Get Following
	followingData, err := loadFollowing("./data/following.json")
	if err != nil {
		fmt.Printf("%v\n", err)
		log.Fatal("Unable to load following\n")
	}

	following := extractFollowing(followingData)

	// Compare Followers and Following
	followerMap := makeMap(followers)
	nonFollowers := findNonFollowers(followerMap, following)

	// Write non followers file
	err = updateFile(nonFollowers)
	if err != nil {
		fmt.Printf("%v\n", err)
		log.Fatal("Error loading non followers file")
	}

	fmt.Printf("Successfully written %v non followers", len(nonFollowers))
}
