package wire

type StatsGetResponse struct {
	Users          int `json:"users"`
	Apps           int `json:"apps"`
	Commands       int `json:"commands"`
	EventListeners int `json:"event_listeners"`
	// Flow executions in the last 30 days.
	ExecutionsLastMonth int `json:"executions_last_month"`
	// Users who used the website while logged in within the last 5 minutes.
	Online int `json:"online"`
}
