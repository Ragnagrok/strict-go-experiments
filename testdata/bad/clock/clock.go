// Package clock reads the clock.
//
//strict:io
package clock

import "time"

func Now() time.Time { return time.Now() }
