package util

import (
	"fmt"
	"time"
)

func DoLog(data string, types string) error {
	now := time.Now()
	log := now.String() + `[` + types + `]: ` + data
	fmt.Println(log)
	return nil
}
