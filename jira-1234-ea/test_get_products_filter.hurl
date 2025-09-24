GET http://localhost:8000/product
[Query]
search: linux
HTTP 200
[Asserts]
jsonpath "$" isCollection
jsonpath "$" count == 1
jsonpath "$[0].id" == "cf979665-50ad-4455-94e8-af783c760380"
jsonpath "$[0].name" == "Linux"
jsonpath "$[0].price.currency" == "EUR"
jsonpath "$[0].price.amount" == "0.01"
