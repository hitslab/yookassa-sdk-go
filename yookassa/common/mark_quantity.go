package yoocommon

type MarkQuantity struct {
	// Number of sold products from one package.
	// Must not be greater than Denominator.
	Numerator int `json:"numerator"`

	// Total number of products in the package.
	Denominator int `json:"denominator"`
}
