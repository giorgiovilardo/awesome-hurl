POST http://localhost:8000/auth
{
    "username": "giorgio",
    "password": "password"
}
HTTP 200
[Captures]
auth_token: jsonpath "$.token"
[Asserts]
jsonpath "$.token" exists
jsonpath "$.token" == "demo-token-123"

POST http://localhost:8000/order
Authorization: Bearer {{auth_token}}
{
    "items": [
        {
            "product_id": "00c9d5b7-d67e-4781-9b30-9f8fa9433d93",
            "quantity": 2
        },
        {
            "product_id": "27154a6b-6771-487e-9355-6f9b9a1bb2e6",
            "quantity": 1
        }
    ]
}
HTTP 201
[Captures]
order_id: jsonpath "$.id"
ordered_at: jsonpath "$.ordered_at"
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.id" matches /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/
jsonpath "$.items" isCollection
jsonpath "$.items" count == 2
jsonpath "$.items[0].product.id" == "00c9d5b7-d67e-4781-9b30-9f8fa9433d93"
jsonpath "$.items[0].quantity" == 2
jsonpath "$.items[0].price.currency" == "EUR"
jsonpath "$.items[0].price.amount" == "20.00"
jsonpath "$.items[1].product.id" == "27154a6b-6771-487e-9355-6f9b9a1bb2e6"
jsonpath "$.items[1].quantity" == 1
jsonpath "$.items[1].price.currency" == "EUR"
jsonpath "$.items[1].price.amount" == "100.00"
jsonpath "$.total_price.currency" == "EUR"
jsonpath "$.total_price.amount" == "120.00"
jsonpath "$.ordered_at" exists
jsonpath "$.ordered_at" matches /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d{3})?Z$/
jsonpath "$.ordered_at" toDate "%+" format "%Y-%m" == "2025-09"
duration < 3000

GET http://localhost:8000/order/{{order_id}}
HTTP 200
[Asserts]
jsonpath "$.id" == "{{order_id}}"
jsonpath "$.ordered_at" == "{{ordered_at}}"
jsonpath "$.items" count == 2
jsonpath "$.total_price.amount" == "120.00"
