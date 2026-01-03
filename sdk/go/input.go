package codex

import (
	"errors"
	"strings"
)

type UserInputType string

const (
	UserInputText       UserInputType = "text"
	UserInputLocalImage UserInputType = "local_image"
)

type UserInput struct {
	Type UserInputType
	Text string
	Path string
}

func Text(text string) UserInput {
	return UserInput{Type: UserInputText, Text: text}
}

func LocalImage(path string) UserInput {
	return UserInput{Type: UserInputLocalImage, Path: path}
}

// Input represents either a plain prompt (Text) or structured items (Items).
type Input struct {
	Text  string
	Items []UserInput
}

func TextInput(text string) Input {
	return Input{Text: text}
}

func PartsInput(items ...UserInput) Input {
	return Input{Items: items}
}

func normalizeInput(input Input) (prompt string, images []string, err error) {
	switch {
	case input.Text != "" && len(input.Items) > 0:
		return "", nil, errors.New("input must provide either Text or Items, not both")
	case input.Text != "":
		return input.Text, nil, nil
	case len(input.Items) == 0:
		return "", nil, errors.New("input must not be empty")
	}

	var promptParts []string
	for _, item := range input.Items {
		switch item.Type {
		case UserInputText:
			promptParts = append(promptParts, item.Text)
		case UserInputLocalImage:
			images = append(images, item.Path)
		default:
			return "", nil, errors.New("unknown input type")
		}
	}
	return strings.Join(promptParts, "\n\n"), images, nil
}
