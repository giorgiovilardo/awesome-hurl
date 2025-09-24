GET http://localhost:8000/order/40e6e392-491e-46c1-8176-fe78501d59ce
HTTP 200
[Asserts]
jsonpath "$.id" == "40e6e392-491e-46c1-8176-fe78501d59ce"
jsonpath "$.total_price.amount" == "145.23"
