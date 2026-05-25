package yoocommon

type IndustryDetails struct {
	// Federal executive authority identifier.
	FederalID string `json:"federal_id,omitempty"`

	// Foundation document date in ISO 8601 format.
	DocumentDate string `json:"document_date,omitempty"`

	// Foundation document number.
	// Maximum length is 32 characters.
	DocumentNumber string `json:"document_number,omitempty"`

	// Industry detail value.
	// Maximum length is 256 characters.
	Value string `json:"value,omitempty"`
}
