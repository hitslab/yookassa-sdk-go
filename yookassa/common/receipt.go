package yoocommon

type Receipt struct {
	// Customer info
	// At least contact data must be specified: for YooKassa receipts, email;
	// for other receipt providers, email or phone.
	Customer *Customer `json:"customer"`

	// Array with the data regarding products or services.
	// Required for receipt creation. YooKassa receipts support up to 80 items;
	// third-party online sales registers support up to 100 items.
	Items []*Item `json:"items"`

	// Indicates whether the payment was made online. Use a pointer to send false explicitly.
	// Default is true; pass false for offline payment at a point of sale or courier handoff.
	Internet *bool `json:"internet,omitempty"`

	// For third-party online cash registers: a required parameter if you use an Atol Online cash register updated to FFD 1.2, or if you have multiple taxation systems; in all other cases, it is not passed.
	// For YooKassa receipts, this field is ignored and should not be passed.
	TaxSystemCode int16 `json:"tax_system_code,omitempty"`

	// Time zone number for the address where you accept payments.
	// Specified only when the receipt contains marked products with gs_1m, short, or fur in items.mark_code_info.
	Timezone int16 `json:"timezone,omitempty"`

	// Industry details of the receipt.
	// Can be provided if you use YooKassa receipts or an online sales register updated to FFD 1.2.
	ReceiptIndustryDetails []IndustryDetails `json:"receipt_industry_details,omitempty"`

	// Operational details of the receipt.
	// Can be provided if you use YooKassa receipts or an online sales register updated to FFD 1.2.
	ReceiptOperationalDetails *OperationalDetails `json:"receipt_operational_details,omitempty"`
}
