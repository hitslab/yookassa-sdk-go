package yoocommon

type OperationalDetails struct {
	// Operation identifier.
	// Must be between 0 and 255.
	OperationID int `json:"operation_id"`

	// Operation data.
	// Maximum length is 64 characters.
	Value string `json:"value"`

	// Operation creation time in ISO 8601 format.
	// Must be specified in UTC.
	CreatedAt string `json:"created_at"`
}
