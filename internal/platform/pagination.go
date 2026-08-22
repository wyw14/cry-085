package platform

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
)

var ErrPageToken = errors.New("page token is invalid")

type PageRequest struct {
	Offset int
	Limit  int
	Order  string
}

func ParsePage(offsetText, limitText, order string, max int) (PageRequest, error) {
	offset := 0
	limit := 20
	var err error
	if strings.TrimSpace(offsetText) != "" {
		offset, err = strconv.Atoi(offsetText)
		if err != nil || offset < 0 {
			return PageRequest{}, ErrPageToken
		}
	}
	if strings.TrimSpace(limitText) != "" {
		limit, err = strconv.Atoi(limitText)
		if err != nil || limit < 1 {
			return PageRequest{}, ErrPageToken
		}
	}
	if max > 0 && limit > max {
		limit = max
	}
	if order != "name" && order != "name_desc" {
		return PageRequest{}, ErrPageToken
	}
	return PageRequest{Offset: offset, Limit: limit, Order: order}, nil
}

func EncodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func DecodeCursor(token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, ErrPageToken
	}
	offset, err := strconv.Atoi(string(data))
	if err != nil || offset < 0 {
		return 0, ErrPageToken
	}
	return offset, nil
}
