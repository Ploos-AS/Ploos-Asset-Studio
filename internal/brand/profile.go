package brand

import (
	"errors"
	"regexp"
	"strings"
)

type Profile struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Audience    string   `json:"audience,omitempty"`
	Languages   []string `json:"languages,omitempty"`
	Tone        string   `json:"tone,omitempty"`
	Colors      []string `json:"colors,omitempty"`
	Typography  []string `json:"typography,omitempty"`
	Archived    bool     `json:"archived"`
}

var identifier = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$")
var color = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func (p Profile) Validate() error {
	if !identifier.MatchString(p.ID) || strings.TrimSpace(p.Name) == "" || len(p.Name) > 256 {
		return errors.New("invalid brand identity")
	}
	for _, value := range []string{p.Description, p.Audience, p.Tone} {
		if len(value) > 4096 {
			return errors.New("brand text too long")
		}
	}
	for _, list := range [][]string{p.Languages, p.Colors, p.Typography} {
		if len(list) > 32 {
			return errors.New("too many profile entries")
		}
		for _, value := range list {
			if strings.TrimSpace(value) == "" || len(value) > 128 {
				return errors.New("invalid profile entry")
			}
		}
	}
	for _, value := range p.Colors {
		if !color.MatchString(value) {
			return errors.New("invalid brand color")
		}
	}
	return nil
}
