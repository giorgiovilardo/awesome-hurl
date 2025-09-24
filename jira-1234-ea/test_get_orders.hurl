GET http://localhost:8000/order
HTTP 200
[Asserts]
jsonpath "$" isCollection
jsonpath "$" count == 1
