package banking

import (
	"regexp"

	"banking-architecture/models"
)

var validIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func ValidID(id string) bool {
	return validIDPattern.MatchString(id)
}

func ValidSender(sender string) bool {
	return sender == "rani" || sender == "sari"
}

func ValidBeneficiary(beneficiary string) bool {
	return beneficiary == "dimas" || beneficiary == "tono"
}

func ApplyDefaults(input *models.Instruction) {
	if input.Sender == "" {
		input.Sender = "rani"
	}
	if input.Beneficiary == "" {
		input.Beneficiary = "dimas"
	}
}

func ValidInstruction(input models.Instruction) bool {
	return ValidID(input.ID) &&
		input.Amount > 0 &&
		input.Amount <= MaxTransferAmount &&
		ValidSender(input.Sender) &&
		ValidBeneficiary(input.Beneficiary)
}

func ValidSettlement(receipt models.Receipt) bool {
	return receipt.Rejection == "" &&
		receipt.Reference == "rail-"+receipt.ID &&
		ValidInstruction(models.Instruction{
			ID:          receipt.ID,
			Amount:      receipt.Amount,
			Sender:      receipt.Sender,
			Beneficiary: receipt.Beneficiary,
		})
}

func ReceiptMatches(receipt models.Receipt, input models.Instruction) bool {
	return receipt.ID == input.ID &&
		receipt.Amount == input.Amount &&
		receipt.Sender == input.Sender &&
		receipt.Beneficiary == input.Beneficiary
}
