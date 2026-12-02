package utils

import (
	"time"
)

type Retryer struct {
	// Num: 重试次数
	Num int

	// Interval: 重试间隔
	Interval time.Duration

	// IncludedErr: 设置时, 仅在其中的 error会被重试，其余的 error 自动忽视
	IncludedErr []error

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
		if len(re.IncludedErr) != 0 {
			if !ContainsError(re.IncludedErr, err) {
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
