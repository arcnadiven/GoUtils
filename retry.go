package utils

import (
	"strings"
	"time"

	"github.com/pkg/errors"
)

type Retryer struct {
	// Num: 重试次数
	Num int

	// Interval: 重试间隔
	Interval time.Duration

	// RetryErr: 设置时其余的 error 自动忽视
	RetryErr []error

	// ExcludedErr: 设置时, 若出现的error在其中则被忽视
	ExcludedErr []error

	// 业务逻辑
	Fn func() error
}

func (re *Retryer) Do() error {
	count := re.Num
	var err error
	for {
		if err = re.Fn(); err == nil {
			break
		}
		if len(re.RetryErr) != 0 {
			if !ContainsError(re.ExcludedErr, err) {
				break
			}
		} else {
			if ContainsError(re.ExcludedErr, err) {
				break
			}
		}

		count -= 1
		if count == 0 {
			break
		}
		time.Sleep(re.Interval)
	}
	return err
}

func RetryInterval(num int, interval time.Duration, f func() error) error {
	var err error
	for {
		if err = f(); err == nil {
			break
		}
		num -= 1
		if num == 0 {
			break
		}
		time.Sleep(interval)
	}
	return err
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
