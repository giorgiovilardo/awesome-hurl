POST http://localhost:8000/product
authorization: Bearer {{token}}
{
    "name": "A product",
    "price": {
        "currency": "EUR",
        "amount": "9.99"
    }
}
HTTP 201
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.name" == "A product"
jsonpath "$.price.currency" == "EUR"
jsonpath "$.price.amount" == "9.99"
