package model

type Row struct {
	Offset    int64  `json:"offset"`
	AccountID string `json:"account_id"`
	Kind      string `json:"kind"`
	Amount    string `json:"amount"`
	Note      string `json:"note"`
}
