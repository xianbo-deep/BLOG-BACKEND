package response

type Event struct {
	Type      string `json:"type"`
	Timestamp int64  `json:"timestamp"`
}

type DashboardStatsEvent struct {
	Type        string `json:"type"`
	Timestamp   int64  `json:"timestamp"`
	PV          int64  `json:"pv"`
	UV          int64  `json:"uv"`
	OnlineCount int64  `json:"online_count"`
}
