package model

import (
	"fmt"
	"time"
)

// UntilLabel renders a positive duration as "8h 40m", "3d 2h" or "12m".
func UntilLabel(d time.Duration) string {
	if d < time.Minute {
		return "now"
	}
	mins := int(d.Minutes())
	days := mins / (60 * 24)
	hours := (mins % (60 * 24)) / 60
	m := mins % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		if m == 0 {
			return fmt.Sprintf("%dh", hours)
		}
		return fmt.Sprintf("%dh %dm", hours, m)
	default:
		return fmt.Sprintf("%dm", m)
	}
}
