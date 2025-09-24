GET http://localhost:8000/product/00c9d5b7-d67e-4781-9b30-9f8fa9433d93
HTTP 200
[Asserts]
jsonpath "$.id" == "00c9d5b7-d67e-4781-9b30-9f8fa9433d93"
jsonpath "$.name" == "A book"
jsonpath "$.price.currency" == "EUR"
jsonpath "$.price.amount" == "10.00"
