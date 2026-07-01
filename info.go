// 最好小写,不带下划线,见名知意
package logprint

import (
	"fmt"
	"time"
)

func Info(meg interface{}) {
	t := time.Now()
	fmt.Printf("[info]  %s: %s \n", t.Format("2006-01-02 15:04:05"), meg)
}
