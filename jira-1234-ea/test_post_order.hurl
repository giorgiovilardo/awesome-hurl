POST http://localhost:8000/order
Authorization: Bearer {{token}}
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
[Asserts]
jsonpath "$.total_price.amount" == "120.00"
