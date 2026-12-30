package wire

type PrototypeLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type PrototypeLoginResponse = Empty

type PrototypeLogoutResponse = Empty

type PrototypeGetResponse struct {
	CreditsUsed     int                `json:"credits_used"`
	CreditsPerMonth int                `json:"credits_per_month"`
	Days            []*UsageByDayEntry `json:"days"`
}
