package common

import (
	"encoding/json"
	"reflect"
	"testing"

	yoocommon "github.com/rvinnie/yookassa-sdk-go/yookassa/common"
)

func TestReceipt(t *testing.T) {
	internetFalse := false
	internetTrue := true

	tests := []struct {
		name     string
		receipt  yoocommon.Receipt
		expected map[string]interface{}
	}{
		{
			name: "all fields",
			receipt: yoocommon.Receipt{
				Customer: &yoocommon.Customer{
					Phone:    "79000000000",
					Email:    "user@example.com",
					FullName: "Ivanov Ivan Ivanovich",
					INN:      "6321341814",
				},
				Items: []*yoocommon.Item{
					{
						Description:              "Marked item",
						Quantity:                 "1.000",
						Amount:                   &yoocommon.Amount{Value: "500.00", Currency: "RUB"},
						VatCode:                  11,
						Measure:                  "piece",
						MarkQuantity:             &yoocommon.MarkQuantity{Numerator: 1, Denominator: 100},
						PaymentMode:              "full_prepayment",
						PaymentSubject:           "marked",
						CountryOfOriginCode:      "RU",
						CustomsDeclarationNumber: "10714040/140917/0090376",
						Excise:                   "20.00",
						ProductCode:              "00 00 00 01",
						PlannedStatus:            1,
						MarkCodeInfo: &yoocommon.MarkCodeInfo{
							MarkCodeRaw: "010460406000590021N4N57RTCBUZTQ",
							Unknown:     "unknown-code",
							EAN8:        "12345670",
							EAN13:       "1234567890128",
							ITF14:       "12345678901231",
							GS10:        "gs10-code",
							GS1M:        "DFGwNDY0",
							Short:       "short-code",
							Fur:         "12345678901234567890",
							EGAIS20:     "123456789012345678901234567890123",
							EGAIS30:     "12345678901234",
						},
						MarkMode: "0",
						PaymentSubjectIndustryDetails: []yoocommon.IndustryDetails{
							{
								FederalID:      "001",
								DocumentDate:   "2020-11-18",
								DocumentNumber: "123",
								Value:          "123/43",
							},
						},
					},
				},
				Internet:      &internetFalse,
				TaxSystemCode: 1,
				Timezone:      3,
				ReceiptIndustryDetails: []yoocommon.IndustryDetails{
					{
						FederalID:      "002",
						DocumentDate:   "2020-11-19",
						DocumentNumber: "456",
						Value:          "456/78",
					},
				},
				ReceiptOperationalDetails: &yoocommon.OperationalDetails{
					OperationID: 7,
					Value:       "operation-value",
					CreatedAt:   "2020-07-03T11:52:31.827Z",
				},
			},
			expected: map[string]interface{}{
				"customer": map[string]interface{}{
					"phone":     "79000000000",
					"email":     "user@example.com",
					"full_name": "Ivanov Ivan Ivanovich",
					"inn":       "6321341814",
				},
				"items": []interface{}{
					map[string]interface{}{
						"description": "Marked item",
						"quantity":    "1.000",
						"amount": map[string]interface{}{
							"value":    "500.00",
							"currency": "RUB",
						},
						"vat_code":                   float64(11),
						"measure":                    "piece",
						"mark_quantity":              map[string]interface{}{"numerator": float64(1), "denominator": float64(100)},
						"payment_mode":               "full_prepayment",
						"payment_subject":            "marked",
						"country_of_origin_code":     "RU",
						"customs_declaration_number": "10714040/140917/0090376",
						"excise":                     "20.00",
						"product_code":               "00 00 00 01",
						"planned_status":             float64(1),
						"mark_code_info": map[string]interface{}{
							"mark_code_raw": "010460406000590021N4N57RTCBUZTQ",
							"unknown":       "unknown-code",
							"ean_8":         "12345670",
							"ean_13":        "1234567890128",
							"itf_14":        "12345678901231",
							"gs_10":         "gs10-code",
							"gs_1m":         "DFGwNDY0",
							"short":         "short-code",
							"fur":           "12345678901234567890",
							"egais_20":      "123456789012345678901234567890123",
							"egais_30":      "12345678901234",
						},
						"mark_mode": "0",
						"payment_subject_industry_details": []interface{}{
							map[string]interface{}{
								"federal_id":      "001",
								"document_date":   "2020-11-18",
								"document_number": "123",
								"value":           "123/43",
							},
						},
					},
				},
				"internet":        false,
				"tax_system_code": float64(1),
				"timezone":        float64(3),
				"receipt_industry_details": []interface{}{
					map[string]interface{}{
						"federal_id":      "002",
						"document_date":   "2020-11-19",
						"document_number": "456",
						"value":           "456/78",
					},
				},
				"receipt_operational_details": map[string]interface{}{
					"operation_id": float64(7),
					"value":        "operation-value",
					"created_at":   "2020-07-03T11:52:31.827Z",
				},
			},
		},
		{
			name: "minimal item omits extended fields",
			receipt: yoocommon.Receipt{
				Items: []*yoocommon.Item{
					{
						Description: "Service",
						Quantity:    "1",
						Amount:      &yoocommon.Amount{Value: "100.00", Currency: "RUB"},
						VatCode:     1,
					},
				},
			},
			expected: map[string]interface{}{
				"customer": interface{}(nil),
				"items": []interface{}{
					map[string]interface{}{
						"description": "Service",
						"quantity":    "1",
						"amount": map[string]interface{}{
							"value":    "100.00",
							"currency": "RUB",
						},
						"vat_code": float64(1),
					},
				},
			},
		},
		{
			name: "internet false is serialized",
			receipt: yoocommon.Receipt{
				Items:    []*yoocommon.Item{},
				Internet: &internetFalse,
			},
			expected: map[string]interface{}{
				"customer": interface{}(nil),
				"items":    []interface{}{},
				"internet": false,
			},
		},
		{
			name: "internet true is serialized",
			receipt: yoocommon.Receipt{
				Items:    []*yoocommon.Item{},
				Internet: &internetTrue,
			},
			expected: map[string]interface{}{
				"customer": interface{}(nil),
				"items":    []interface{}{},
				"internet": true,
			},
		},
		{
			name: "internet nil is omitted",
			receipt: yoocommon.Receipt{
				Items: []*yoocommon.Item{},
			},
			expected: map[string]interface{}{
				"customer": interface{}(nil),
				"items":    []interface{}{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonReceipt, err := json.Marshal(tt.receipt)
			if err != nil {
				t.Fatal("Error in marshalling Receipt object")
			}

			var got map[string]interface{}
			err = json.Unmarshal(jsonReceipt, &got)
			if err != nil {
				t.Fatal("Error in unmarshalling Receipt object")
			}

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Got and expected Receipt object are not equal")
			}
		})
	}
}
