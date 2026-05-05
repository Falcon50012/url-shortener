package model

type DayStat struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type MonthStat struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type UserAgentStat struct {
	UserAgent string `json:"user_agent"`
	Count     int64  `json:"count"`
}

type Analytics struct {
	ShortCode        string          `json:"short_code"`
	OriginalURL      string          `json:"original_url"`
	TotalClicks      int64           `json:"total_clicks"`
	UniqueUserAgents int64           `json:"unique_user_agents"`
	ClicksByDay      []DayStat       `json:"clicks_by_day"`
	ClicksByMonth    []MonthStat     `json:"clicks_by_month"`
	TopUserAgents    []UserAgentStat `json:"top_user_agents"`
}
