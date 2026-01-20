package orders

type orderItem struct {
	Product_id int32 `json:"productId"`
	Quantity   int64 `json:"quantity"`
}

type createOrderParams struct {
	Customer_id int32       `json:"customerId"`
	Items       []orderItem `json:"items"`
}
