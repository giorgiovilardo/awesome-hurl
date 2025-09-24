GET http://localhost:8000/product
HTTP 200
[Asserts]
jsonpath "$" isCollection
jsonpath "$" count == 5
