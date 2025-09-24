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
[Captures]
product_id: jsonpath "$.id"
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.name" == "A product"
jsonpath "$.price.currency" == "EUR"
jsonpath "$.price.amount" == "9.99"

DELETE http://localhost:8000/product/{{product_id}}
authorization: Bearer {{token}}
HTTP 204

GET http://localhost:8000/product/{{product_id}}
HTTP 404
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.error" == "Product not found"
