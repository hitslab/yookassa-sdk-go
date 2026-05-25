package yoocommon

type MarkCodeInfo struct {
	// Product mark code as read by scanner.
	// Required when you use the Orange Data online sales register.
	MarkCodeRaw string `json:"mark_code_raw,omitempty"`

	// Unrecognized product code.
	Unknown string `json:"unknown,omitempty"`

	// Product code in EAN-8 format.
	EAN8 string `json:"ean_8,omitempty"`

	// Product code in EAN-13 format.
	EAN13 string `json:"ean_13,omitempty"`

	// Product code in ITF-14 format.
	ITF14 string `json:"itf_14,omitempty"`

	// Product code in GS1.0 format.
	// Can be provided for Orange Data, aQsi, Kit Invest, and Atol Online.
	GS10 string `json:"gs_10,omitempty"`

	// Product code in GS1.M format.
	GS1M string `json:"gs_1m,omitempty"`

	// Short product mark code.
	Short string `json:"short,omitempty"`

	// Fur product control identification sign.
	Fur string `json:"fur,omitempty"`

	// Product code in EGAIS-2.0 format.
	EGAIS20 string `json:"egais_20,omitempty"`

	// Product code in EGAIS-3.0 format.
	EGAIS30 string `json:"egais_30,omitempty"`
}
