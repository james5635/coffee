package service

import (
	"fmt"
	"math/big"

	"github.com/james5635/coffee/backend/utils"
)

func multiplyMoney(value Money, quantity int32) (Money, error) {
	result := new(big.Int).Mul(big.NewInt(int64(value)), big.NewInt(int64(quantity)))
	return moneyFromBig(result)
}

func addMoney(values ...Money) (Money, error) {
	result := new(big.Int)
	for _, value := range values {
		result.Add(result, big.NewInt(int64(value)))
	}
	return moneyFromBig(result)
}

func calculateTax(subtotal Money, rate TaxRate) (Money, error) {
	product := new(big.Int).Mul(big.NewInt(int64(subtotal)), big.NewInt(int64(rate)))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(product, big.NewInt(100000), remainder)
	if new(big.Int).Mul(remainder, big.NewInt(2)).Cmp(big.NewInt(100000)) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	return moneyFromBig(quotient)
}

func moneyFromBig(value *big.Int) (Money, error) {
	if !value.IsInt64() {
		return 0, fmt.Errorf("%w: amount exceeds supported range", ErrInvalidInput)
	}
	return Money(value.Int64()), nil
}

// Money and TaxRate are money primitives owned by utils; the aliases keep
// service signatures readable.
type Money = utils.Money

type TaxRate = utils.TaxRate
