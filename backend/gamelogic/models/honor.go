package models

type Honor struct {
	HonorLevel int    `json:"honorLevel"` // 1 --> 5
	HonorValue int    `json:"honorValue"` // real honor value
	Title      string `json:"title"`
}
