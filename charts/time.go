package charts

import "time"

func time0(sec float64) time.Time { return time.Unix(int64(sec), 0).UTC() }
