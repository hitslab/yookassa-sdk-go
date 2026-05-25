package yoocommon

type Item struct {
	// Name of the product or service. Required for receipt creation.
	Description string `json:"description"`

	// Product quantity. Required for receipt creation.
	// You can set an integer or decimal value; for YooKassa receipts the maximum value is 99999.999.
	Quantity string `json:"quantity"`

	// Price per unit of product. Required for receipt creation.
	Amount *Amount `json:"amount"`

	// VAT rate code. Required for receipt creation.
	VatCode int16 `json:"vat_code"`

	// Measure of the payment subject quantity.
	// Required if you use YooKassa receipts or an online sales register updated to FFD 1.2.
	Measure string `json:"measure,omitempty"`

	// Fractional quantity of a marked product.
	// Required if the product is subject to mandatory marking, measure is piece,
	// and you use YooKassa receipts or an online sales register updated to FFD 1.2.
	MarkQuantity *MarkQuantity `json:"mark_quantity,omitempty"`

	// Payment method indicator (tag in Federal Law 54 — 1214) — reflects the type of payment and the fact of goods transfer.
	// Example: the customer fully pays for the goods and immediately receives them. In this case, the value full_payment (full settlement) must be passed.
	PaymentMode string `json:"payment_mode,omitempty"`

	// Item type indicator (tag in Federal Law 54 — 1212) — specifies what the payment is for, for example, a product or a service.
	PaymentSubject string `json:"payment_subject,omitempty"`

	// Country of origin code. Can be provided for Orange Data and Kit Invest online sales registers.
	CountryOfOriginCode string `json:"country_of_origin_code,omitempty"`

	// Customs declaration number. Can be provided for Orange Data and Kit Invest online sales registers.
	CustomsDeclarationNumber string `json:"customs_declaration_number,omitempty"`

	// Excise amount. Can be provided for Orange Data and Kit Invest online sales registers.
	Excise string `json:"excise,omitempty"`

	// Product code.
	// Required for marked products if your online sales register uses FFD 1.05 or 1.1.
	// Do not pass this field for YooKassa receipts or online sales registers updated to FFD 1.2.
	ProductCode string `json:"product_code,omitempty"`

	// Planned product status.
	// Specified only for products subject to mandatory marking when mark_code_info contains gs_1m, short, or fur.
	PlannedStatus int16 `json:"planned_status,omitempty"`

	// Product mark code.
	// Required for products subject to mandatory marking if you use YooKassa receipts
	// or an online sales register updated to FFD 1.2. At least one nested field must be filled.
	MarkCodeInfo *MarkCodeInfo `json:"mark_code_info,omitempty"`

	// Product mark code processing mode.
	// Required for marked products if you use YooKassa receipts or Atol Online/BusinessRu updated to FFD 1.2.
	// Must be "0".
	MarkMode string `json:"mark_mode,omitempty"`

	// Industry details of the payment subject.
	// Can be provided if you use YooKassa receipts or an online sales register updated to FFD 1.2.
	PaymentSubjectIndustryDetails []IndustryDetails `json:"payment_subject_industry_details,omitempty"`
}
