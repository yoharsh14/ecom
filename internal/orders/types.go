package orders

type orderItem struct {
	ProductId int32 `json:"productId"`
	Quantity  int64 `json:"quantity"`
}

type createOrderParams struct {
	CustomerID int32       `json:"customerId"`
	Items      []orderItem `json:"items"`
}
