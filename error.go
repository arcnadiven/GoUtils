package utils

import (
	"errors"
	"fmt"
	"strings"
)

func JoinError(errs ...error) error {
	strs := []string{}
	for _, err := range errs {
		strs = append(strs, err.Error())
	}
	return fmt.Errorf(strings.Join(strs, " "))
}

func ContainsError(errs []error, err error) bool {
	for _, item := range errs {
		if strings.Contains(err.Error(), item.Error()) {
			return true
		}
	}
	return false
}

func HasError(errs []error, err error) bool {
	if err == nil {
		return false
	}
	for _, item := range errs {
		if errors.Is(err, item) {
			return true
		}
	}
	return false
}
