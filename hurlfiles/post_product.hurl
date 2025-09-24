POST http://localhost:8000/product
authorization: Bearer {{token}}
{
    "name": "{{product_name}}",
    "price": {
        "currency": "{{currency}}",
        "amount": "{{price}}"
    }
}
HTTP 201
[Asserts]
header "Content-Type" == "application/json"
jsonpath "$.id" exists
jsonpath "$.name" == {{product_name}}
jsonpath "$.price.currency" == "{{currency}}"
jsonpath "$.price.amount" == "{{price}}"
