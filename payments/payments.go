package payments

type PaymentMethod interface {
	Pay(usd int) int
	Cancel(id int)
}

type PaymentModule struct{

	paymentsInfo map[int]PaymentInfo

	paymentMethod PaymentMethod
}

func NewPaymentModule(paymentMethod PaymentMethod) *PaymentModule {
	return &PaymentModule{
		paymentsInfo: make(map[int]PaymentInfo),
		paymentMethod: paymentMethod,
	}
}

// Метод Pay(
// Принимает:
// 1. Описание проводимой оплаты
// 2. Сумма оплаты
// Возвращает:
// 1. ID проведенной информации
// 2.
func (p *PaymentModule) Pay(description string, usd int) int {
	id := p.paymentMethod.Pay(usd)

	info := PaymentInfo{
		Description: description,
		Usd:		 usd,
		Cancelled: 	 false,
	}


	p.paymentsInfo[id] = info

	return id
}

// Метод Cancel()
// Принимает:
// - ID операции
// Возвращает:
// - Ничего не возвращает
func (p *PaymentModule) Cancel(id int) {
	
	info, ok := p.paymentsInfo[id]
	if !ok {
		return
	}

	p.paymentMethod.Cancel(id)

	info.Cancelled = true
	p.paymentsInfo[id] = info


}

// Метод Info()
// Принимает:
// - ID операции
// Возвращает:
// - Информацию о проведённой операции
func (p *PaymentModule) Info(id int) PaymentInfo {
	info, ok := p.paymentsInfo[id]

	if !ok {
		return PaymentInfo{}
	}
	return info
}

// Метод AllInfo()
// Принимает:
// - Ничего не принимает
// Возвращает:
// - Информацию о всех проведённых операциях
func (p *PaymentModule) AllInfo() map[int]PaymentInfo {
	tempMap := make(map[int]PaymentInfo, len(p.paymentsInfo))

	for k, v := range p.paymentsInfo {
		tempMap[k] = v
	}

	return tempMap

}