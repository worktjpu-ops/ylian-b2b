package entity

// NumberSeq is the golang structure for table number_seq.
type NumberSeq struct {
	Prefix string `json:"prefix" ` // 前缀
	Number uint64 `json:"number" ` // 增长值
}
