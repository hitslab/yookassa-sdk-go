package payment

import (
	"testing"

	yoocommon "github.com/rvinnie/yookassa-sdk-go/yookassa/common"
	yoopayment "github.com/rvinnie/yookassa-sdk-go/yookassa/payment"
)

func TestReceiptAliasBackwardCompatibility(t *testing.T) {
	receipt := &yoopayment.Receipt{
		Customer: &yoocommon.Customer{Email: "user@example.com"},
		Items: []*yoocommon.Item{
			{
				Description: "Service",
				Quantity:    "1",
				Amount:      &yoocommon.Amount{Value: "100.00", Currency: "RUB"},
				VatCode:     1,
			},
		},
	}

	payment := yoopayment.Payment{Receipt: receipt}
	var commonReceipt *yoocommon.Receipt = receipt

	if payment.Receipt != commonReceipt {
		t.Fatal("expected yoopayment.Receipt to be compatible with yoocommon.Receipt")
	}
}
