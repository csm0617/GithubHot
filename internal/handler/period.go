package handler

func isValidPeriod(period string) bool {
	switch period {
	case "daily", "weekly", "monthly":
		return true
	default:
		return false
	}
}
