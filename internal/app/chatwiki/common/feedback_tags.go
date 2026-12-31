package common

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxFeedbackTags = 20
const maxFeedbackTagLength = 20

func NormalizeFeedbackTags(raw string) (string, error) {
	tags, err := parseFeedbackTags(raw)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(tags)
	return string(encoded), err
}

func parseFeedbackTags(raw string) ([]string, error) {
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return nil, err
	}
	if tags == nil {
		return nil, errors.New("expected feedback tag array")
	}
	if len(tags) > maxFeedbackTags {
		return nil, errors.New("too many feedback tags")
	}
	seen := make(map[string]struct{}, len(tags))
	for i, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || utf8.RuneCountInString(tag) > maxFeedbackTagLength {
			return nil, errors.New("invalid feedback tag")
		}
		if _, ok := seen[tag]; ok {
			return nil, errors.New("duplicate feedback tag")
		}
		seen[tag] = struct{}{}
		tags[i] = tag
	}
	return tags, nil
}

// SelectedFeedbackTags stores the submitted labels independently of later configuration changes.
func SelectedFeedbackTags(raw, configured string, dislike bool) (string, error) {
	tags, err := parseFeedbackTags(raw)
	if err != nil {
		return "", err
	}
	if len(tags) == 0 {
		return "[]", nil
	}
	if !dislike {
		return "", errors.New("tags require dislike")
	}
	allowed, err := parseFeedbackTags(configured)
	if err != nil {
		return "", err
	}
	for _, tag := range tags {
		if !slices.Contains(allowed, tag) {
			return "", errors.New("unknown feedback tag")
		}
	}
	encoded, err := json.Marshal(tags)
	return string(encoded), err
}
